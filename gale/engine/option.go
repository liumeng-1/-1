package engine

import (
	"gale/codec"
	"gale/conf"

	"gale/middleware/monitor/metrics"
)

// 1. 添加 Option 类型定义
type Option func(*GaleEngine)

// 自定义编码
func WithCodec(codec codec.Codec) Option {
	return func(e *GaleEngine) {
		e.codec = codec
	}
}
func WithConfig(cfg *conf.Config) Option {
	return func(e *GaleEngine) {
		e.config = cfg
	}
}

func WithMetrics(metrics metrics.Metrics) Option {
	return func(e *GaleEngine) {
		e.metrics = metrics
	}
}

// WithOnConnOpen 设置连接建立时的钩子函数
func WithOnConnOpen(hook func(conn Connection)) Option {
	return func(e *GaleEngine) {
		e.onConnOpen = hook
	}
}

// WithOnConnClose 设置连接关闭时的钩子函数
func WithOnConnClose(hook func(conn Connection)) Option {
	return func(e *GaleEngine) {
		e.onConnClose = hook
	}
}
