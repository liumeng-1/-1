package cache

import (
	"github.com/prometheus/client_golang/prometheus"
)

// CacheType 缓存类型
type CacheType = string

const (
	// 缓存类型常量
	CacheTypeAll   CacheType = "all"
	CacheTypeLocal CacheType = "local"
	CacheTypeRedis CacheType = "redis"
	CacheTypeMongo CacheType = "mongo"
)

// MetricOperation 缓存操作类型
type MetricOperation = string

const (
	OpHit      MetricOperation = "hit"
	OpMiss     MetricOperation = "miss"
	OpError    MetricOperation = "error"
	OpGet      MetricOperation = "get"
	OpSet      MetricOperation = "set"
	OpDel      MetricOperation = "delete"
	OpBatchGet MetricOperation = "batch_get"
	OpBatchSet MetricOperation = "batch_set"
	OpUptime   MetricOperation = "uptime"
)

// ErrorType 错误类型
type ErrorType = string

const (
	// 错误类型常量
	ErrTypeWrite        ErrorType = "write"
	ErrTypeRead         ErrorType = "read"
	ErrTypeEncode       ErrorType = "encode_key"
	ErrTypeSerialize    ErrorType = "serialize"
	ErrTypeDeserialize  ErrorType = "deserialize"
	ErrTypeInvalidLevel ErrorType = "invalid_level"
)

// CacheCollector 缓存指标采集器
type CacheCollector struct {
	// 命中计数
	hits *prometheus.CounterVec
	// 未命中计数
	misses *prometheus.CounterVec
	// 错误计数
	errors *prometheus.CounterVec
	// 操作延迟
	latency *prometheus.HistogramVec
	// 写入延迟
	writeLatency *prometheus.HistogramVec
}

// NewCacheCollector 创建缓存指标采集器
func NewCacheCollector(namespace string) *CacheCollector {
	// 使用 prometheus.NewRegistry() 创建新的注册器
	return &CacheCollector{
		hits: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "cache_hits_total",
				Help:      "缓存命中次数统计",
			},
			[]string{"cache_type"},
		),

		misses: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "cache_misses_total",
				Help:      "缓存未命中次数统计",
			},
			[]string{"cache_type"},
		),

		errors: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "cache_errors_total",
				Help:      "缓存错误次数统计",
			},
			[]string{"cache_type", "error_type"},
		),

		latency: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "cache_operation_latency_seconds",
				Help:      "缓存操作延迟统计(秒)",
				Buckets:   prometheus.DefBuckets,
			},
			[]string{"cache_type", "operation"},
		),

		writeLatency: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "cache_write_latency_seconds",
				Help:      "缓存写入延迟统计(秒)",
				Buckets:   prometheus.DefBuckets,
			},
			[]string{"cache_type"},
		),
	}
}

// Register 注册所有指标
func (c *CacheCollector) Register(reg prometheus.Registerer) error {
	collectors := []prometheus.Collector{
		c.hits,
		c.misses,
		c.errors,
		c.latency,
		c.writeLatency,
	}

	for _, collector := range collectors {
		if err := reg.Register(collector); err != nil {
			return err
		}
	}
	return nil
}

// RecordHit 记录缓存命中
func (c *CacheCollector) RecordHit(cacheType CacheType) {
	c.hits.WithLabelValues(cacheType).Inc()
}

// RecordMiss 记录缓存未命中
func (c *CacheCollector) RecordMiss(cacheType CacheType) {
	c.misses.WithLabelValues(cacheType).Inc()
}

// RecordError 记录缓存错误
func (c *CacheCollector) RecordError(cacheType CacheType, errorType ErrorType) {
	c.errors.WithLabelValues(cacheType, errorType).Inc()
}

// RecordLatency 记录操作延迟
func (c *CacheCollector) RecordLatency(cacheType CacheType, operation MetricOperation, duration float64) {
	c.latency.WithLabelValues(cacheType, operation).Observe(duration)
}

// RecordWriteLatency 记录写入延迟
func (c *CacheCollector) RecordWriteLatency(cacheType CacheType, duration float64) {
	c.writeLatency.WithLabelValues(cacheType).Observe(duration)
}
