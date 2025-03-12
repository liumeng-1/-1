package cache

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sync"
	"time"

	"gale/log"

	"hash/fnv"

	"github.com/allegro/bigcache"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/sync/singleflight"
)

const (
	LocalOnly     CacheLevel = iota // 仅本地缓存
	LocalAndRedis                   // 本地缓存+Redis
	AllLevels                       // 全部三级缓存
)

var (
	// ErrNotFound 表示缓存中未找到数据
	ErrNotFound = errors.New("cache: key not found")
	// 确保 HybridCache 实现了 Cache 接口
	_ Cache[string, any] = (*HybridCache[string, any])(nil)
)

// Cache 缓存接口
type (
	// CacheLevel 缓存级别
	CacheLevel                 uint8
	Cache[K comparable, V any] interface {
		// Get 获取数据
		Get(ctx context.Context, key K) (V, error)
		// Set 设置数据
		Set(ctx context.Context, key K, value V) error
		// Delete 删除数据
		Delete(ctx context.Context, key K) error

		// BatchGet 批量获取
		BatchGet(ctx context.Context, keys []K) (map[K]V, error)
		// BatchSet 批量设置
		BatchSet(ctx context.Context, items map[K]V) error
		// BatchDelete 批量删除
		BatchDelete(ctx context.Context, keys []K) error

		// Update 更新数据
		Update(ctx context.Context, key K, value V, opt UpdateOption) error

		// GetNextID 获取自增ID
		GetNextID(ctx context.Context) (uint32, error)
		// Preload 预加载缓存
		Preload(ctx context.Context, keys []K) error
		// Close 关闭缓存
		Close() error

		// FindOne 根据条件查询单个数据
		FindOne(ctx context.Context, filter bson.M) (V, error)
		// Find 根据条件查询多个数据
		Find(ctx context.Context, filter bson.M, opt *FindOption) ([]V, error)
	}
)

// NewCache 创建新的缓存实例
func NewCache[K comparable, V any](opts ...Option) (Cache[K, V], error) {
	return NewHybridCache[K, V](opts...)
}

// ShardedMutex 分片锁
type ShardedMutex struct {
	shards [256]sync.Mutex
}

func (sm *ShardedMutex) getLock(key string) *sync.Mutex {
	h := fnv.New32a()
	h.Write([]byte(key))
	return &sm.shards[h.Sum32()%256]
}

// HybridCache 多级缓存实现
type HybridCache[K comparable, V any] struct {
	localCache  *bigcache.BigCache
	redisClient *redis.Client
	mongoColl   *mongo.Collection

	// 缓存配置
	redisTTL  time.Duration
	keyPrefix string
	level     CacheLevel

	// 并发控制
	sf          singleflight.Group
	shardedLock ShardedMutex

	// 序列化和编码
	keyEncoder      KeyEncoder[K]
	valueSerializer ValueSerializer[V]

	// 监控指标
	collector *CacheCollector
}

// NewHybridCache 创建多级缓存
func NewHybridCache[K comparable, V any](opts ...Option) (*HybridCache[K, V], error) {
	// 使用默认配置
	cfg := DefaultConfig

	// 应用选项
	for _, opt := range opts {
		if err := opt(&cfg); err != nil {
			return nil, fmt.Errorf("应用配置选项失败: %v", err)
		}
	}

	// 验证配置
	if err := validateConfig(&cfg); err != nil {
		return nil, err
	}

	// 创建本地缓存
	bigcacheConfig := bigcache.DefaultConfig(cfg.expireTime)
	if cfg.cleanupTime > 0 {
		cfg.cleanupTime = time.Duration(math.Max(
			math.Min(
				float64(cfg.expireTime/10),
				float64(time.Hour),
			),
			float64(time.Second),
		))
	}

	// 优化缓存配置，减少内存预分配
	bigcacheConfig.Shards = 1024              // 增加分片数以减少锁竞争
	bigcacheConfig.MaxEntriesInWindow = 10000 // 减小初始预期条目数
	bigcacheConfig.MaxEntrySize = 512         // 减小每个条目的预期大小
	bigcacheConfig.HardMaxCacheSize = 200     // 设置200MB硬限制
	bigcacheConfig.Verbose = true             // 启用详细日志以监控内存分配

	localCache, err := bigcache.NewBigCache(bigcacheConfig)
	if err != nil {
		return nil, fmt.Errorf("创建本地缓存失败: %v", err)
	}

	cache := &HybridCache[K, V]{
		localCache:      localCache,
		redisClient:     cfg.redisClient,
		mongoColl:       cfg.mongoCol,
		redisTTL:        cfg.expireTime,
		keyPrefix:       cfg.keyPrefix,
		level:           cfg.level,
		keyEncoder:      &FastEncoder[K]{},
		valueSerializer: NewSerializer[V](cfg.serializer),
		collector:       NewCacheCollector("hybrid_cache"),
	}

	return cache, nil
}

// 辅助方法: 编码缓存key
func (c *HybridCache[K, V]) encodeKey(key K) (string, error) {
	cacheKey, err := c.keyEncoder.Encode(key)
	if err != nil {
		return "", fmt.Errorf("编码key失败: %v", err)
	}
	return c.keyPrefix + cacheKey, nil
}

// Get 获取数据
func (c *HybridCache[K, V]) Get(ctx context.Context, key K) (V, error) {
	var value V
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		c.collector.RecordLatency(CacheTypeAll, OpGet, duration)
	}()

	// 1. 编码key
	cacheKey, err := c.encodeKey(key)
	if err != nil {
		c.collector.RecordError(CacheTypeAll, ErrTypeEncode)
		return value, fmt.Errorf("编码key失败: %v", err)
	}

	// 2. 使用singleflight合并并发请求
	v, err, _ := c.sf.Do(cacheKey, func() (any, error) {
		switch c.level {
		case LocalOnly:
			if val, err := c.getLocal(cacheKey); err == nil {
				c.collector.RecordHit(CacheTypeLocal)
				return val, nil
			} else {
				c.collector.RecordMiss(CacheTypeLocal)
			}
		case LocalAndRedis:
			if val, err := c.getLocalAndRedis(ctx, cacheKey); err == nil {
				return val, nil
			}
		case AllLevels:
			if val, err := c.getAllLevels(ctx, key, cacheKey); err == nil {
				return val, nil
			}
		default:
			c.collector.RecordError(CacheTypeAll, ErrTypeInvalidLevel)
			return value, fmt.Errorf("未知的缓存级别: %v", c.level)
		}
		return value, ErrNotFound
	})

	if err != nil {
		if err == ErrNotFound {
			c.collector.RecordMiss(CacheTypeAll)
		} else {
			c.collector.RecordError(CacheTypeAll, ErrTypeRead)
		}
		return value, err
	}
	return v.(V), nil
}

// getLocal 仅从本地缓存获取
func (c *HybridCache[K, V]) getLocal(cacheKey string) (V, error) {
	var value V
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		c.collector.RecordLatency(CacheTypeLocal, OpGet, duration)
	}()

	// 从本地缓存获取
	data, err := c.localCache.Get(cacheKey)
	if err != nil {
		if err == bigcache.ErrEntryNotFound {
			c.collector.RecordMiss(CacheTypeLocal)
			return value, ErrNotFound
		}
		c.collector.RecordError(CacheTypeLocal, ErrTypeRead)
		return value, err
	}

	// 反序列化
	value, err = c.valueSerializer.Deserialize(data)
	if err != nil {
		c.collector.RecordError(CacheTypeLocal, ErrTypeDeserialize)
		return value, err
	}

	c.collector.RecordHit(CacheTypeLocal)
	return value, nil
}

// getLocalAndRedis 从本地缓存和Redis获取
func (c *HybridCache[K, V]) getLocalAndRedis(ctx context.Context, cacheKey string) (V, error) {
	// 1. 先查本地缓存
	if value, err := c.getLocal(cacheKey); err == nil {
		return value, nil
	}

	var value V
	// 2. 查询Redis
	data, err := c.redisClient.Get(ctx, cacheKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			return value, ErrNotFound
		}
		return value, err
	}

	// 3. 反序列化
	value, err = c.valueSerializer.Deserialize(data)
	if err != nil {
		return value, err
	}

	// 4. 异步回填本地缓存
	go func() {
		if err := c.updateLocalCache(cacheKey, data); err != nil {
			log.Errorf("异步回填本地缓存失败: key=%v, err=%v", cacheKey, err)
		}
	}()

	return value, nil
}

// getAllLevels 从所有缓存级别获取
func (c *HybridCache[K, V]) getAllLevels(ctx context.Context, key K, cacheKey string) (V, error) {
	// 1. 先查本地缓存和Redis
	if value, err := c.getLocalAndRedis(ctx, cacheKey); err == nil {
		return value, nil
	}

	var value V
	// 2. 查询MongoDB
	data, err := c.getFromMongo(ctx, key)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// 缓存空值,避免缓存穿透
			emptyData, _ := c.valueSerializer.Serialize(value)
			go c.asyncRefreshCache(ctx, cacheKey, emptyData)
			return value, ErrNotFound
		}
		return value, err
	}

	// 3. 反序列化
	value, err = c.valueSerializer.Deserialize(data)
	if err != nil {
		return value, err
	}

	// 4. 异步回填缓存
	go c.asyncRefreshCache(ctx, cacheKey, data)

	return value, nil
}

// Set 写入数据
func (c *HybridCache[K, V]) Set(ctx context.Context, key K, value V) error {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		c.collector.RecordWriteLatency(CacheTypeAll, duration)
	}()

	// 1. 编码key
	cacheKey, err := c.encodeKey(key)
	if err != nil {
		return fmt.Errorf("编码key失败: %v", err)
	}

	// 2. 序列化数据
	data, err := c.valueSerializer.Serialize(value)
	if err != nil {
		return fmt.Errorf("序列化数据失败: %v", err)
	}

	// 3. 根据缓存级别执行不同的写入策略
	switch c.level {
	case LocalOnly:
		return c.setLocal(cacheKey, data)
	case LocalAndRedis:
		return c.setLocalAndRedis(ctx, cacheKey, data)
	case AllLevels:
		return c.setAllLevels(ctx, key, cacheKey, data, &value)
	default:
		return fmt.Errorf("未知的缓存级别: %v", c.level)
	}
}

// setLocal 仅写入本地缓存
func (c *HybridCache[K, V]) setLocal(cacheKey string, data []byte) error {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		c.collector.RecordLatency(CacheTypeLocal, OpSet, duration)
	}()

	if err := c.updateLocalCache(cacheKey, data); err != nil {
		c.collector.RecordError(CacheTypeLocal, ErrTypeWrite)
		return err
	}

	return nil
}

// setLocalAndRedis 写入本地缓存和Redis
func (c *HybridCache[K, V]) setLocalAndRedis(ctx context.Context, cacheKey string, data []byte) error {
	// 1. 写入Redis
	if err := c.redisClient.Set(ctx, cacheKey, data, c.redisTTL).Err(); err != nil {
		return fmt.Errorf("写入Redis失败: %v", err)
	}

	// 2. 写入本地缓存
	// Redis写入成功后,本地缓存写入失败只记录日志
	if err := c.updateLocalCache(cacheKey, data); err != nil {
		log.Errorf("写入本地缓存失败: key=%v, err=%v", cacheKey, err)
	}

	return nil
}

// setAllLevels 写入所有缓存级别
func (c *HybridCache[K, V]) setAllLevels(ctx context.Context, key K, cacheKey string, data []byte, value *V) error {
	// 1. 写入MongoDB(持久层)
	if err := c.setToMongo(ctx, key, value); err != nil {
		return fmt.Errorf("写入MongoDB失败: %v", err)
	}

	// 2. 写入Redis和本地缓存
	if err := c.setLocalAndRedis(ctx, cacheKey, data); err != nil {
		log.Errorf("写入Redis和本地缓存失败: key=%v, err=%v", cacheKey, err)
	}

	return nil
}

// Delete 删除数据
func (c *HybridCache[K, V]) Delete(ctx context.Context, key K) error {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		c.collector.RecordLatency(CacheTypeAll, OpDel, duration)
	}()

	// 1. 编码key
	cacheKey, err := c.encodeKey(key)
	if err != nil {
		return fmt.Errorf("编码key失败: %v", err)
	}

	// 2. 根据缓存级别执行不同的删除策略
	switch c.level {
	case LocalOnly:
		return c.deleteLocal(cacheKey)
	case LocalAndRedis:
		return c.deleteLocalAndRedis(ctx, cacheKey)
	case AllLevels:
		return c.deleteAllLevels(ctx, key, cacheKey)
	default:
		return fmt.Errorf("未知的缓存级别: %v", c.level)
	}
}

// deleteLocal 仅删除本地缓存
func (c *HybridCache[K, V]) deleteLocal(cacheKey string) error {
	err := c.localCache.Delete(cacheKey)
	if err == bigcache.ErrEntryNotFound {
		return nil // key不存在时直接返回nil,不算错误
	}
	return err
}

// deleteLocalAndRedis 删除本地缓存和Redis
func (c *HybridCache[K, V]) deleteLocalAndRedis(ctx context.Context, cacheKey string) error {
	// 1. 删除Redis
	if err := c.redisClient.Del(ctx, cacheKey).Err(); err != nil {
		return fmt.Errorf("删除Redis失败: %v", err)
	}

	// 2. 删除本地缓存
	if err := c.deleteLocal(cacheKey); err != nil {
		log.Errorf("删除本地缓存失败: key=%v, err=%v", cacheKey, err)
	}

	return nil
}

// deleteAllLevels 删除所有缓存级别
func (c *HybridCache[K, V]) deleteAllLevels(ctx context.Context, key K, cacheKey string) error {
	// 1. 删除MongoDB
	if err := c.deleteFromMongo(ctx, key); err != nil {
		return fmt.Errorf("删除MongoDB失败: %v", err)
	}

	// 2. 删除Redis和本地缓存
	if err := c.deleteLocalAndRedis(ctx, cacheKey); err != nil {
		log.Errorf("删除Redis和本地缓存失败: key=%v, err=%v", key, err)
	}

	return nil
}

// 辅助方法: 更新本地缓存(带锁)
func (c *HybridCache[K, V]) updateLocalCache(key string, data []byte) error {
	lock := c.shardedLock.getLock(key)
	lock.Lock()
	defer lock.Unlock()

	return c.localCache.Set(key, data)
}

// 辅助方法: 异步刷新缓存
func (c *HybridCache[K, V]) asyncRefreshCache(ctx context.Context, key string, data []byte) {
	// 1. 写入Redis
	if err := c.redisClient.Set(ctx, key, data, c.redisTTL).Err(); err != nil {
		log.Errorf("异步回填Redis失败: key=%v, err=%v", key, err)
	}

	// 2. 写入本地缓存
	if err := c.updateLocalCache(key, data); err != nil {
		log.Errorf("异步回填本地缓存失败: key=%v, err=%v", key, err)
	}
}

// Close 关闭缓存
func (c *HybridCache[K, V]) Close() error {
	if c.collector != nil {
		// 可以在这里添加最终的统计信息记录
		c.collector.RecordLatency(CacheTypeAll, OpUptime, float64(time.Since(time.Now()).Seconds()))
	}
	return c.localCache.Close()
}

// 修改 getFromMongo 方法
func (c *HybridCache[K, V]) getFromMongo(ctx context.Context, key K) ([]byte, error) {
	// 查询文档
	var value V
	if err := c.mongoColl.FindOne(ctx, bson.M{"_id": key}).Decode(&value); err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// 序列化数据
	return c.valueSerializer.Serialize(value)
}

// 修改 setToMongo 方法
func (c *HybridCache[K, V]) setToMongo(ctx context.Context, key K, value *V) error {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		c.collector.RecordLatency(CacheTypeMongo, OpSet, duration)
	}()

	// 更新文档,不存在则插入
	filter := bson.M{"_id": key}
	_, err := c.mongoColl.ReplaceOne(ctx, filter, value, options.Replace().SetUpsert(true))
	if err != nil {
		c.collector.RecordError(CacheTypeMongo, ErrTypeWrite)
		return fmt.Errorf("更新MongoDB失败: %v", err)
	}

	return nil
}

func (c *HybridCache[K, V]) deleteFromMongo(ctx context.Context, key K) error {
	// 构造删除条件
	filter := bson.M{"_id": key}

	// 删除文档
	_, err := c.mongoColl.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("删除MongoDB文档失败: %v", err)
	}

	return nil
}

// Preload 预加载缓存
func (c *HybridCache[K, V]) Preload(ctx context.Context, keys []K) error {
	// 批量查询MongoDB
	filter := bson.M{"_id": bson.M{"$in": keys}}
	cursor, err := c.mongoColl.Find(ctx, filter)
	if err != nil {
		return err
	}

	var items []V
	if err := cursor.All(ctx, &items); err != nil {
		return err
	}

	// 使用 WaitGroup 等待所有异步写入完成
	var wg sync.WaitGroup
	errChan := make(chan error, len(items))

	// 并发写入缓存
	for i, item := range items {
		wg.Add(1)
		go func(k K, v V, ctx context.Context) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				errChan <- ctx.Err()
				return
			default:
				if err := c.Set(ctx, k, v); err != nil {
					errChan <- err
				}
			}
		}(keys[i], item, ctx)
	}

	// 等待所有写入完成
	wg.Wait()
	close(errChan)

	// 检查是否有错误发生
	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}

// BatchGet 批量获取数据
func (c *HybridCache[K, V]) BatchGet(ctx context.Context, keys []K) (map[K]V, error) {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		c.collector.RecordLatency(CacheTypeAll, OpBatchGet, duration)
	}()

	if len(keys) == 0 {
		return make(map[K]V), nil
	}

	// 根据缓存级别执行不同的批量获取策略
	switch c.level {
	case LocalOnly:
		return c.batchGetLocal(keys)
	case LocalAndRedis:
		return c.batchGetLocalAndRedis(ctx, keys)
	case AllLevels:
		return c.batchGetAllLevels(ctx, keys)
	default:
		return nil, fmt.Errorf("未知的缓存级别: %v", c.level)
	}
}

// batchGetLocal 仅从本地缓存批量获取
func (c *HybridCache[K, V]) batchGetLocal(keys []K) (map[K]V, error) {
	result := make(map[K]V)
	for _, key := range keys {
		cacheKey, err := c.encodeKey(key)
		if err != nil {
			continue
		}
		if value, err := c.getLocal(cacheKey); err == nil {
			result[key] = value
		}
	}
	return result, nil
}

// batchGetLocalAndRedis 从本地缓存和Redis批量获取
func (c *HybridCache[K, V]) batchGetLocalAndRedis(ctx context.Context, keys []K) (map[K]V, error) {
	// 1. 先从本地缓存批量获取
	found, err := c.batchGetLocal(keys)
	if err != nil {
		return nil, err
	}

	// 2. 找出未命中的key
	var missingKeys []K
	var missingCacheKeys []string
	keyMap := make(map[string]K)

	for _, key := range keys {
		if _, exists := found[key]; exists {
			continue
		}
		cacheKey, err := c.encodeKey(key)
		if err != nil {
			continue
		}
		missingKeys = append(missingKeys, key)
		missingCacheKeys = append(missingCacheKeys, cacheKey)
		keyMap[cacheKey] = key
	}

	if len(missingKeys) == 0 {
		return found, nil
	}

	// 3. 从Redis批量获取未命中的key
	values, err := c.redisClient.MGet(ctx, missingCacheKeys...).Result()
	if err != nil && err != redis.Nil {
		return found, err
	}

	// 处理Redis返回的结果
	for i, value := range values {
		if value == nil {
			continue
		}

		data, ok := value.([]byte)
		if !ok {
			continue
		}

		key := missingKeys[i]
		cacheKey := missingCacheKeys[i]

		if value, err := c.valueSerializer.Deserialize(data); err == nil {
			found[key] = value
			// 异步回填本地缓存
			go func(ck string, d []byte) {
				if err := c.updateLocalCache(ck, d); err != nil {
					log.Errorf("异步回填本地缓存失败: key=%v, err=%v", ck, err)
				}
			}(cacheKey, data)
		}
	}

	return found, nil
}

// batchGetAllLevels 从所有缓存级别批量获取数据
func (c *HybridCache[K, V]) batchGetAllLevels(ctx context.Context, keys []K) (map[K]V, error) {
	// 1. 从本地缓存和Redis批量获取
	found, err := c.batchGetLocalAndRedis(ctx, keys)
	if err != nil {
		return nil, err
	}

	// 2. 找出未命中的key
	var missedKeys []K
	for _, key := range keys {
		if _, ok := found[key]; !ok {
			missedKeys = append(missedKeys, key)
		}
	}

	// 3. 如果全部命中,直接返回
	if len(missedKeys) == 0 {
		return found, nil
	}

	// 4. 从MongoDB批量获取未命中的数据
	cursor, err := c.mongoColl.Find(ctx, bson.M{"_id": bson.M{"$in": missedKeys}})
	if err != nil {
		return found, fmt.Errorf("查询MongoDB失败: %v", err)
	}
	defer cursor.Close(ctx)

	// 5. 遍历结果并更新缓存
	for cursor.Next(ctx) {
		var value V
		if err := cursor.Decode(&value); err != nil {
			log.Errorf("解码MongoDB文档失败: %v", err)
			continue
		}

		// 获取key
		var key K
		v := reflect.ValueOf(value)
		if v.Kind() == reflect.Ptr {
			v = v.Elem()
		}
		if id, ok := v.FieldByName("ID").Interface().(K); ok {
			key = id
		} else {
			log.Errorf("获取文档ID失败")
			continue
		}

		found[key] = value

		// 序列化并异步回填缓存
		if data, err := c.valueSerializer.Serialize(value); err == nil {
			cacheKey, err := c.encodeKey(key)
			if err != nil {
				continue
			}
			go c.asyncRefreshCache(ctx, cacheKey, data)
		}
	}

	return found, nil
}

// BatchSet 批量设置
func (c *HybridCache[K, V]) BatchSet(ctx context.Context, items map[K]V) error {
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		c.collector.RecordWriteLatency(CacheTypeAll, duration)
		c.collector.RecordLatency(CacheTypeAll, OpBatchSet, duration)
	}()

	if len(items) == 0 {
		return nil
	}

	// 根据缓存级别执行不同的批量设置策略
	switch c.level {
	case LocalOnly:
		return c.batchSetLocal(items)
	case LocalAndRedis:
		return c.batchSetLocalAndRedis(ctx, items)
	case AllLevels:
		return c.batchSetAllLevels(ctx, items)
	default:
		return fmt.Errorf("未知的缓存级别: %v", c.level)
	}
}

// batchSetLocal 仅批量写入本地缓存
func (c *HybridCache[K, V]) batchSetLocal(items map[K]V) error {
	for key, value := range items {
		cacheKey, err := c.encodeKey(key)
		if err != nil {
			log.Errorf("编码key失败: key=%v, err=%v", key, err)
			continue
		}

		data, err := c.valueSerializer.Serialize(value)
		if err != nil {
			log.Errorf("序列化数据失败: key=%v, err=%v", key, err)
			continue
		}

		if err := c.setLocal(cacheKey, data); err != nil {
			log.Errorf("写入本地缓存失败: key=%v, err=%v", cacheKey, err)
		}
	}
	return nil
}

// batchSetLocalAndRedis 批量写入本地缓存和Redis
func (c *HybridCache[K, V]) batchSetLocalAndRedis(ctx context.Context, items map[K]V) error {
	// 1. 准备Redis批量写入
	pipe := c.redisClient.Pipeline()
	keyDataMap := make(map[string][]byte)

	for key, value := range items {
		cacheKey, err := c.encodeKey(key)
		if err != nil {
			log.Errorf("编码key失败: key=%v, err=%v", key, err)
			continue
		}

		data, err := c.valueSerializer.Serialize(value)
		if err != nil {
			log.Errorf("序列化数据失败: key=%v, err=%v", key, err)
			continue
		}

		keyDataMap[cacheKey] = data
		pipe.Set(ctx, cacheKey, data, c.redisTTL)
	}

	// 2. 执行Redis批量写入
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("批量写入Redis失败: %v", err)
	}

	// 3. 批量写入本地缓存
	return c.batchSetLocal(items)
}

// batchSetAllLevels 批量写入所有缓存级别
func (c *HybridCache[K, V]) batchSetAllLevels(ctx context.Context, items map[K]V) error {
	// 1. 准备MongoDB批量写入
	var operations []mongo.WriteModel
	for key, value := range items {
		operation := mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": key}).
			SetUpdate(bson.M{"$set": value}).
			SetUpsert(true)
		operations = append(operations, operation)
	}

	// 2. 执行MongoDB批量写入
	if len(operations) > 0 {
		if _, err := c.mongoColl.BulkWrite(ctx, operations); err != nil {
			return fmt.Errorf("批量写入MongoDB失败: %v", err)
		}
	}

	// 3. 批量写入Redis和本地缓存
	if err := c.batchSetLocalAndRedis(ctx, items); err != nil {
		log.Errorf("批量写入Redis和本地缓存失败: %v", err)
	}

	return nil
}

// BatchDelete 批量删除
func (c *HybridCache[K, V]) BatchDelete(ctx context.Context, keys []K) error {
	if len(keys) == 0 {
		return nil
	}

	// 根据缓存级别执行不同的批量删除策略
	switch c.level {
	case LocalOnly:
		return c.batchDeleteLocal(keys)
	case LocalAndRedis:
		return c.batchDeleteLocalAndRedis(ctx, keys)
	case AllLevels:
		return c.batchDeleteAllLevels(ctx, keys)
	default:
		return fmt.Errorf("未知的缓存级别: %v", c.level)
	}
}

// batchDeleteLocal 仅批量删除本地缓存
func (c *HybridCache[K, V]) batchDeleteLocal(keys []K) error {
	for _, key := range keys {
		cacheKey, err := c.encodeKey(key)
		if err != nil {
			log.Errorf("编码key失败: key=%v, err=%v", key, err)
			continue
		}

		if err := c.deleteLocal(cacheKey); err != nil && err != bigcache.ErrEntryNotFound {
			log.Errorf("删除本地缓存失败: key=%v, err=%v", cacheKey, err)
		}
	}
	return nil
}

// batchDeleteLocalAndRedis 批量删除本地缓存和Redis
func (c *HybridCache[K, V]) batchDeleteLocalAndRedis(ctx context.Context, keys []K) error {
	// 1. 准备Redis批量删除
	pipe := c.redisClient.Pipeline()
	var cacheKeys []string

	for _, key := range keys {
		cacheKey, err := c.encodeKey(key)
		if err != nil {
			log.Errorf("编码key失败: key=%v, err=%v", key, err)
			continue
		}
		cacheKeys = append(cacheKeys, cacheKey)
		pipe.Del(ctx, cacheKey)
	}

	// 2. 执行Redis批量删除
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("批量删除Redis失败: %v", err)
	}

	// 3. 批量删除本地缓存
	return c.batchDeleteLocal(keys)
}

// batchDeleteAllLevels 批量删除所有缓存级别
func (c *HybridCache[K, V]) batchDeleteAllLevels(ctx context.Context, keys []K) error {
	// 1. 批量删除MongoDB
	filter := bson.M{"_id": bson.M{"$in": keys}}
	if _, err := c.mongoColl.DeleteMany(ctx, filter); err != nil {
		return fmt.Errorf("批量删除MongoDB失败: %v", err)
	}

	// 2. 批量删除Redis和本地缓存
	return c.batchDeleteLocalAndRedis(ctx, keys)
}

// UpdateOption MongoDB更新选项
type UpdateOption struct {
	// MongoDB原子更新操作,如 bson.M{"$set": xxx}, bson.M{"$push": xxx}
	Update bson.M
	// MongoDB更新选项
	Options *options.UpdateOptions
}

// Update 更新数据
func (c *HybridCache[K, V]) Update(ctx context.Context, key K, value V, opt UpdateOption) error {
	// 1. 编码key
	cacheKey, err := c.encodeKey(key)
	if err != nil {
		return fmt.Errorf("编码key失败: %v", err)
	}

	switch c.level {
	case LocalOnly, LocalAndRedis:
		// 本地缓存和Redis直接替换整个文档
		data, err := c.valueSerializer.Serialize(value)
		if err != nil {
			return fmt.Errorf("序列化数据失败: %v", err)
		}
		if c.level == LocalOnly {
			return c.setLocal(cacheKey, data)
		}
		return c.setLocalAndRedis(ctx, cacheKey, data)

	case AllLevels:
		// 检查 Update 字段
		if opt.Update == nil {
			// 如果 Update 为空,使用 Value 构建 $set 操作
			data, err := bson.Marshal(value)
			if err != nil {
				return fmt.Errorf("序列化数据失败: %v", err)
			}
			var doc bson.M
			if err := bson.Unmarshal(data, &doc); err != nil {
				return fmt.Errorf("反序列化数据失败: %v", err)
			}
			opt.Update = bson.M{"$set": doc}
		}

		// 自动添加更新时间
		update := opt.Update
		if _, ok := update["$set"]; !ok {
			// 如果没有 $set,创建一个
			update["$set"] = bson.M{}
		}
		// 添加更新时间到顶层 $set
		update["$set"].(bson.M)["update_time"] = time.Now()

		// 更新MongoDB
		filter := bson.M{"_id": key}
		result, err := c.mongoColl.UpdateOne(ctx, filter, update, opt.Options)
		if err != nil {
			return fmt.Errorf("更新MongoDB失败: %v", err)
		}

		// 如果有更新,则删除缓存
		if result.ModifiedCount > 0 || result.UpsertedCount > 0 {
			// if data, err := c.valueSerializer.Serialize(value); err == nil {
			// 	_ = c.setLocalAndRedis(ctx, cacheKey, data)
			// }

			if err := c.deleteLocalAndRedis(ctx, cacheKey); err != nil {
				log.Errorf("删除Redis和本地缓存失败: key=%v, err=%v", cacheKey, err)
			}

		}
		return nil

	default:
		return fmt.Errorf("未知的缓存级别: %v", c.level)
	}
}

// FindOption 查询选项
type FindOption struct {
	Skip  int64
	Limit int64
}

// Find 根据条件查询多个数据
func (c *HybridCache[K, V]) Find(ctx context.Context, filter bson.M, opt *FindOption) ([]V, error) {
	// 只有 AllLevels 支持查询
	if c.level != AllLevels {
		return nil, ErrNotFound
	}

	findOpts := options.Find()
	if opt != nil {
		findOpts.SetSkip(opt.Skip)
		findOpts.SetLimit(opt.Limit)
	}

	cursor, err := c.mongoColl.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, fmt.Errorf("查询数据失败: %v", err)
	}
	defer cursor.Close(ctx)

	var results []V
	if err := cursor.All(ctx, &results); err != nil {
		return nil, fmt.Errorf("解析数据失败: %v", err)
	}
	return results, nil
}

// FindOne 根据条件查询单个数据
func (c *HybridCache[K, V]) FindOne(ctx context.Context, filter bson.M) (V, error) {
	var result V
	// 只有 AllLevels 支持查询
	if c.level != AllLevels {
		return result, ErrNotFound
	}

	err := c.mongoColl.FindOne(ctx, filter).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return result, ErrNotFound
		}
		return result, fmt.Errorf("查询数据失败: %v", err)
	}
	return result, nil
}

// GetNextID 从MongoDB获取自增ID
func (c *HybridCache[K, V]) GetNextID(ctx context.Context) (uint32, error) {
	// 只有 AllLevels 支持获取自增ID
	if c.level != AllLevels {
		return 0, fmt.Errorf("只有AllLevels模式支持获取自增ID")
	}

	var sequence struct {
		ID    string `bson:"_id"`
		Value uint32 `bson:"value"`
	}

	// 1. 先查询是否存在
	err := c.mongoColl.Database().Collection("sequences").FindOne(
		ctx,
		bson.M{"_id": c.keyPrefix + "_id"},
	).Decode(&sequence)

	// 2. 不存在则初始化
	if err == mongo.ErrNoDocuments {
		_, err = c.mongoColl.Database().Collection("sequences").InsertOne(
			ctx,
			bson.M{
				"_id":   c.keyPrefix + "_id",
				"value": uint32(9999), // 初始值
			},
		)
		if err != nil {
			return 0, fmt.Errorf("初始化ID序列失败: %v", err)
		}
	} else if err != nil {
		return 0, fmt.Errorf("查询ID序列失败: %v", err)
	}

	// 3. 原子递增并获取新值
	result := c.mongoColl.Database().Collection("sequences").FindOneAndUpdate(
		ctx,
		bson.M{"_id": c.keyPrefix + "_id"},
		bson.M{"$inc": bson.M{"value": uint32(1)}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	if err := result.Decode(&sequence); err != nil {
		return 0, fmt.Errorf("获取新ID失败: %v", err)
	}

	return sequence.Value, nil
}
