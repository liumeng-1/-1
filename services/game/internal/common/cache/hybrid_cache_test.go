package cache

import (
	"context"
	"fmt"
	"gale/log"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func init() {
	// 初始化日志
	if err := log.Init(log.DefaultConfig()); err != nil {
		panic(fmt.Sprintf("初始化日志失败: %v", err))
	}
}

// Player 玩家数据结构
type Player struct {
	ID         uint32    `bson:"_id"`         // 玩家ID
	Name       string    `bson:"name"`        // 玩家名称
	Level      int32     `bson:"level"`       // 等级
	Exp        int64     `bson:"exp"`         // 经验值
	Gold       int64     `bson:"gold"`        // 金币
	Items      []Item    `bson:"items"`       // 道具列表
	CreateTime time.Time `bson:"create_time"` // 创建时间
	LoginTime  time.Time `bson:"login_time"`  // 最后登录时间
}

// Item 道具数据
type Item struct {
	ItemID   int32  `bson:"item_id"`  // 道具ID
	Count    int32  `bson:"count"`    // 数量
	Name     string `bson:"name"`     // 道具名称
	Quality  int8   `bson:"quality"`  // 品质
	Position int8   `bson:"position"` // 位置
}

// 测试辅助函数: 设置测试缓存
func setupTestCache(tb testing.TB, level CacheLevel) Cache[uint32, Player] {
	// 创建Redis客户端
	redisClient := redis.NewClient(&redis.Options{
		Addr:         "127.0.0.1:6379",
		Password:     "",
		DB:           0,
		DialTimeout:  time.Second * 5,
		ReadTimeout:  time.Second * 3,
		WriteTimeout: time.Second * 3,
		MaxRetries:   3,
		PoolSize:     10, // 设置连接池大小
		MinIdleConns: 5,  // 最小空闲连接数

	})

	// 测试Redis连接
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	// 测试连接并只尝试一次
	if err := redisClient.Ping(ctx).Err(); err != nil {
		tb.Fatalf("Redis连接失败: %v", err)
	}

	// 创建MongoDB客户端
	mongoClient, err := mongo.Connect(context.Background(), options.Client().ApplyURI(
		"mongodb://admin:123456@127.0.0.1:27017",
	))
	require.NoError(tb, err)

	// 获取玩家集合
	mongoColl := mongoClient.Database("game").Collection("players")

	// 创建缓存实例
	cache, err := NewCache[uint32, Player](
		WithRedis(redisClient),
		WithMongo(mongoColl),
		WithLevel(level),
		WithExpireTime(time.Hour),
		WithKeyPrefix("player"),
	)
	require.NoError(tb, err)

	return cache
}

// 创建测试玩家数据
func createTestPlayer(id uint32) Player {
	return Player{
		ID:    id,
		Name:  fmt.Sprintf("测试玩家%d", id),
		Level: 1,
		Exp:   0,
		Gold:  int64(1000 * id),
		Items: []Item{
			{
				ItemID:   1001,
				Count:    1,
				Name:     "新手剑",
				Quality:  1,
				Position: 1,
			},
		},
		CreateTime: time.Now(),
		LoginTime:  time.Now(),
	}
}

// TestLocalOnlyCache 测试本地缓存
func TestLocalOnlyCache(t *testing.T) {
	ctx := context.Background()
	cache := setupTestCache(t, LocalOnly)
	defer cache.Close()

	t.Run("基本操作", func(t *testing.T) {
		// 测试Set
		player := createTestPlayer(1001)
		err := cache.Set(ctx, player.ID, player)
		require.NoError(t, err)

		// 测试Get
		got, err := cache.Get(ctx, player.ID)
		require.NoError(t, err)
		assert.Equal(t, player.Name, got.Name)
		assert.Equal(t, player.Level, got.Level)
		assert.Equal(t, player.Gold, got.Gold)

		// 测试Update
		player.Level = 2
		player.Exp = 100
		player.Gold = 1500
		err = cache.Update(ctx, player.ID, player, UpdateOption{})
		require.NoError(t, err)

		got, err = cache.Get(ctx, player.ID)
		require.NoError(t, err)
		assert.Equal(t, int32(2), got.Level)
		assert.Equal(t, int64(100), got.Exp)
		assert.Equal(t, int64(1500), got.Gold)

		// 测试Delete
		err = cache.Delete(ctx, player.ID)
		require.NoError(t, err)

		_, err = cache.Get(ctx, player.ID)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("批量操作", func(t *testing.T) {
		// 准备测试数据
		items := make(map[uint32]Player)
		var keys []uint32
		for i := uint32(1); i <= 3; i++ {
			player := createTestPlayer(i)
			items[i] = player
			keys = append(keys, i)
		}

		// 测试BatchSet
		err := cache.BatchSet(ctx, items)
		require.NoError(t, err)

		// 测试BatchGet
		got, err := cache.BatchGet(ctx, keys)
		require.NoError(t, err)
		assert.Equal(t, len(items), len(got))
		for id, player := range got {
			expected := items[id]
			assert.Equal(t, expected.Name, player.Name)
			assert.Equal(t, expected.Level, player.Level)
			assert.Equal(t, expected.Gold, player.Gold)
		}

		// 测试BatchDelete
		err = cache.BatchDelete(ctx, keys)
		require.NoError(t, err)

		got, err = cache.BatchGet(ctx, keys)
		require.NoError(t, err)
		assert.Empty(t, got)
	})
}

// TestLocalAndRedisCache 测试本地缓存+Redis
func TestLocalAndRedisCache(t *testing.T) {
	ctx := context.Background()
	cache := setupTestCache(t, LocalAndRedis)
	defer cache.Close()

	t.Run("基本操作", func(t *testing.T) {
		// 测试Set
		player := createTestPlayer(2001)
		err := cache.Set(ctx, player.ID, player)
		require.NoError(t, err)

		// 测试Get
		got, err := cache.Get(ctx, player.ID)
		require.NoError(t, err)
		assert.Equal(t, player.Name, got.Name)
		assert.Equal(t, player.Level, got.Level)
		assert.Equal(t, player.Gold, got.Gold)

		// 测试Update
		player.Level = 2
		player.Exp = 100
		player.Gold = 1500
		err = cache.Update(ctx, player.ID, player, UpdateOption{})
		require.NoError(t, err)

		got, err = cache.Get(ctx, player.ID)
		require.NoError(t, err)
		assert.Equal(t, int32(2), got.Level)
		assert.Equal(t, int64(100), got.Exp)
		assert.Equal(t, int64(1500), got.Gold)

		// 测试Delete
		err = cache.Delete(ctx, player.ID)
		require.NoError(t, err)

		_, err = cache.Get(ctx, player.ID)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("批量操作", func(t *testing.T) {
		// 准备测试数据
		items := make(map[uint32]Player)
		var keys []uint32
		for i := uint32(1); i <= 3; i++ {
			player := createTestPlayer(i + 2000)
			items[i+2000] = player
			keys = append(keys, i+2000)
		}

		// 测试BatchSet
		err := cache.BatchSet(ctx, items)
		require.NoError(t, err)

		// 测试BatchGet
		got, err := cache.BatchGet(ctx, keys)
		require.NoError(t, err)
		assert.Equal(t, len(items), len(got))
		for id, player := range got {
			expected := items[id]
			assert.Equal(t, expected.Name, player.Name)
			assert.Equal(t, expected.Level, player.Level)
			assert.Equal(t, expected.Gold, player.Gold)
		}

		// 测试BatchDelete
		err = cache.BatchDelete(ctx, keys)
		require.NoError(t, err)

		got, err = cache.BatchGet(ctx, keys)
		require.NoError(t, err)
		assert.Empty(t, got)
	})
}

// TestAllLevelsCache 测试三级缓存
func TestAllLevelsCache(t *testing.T) {
	ctx := context.Background()
	cache := setupTestCache(t, AllLevels)
	defer cache.Close()

	t.Run("基本操作", func(t *testing.T) {
		// 测试Set
		player := createTestPlayer(3001)
		err := cache.Set(ctx, player.ID, player)
		require.NoError(t, err)

		// 测试Get
		got, err := cache.Get(ctx, player.ID)
		require.NoError(t, err)
		assert.Equal(t, player.Name, got.Name)
		assert.Equal(t, player.Level, got.Level)
		assert.Equal(t, player.Gold, got.Gold)

		// 测试Update
		player.Level = 2
		player.Exp = 100
		player.Gold = 1500
		err = cache.Update(ctx, player.ID, player, UpdateOption{})
		require.NoError(t, err)

		got, err = cache.Get(ctx, player.ID)
		require.NoError(t, err)
		assert.Equal(t, int32(2), got.Level)
		assert.Equal(t, int64(100), got.Exp)
		assert.Equal(t, int64(1500), got.Gold)

		// 测试Delete
		err = cache.Delete(ctx, player.ID)
		require.NoError(t, err)

		_, err = cache.Get(ctx, player.ID)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("批量操作", func(t *testing.T) {
		// 准备测试数据
		items := make(map[uint32]Player)
		var keys []uint32
		for i := uint32(1); i <= 3; i++ {
			player := createTestPlayer(i + 3000)
			items[i+3000] = player
			keys = append(keys, i+3000)
		}

		// 测试BatchSet
		err := cache.BatchSet(ctx, items)
		require.NoError(t, err)

		// 测试BatchGet
		got, err := cache.BatchGet(ctx, keys)
		require.NoError(t, err)
		assert.Equal(t, len(items), len(got))
		for id, player := range got {
			expected := items[id]
			assert.Equal(t, expected.Name, player.Name)
			assert.Equal(t, expected.Level, player.Level)
			assert.Equal(t, expected.Gold, player.Gold)
		}

		// 测试BatchDelete
		err = cache.BatchDelete(ctx, keys)
		require.NoError(t, err)

		got, err = cache.BatchGet(ctx, keys)
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("条件查询", func(t *testing.T) {
		// 准备测试数据
		players := []Player{
			createTestPlayer(4001),
			createTestPlayer(4002),
			createTestPlayer(4003),
		}

		// 设置不同等级和金币
		players[0].Level = 10
		players[0].Gold = 1000
		players[1].Level = 20
		players[1].Gold = 2000
		players[2].Level = 10
		players[2].Gold = 3000

		// 批量保存数据
		items := make(map[uint32]Player)
		for _, p := range players {
			items[p.ID] = p
		}
		err := cache.BatchSet(ctx, items)
		require.NoError(t, err)

		// 测试 FindOne
		t.Run("FindOne", func(t *testing.T) {
			// 按等级查询
			player, err := cache.FindOne(ctx, bson.M{"level": 20})
			require.NoError(t, err)
			require.NotNil(t, player)
			assert.Equal(t, players[1].ID, player.ID)
			assert.Equal(t, int32(20), player.Level)

			// 查询不存在的数据
			player, err = cache.FindOne(ctx, bson.M{"level": 999})
			assert.ErrorIs(t, err, ErrNotFound)
			assert.Equal(t, uint32(0), player.ID)
			assert.Equal(t, "", player.Name)
			assert.Equal(t, int32(0), player.Level)
			assert.Equal(t, int64(0), player.Gold)
		})

		// 测试 Find
		t.Run("Find", func(t *testing.T) {
			// 按等级查询
			results, err := cache.Find(ctx, bson.M{"level": 10}, &FindOption{
				Limit: 2,
			})
			require.NoError(t, err)
			assert.Len(t, results, 2)

			// 验证结果
			foundIDs := make(map[uint32]bool)
			for _, p := range results {
				foundIDs[p.ID] = true
				assert.Equal(t, int32(10), p.Level)
			}
			assert.True(t, foundIDs[players[0].ID])
			assert.True(t, foundIDs[players[2].ID])
		})
	})

	t.Run("数组操作", func(t *testing.T) {
		// 准备测试数据
		player := createTestPlayer(5001)
		err := cache.Set(ctx, player.ID, player)
		require.NoError(t, err)

		// 测试添加道具
		newItem := Item{
			ItemID:   2001,
			Count:    1,
			Name:     "测试道具",
			Quality:  2,
			Position: 2,
		}
		
		// 使用$push添加道具
		err = cache.Update(ctx, player.ID, player, UpdateOption{
			Update: bson.M{
				"$push": bson.M{
					"items": newItem,
				},
			},
		})
		require.NoError(t, err)

		// 验证更新结果
		updated, err := cache.Get(ctx, player.ID)
		require.NoError(t, err)
		assert.Len(t, updated.Items, 2)
		assert.Equal(t, newItem.ItemID, updated.Items[1].ItemID)

		// 测试更新道具数量
		err = cache.Update(ctx, player.ID, player, UpdateOption{
			Update: bson.M{
				"$set": bson.M{
					"items.$[elem].count": 10,
				},
			},
			Options: options.Update().SetArrayFilters(
				options.ArrayFilters{
					Filters: []interface{}{
						bson.M{"elem.item_id": newItem.ItemID},
					},
				},
			),
		})
		require.NoError(t, err)

		// 验证更新结果
		updated, err = cache.Get(ctx, player.ID)
		require.NoError(t, err)
		assert.Equal(t, int32(10), updated.Items[1].Count)

		// 测试删除道具
		err = cache.Update(ctx, player.ID, player, UpdateOption{
			Update: bson.M{
				"$pull": bson.M{
					"items": bson.M{
						"item_id": newItem.ItemID,
					},
				},
			},
		})
		require.NoError(t, err)

		// 验证更新结果
		updated, err = cache.Get(ctx, player.ID)
		require.NoError(t, err)
		assert.Len(t, updated.Items, 1)
	})

	t.Run("自增ID", func(t *testing.T) {
		// 重置 sequence 集合
		_, err := cache.(*HybridCache[uint32, Player]).mongoColl.Database().Collection("sequences").DeleteMany(ctx, bson.M{})
		require.NoError(t, err)

		// 先获取一次ID，确保集合创建成功
		_, err = cache.GetNextID(ctx)
		require.NoError(t, err)

		// 修改 idChan 类型为 uint32
		idChan := make(chan uint32, 10)

		var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				id, err := cache.GetNextID(ctx)
				require.NoError(t, err)
				idChan <- id
			}()
		}
		wg.Wait()
		close(idChan)

		// 检查ID是否连续且唯一
		ids := make([]uint32, 0, 10)
		idMap := make(map[uint32]bool)
		for id := range idChan {
			ids = append(ids, id)
			assert.False(t, idMap[id], "ID重复: %d", id)
			idMap[id] = true
		}

		// 检查ID是否连续
		sort.Slice(ids, func(i, j int) bool {
			return ids[i] < ids[j]
		})
		for i := 1; i < len(ids); i++ {
			assert.Equal(t, ids[i-1]+1, ids[i], "ID不连续")
		}
	})
}

// TestConcurrency 测试并发场景下的缓存一致性
func TestConcurrency(t *testing.T) {
	ctx := context.Background()
	cache := setupTestCache(t, AllLevels)
	defer cache.Close()

	const (
		goroutineCount  = 100
		opsPerGoroutine = 100
	)

	t.Run("并发基本操作", func(t *testing.T) {
		var wg sync.WaitGroup
		var successOps int64

		// 并发执行基本操作
		for i := 0; i < goroutineCount; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()

				for j := 0; j < opsPerGoroutine; j++ {
					id := uint32(workerID*opsPerGoroutine + j)
					player := createTestPlayer(id)

					// Set操作
					err := cache.Set(ctx, id, player)
					if err != nil {
						t.Logf("Set error: %v", err)
						continue
					}

					// Get操作
					got, err := cache.Get(ctx, id)
					if err != nil {
						t.Logf("Get error: %v", err)
						continue
					}

					// 验证数据一致性
					if got.ID == player.ID && got.Name == player.Name {
						atomic.AddInt64(&successOps, 1)
					}

					// Update操作
					player.Level++
					player.Gold += 1000
					err = cache.Update(ctx, id, player, UpdateOption{})
					if err != nil {
						t.Logf("Update error: %v", err)
						continue
					}

					// Delete操作
					err = cache.Delete(ctx, id)
					if err != nil {
						t.Logf("Delete error: %v", err)
					}
				}
			}(i)
		}

		wg.Wait()
		t.Logf("成功操作数: %d", atomic.LoadInt64(&successOps))
		assert.True(t, atomic.LoadInt64(&successOps) > 0)
	})

	t.Run("并发批量操作", func(t *testing.T) {
		var wg sync.WaitGroup
		var successBatchOps int64

		// 并发执行批量操作
		for i := 0; i < goroutineCount; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()

				for j := 0; j < opsPerGoroutine; j++ {
					baseID := uint32(workerID*opsPerGoroutine + j)

					// 准备批量数据
					items := make(map[uint32]Player)
					var keys []uint32
					for k := uint32(0); k < 5; k++ {
						id := baseID + k
						items[id] = createTestPlayer(id)
						keys = append(keys, id)
					}

					// BatchSet操作
					err := cache.BatchSet(ctx, items)
					if err != nil {
						t.Logf("BatchSet error: %v", err)
						continue
					}

					// BatchGet操作
					got, err := cache.BatchGet(ctx, keys)
					if err != nil {
						t.Logf("BatchGet error: %v", err)
						continue
					}

					// 验证数据一致性
					if len(got) == len(items) {
						atomic.AddInt64(&successBatchOps, 1)
					}

					// BatchDelete操作
					err = cache.BatchDelete(ctx, keys)
					if err != nil {
						t.Logf("BatchDelete error: %v", err)
					}
				}
			}(i)
		}

		wg.Wait()
		t.Logf("成功批量操作数: %d", atomic.LoadInt64(&successBatchOps))
		assert.True(t, atomic.LoadInt64(&successBatchOps) > 0)
	})

	t.Run("三级缓存一致性", func(t *testing.T) {
		var wg sync.WaitGroup
		var readOps, writeOps int64

		// 每个goroutine操作自己的ID范围
		for i := 0; i < goroutineCount; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()

				// 每个worker使用自己的ID范围,避免冲突
				baseID := uint32(workerID * opsPerGoroutine)

				for j := 0; j < opsPerGoroutine; j++ {
					id := baseID + uint32(j)
					player := createTestPlayer(id)

					// 写入数据
					err := cache.Set(ctx, id, player)
					if err != nil {
						t.Logf("Set error: %v", err)
						continue
					}

					// 读取并验证
					got, err := cache.Get(ctx, id)
					if err != nil {
						t.Logf("Get error: %v", err)
						continue
					}

					// 验证数据一致性
					if got.ID == id && got.Name == player.Name && got.Level == player.Level {
						atomic.AddInt64(&writeOps, 1)
					}

					// 更新数据
					player.Level++
					player.Gold += 1000
					err = cache.Update(ctx, id, player, UpdateOption{})
					if err != nil {
						t.Logf("Update error: %v", err)
						continue
					}

					// 再次读取验证
					got, err = cache.Get(ctx, id)
					if err != nil {
						t.Logf("Get error after update: %v", err)
						continue
					}

					// 验证更新后的一致性
					if got.Level == player.Level && got.Gold == player.Gold {
						atomic.AddInt64(&readOps, 1)
					}
				}
			}(i)
		}

		wg.Wait()
		t.Logf("写入成功: %d, 读取成功: %d", atomic.LoadInt64(&writeOps), atomic.LoadInt64(&readOps))

		total := goroutineCount * opsPerGoroutine
		writeRate := float64(atomic.LoadInt64(&writeOps)) / float64(total) * 100
		readRate := float64(atomic.LoadInt64(&readOps)) / float64(total) * 100

		t.Logf("写入成功率: %.2f%%, 读取成功率: %.2f%%", writeRate, readRate)

		// 验证成功率要达到预期
		assert.True(t, writeRate > 95, "写入成功率应该大于95%")
		assert.True(t, readRate > 95, "读取成功率应该大于95%")
	})
}

// BenchmarkHybridCache 压力测试
func BenchmarkHybridCache(b *testing.B) {
	ctx := context.Background()
	cache := setupTestCache(b, AllLevels)
	defer cache.Close()

	// 预热数据
	player := createTestPlayer(1)
	err := cache.Set(ctx, player.ID, player)
	require.NoError(b, err)

	b.Run("Get", func(b *testing.B) {
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				_, err := cache.Get(ctx, player.ID)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	})

	b.Run("Set", func(b *testing.B) {
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			id := uint32(1)
			for pb.Next() {
				player := createTestPlayer(id)
				err := cache.Set(ctx, id, player)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	})

	b.Run("Update", func(b *testing.B) {
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				player.Level++
				player.Gold += 1000
				err := cache.Update(ctx, player.ID, player, UpdateOption{})
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	})

	b.Run("BatchGet", func(b *testing.B) {
		// 准备批量数据
		var keys []uint32
		items := make(map[uint32]Player)
		for i := uint32(1); i <= 100; i++ {
			player := createTestPlayer(i)
			items[i] = player
			keys = append(keys, i)
		}
		err := cache.BatchSet(ctx, items)
		require.NoError(b, err)

		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				_, err := cache.BatchGet(ctx, keys)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	})

	b.Run("BatchSet", func(b *testing.B) {
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			id := uint32(1)
			for pb.Next() {
				items := make(map[uint32]Player)
				for i := uint32(0); i < 100; i++ {
					playerID := id + i
					items[playerID] = createTestPlayer(playerID)
				}
				err := cache.BatchSet(ctx, items)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	})

	b.Run("BatchDelete", func(b *testing.B) {
		// 准备批量数据
		var keys []uint32
		items := make(map[uint32]Player)
		for i := uint32(1); i <= 100; i++ {
			player := createTestPlayer(i)
			items[i] = player
			keys = append(keys, i)
		}
		err := cache.BatchSet(ctx, items)
		require.NoError(b, err)

		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				err := cache.BatchDelete(ctx, keys)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	})

	b.Run("混合操作", func(b *testing.B) {
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			id := uint32(1)
			for pb.Next() {
				// 随机选择操作
				switch b.N % 5 {
				case 0: // Get
					_, _ = cache.Get(ctx, player.ID)
				case 1: // Set
					playerID := id + 1
					player := createTestPlayer(playerID)
					_ = cache.Set(ctx, playerID, player)
				case 2: // Update
					player.Level++
					player.Gold += 1000
					_ = cache.Update(ctx, player.ID, player, UpdateOption{})
				case 3: // BatchGet
					keys := []uint32{1, 2, 3, 4, 5}
					_, _ = cache.BatchGet(ctx, keys)
				case 4: // BatchSet
					items := make(map[uint32]Player)
					for i := uint32(0); i < 5; i++ {
						playerID := id + i + 1
						items[playerID] = createTestPlayer(playerID)
					}
					_ = cache.BatchSet(ctx, items)
				}
			}
		})
	})
}
