package metrics

import (
	"gale/conf"
	"net/http"
	"time"
)

// Metrics 指标收集接口
type Metrics interface {
	// 连接相关指标
	RecordConnections(count int)           // 记录当前连接数
	RecordConnectionRate(direction string) // 记录连接速率(in/out)

	// 消息相关指标
	RecordMessage(msgID uint32, direction string, size int)  // 记录消息统计
	RecordStageLatency(stage string, duration time.Duration) // 记录处理延迟



	// 错误和警告指标
	RecordError(source string, message string, level string) // 记录错误和警告

	// 管理接口
	Handler() http.Handler // 获取指标HTTP处理器
	Close() error          // 关闭指标收集器
}

// NoopMetrics 空的指标收集器实现(什么都不做)
type NoopMetrics struct{}

func (n *NoopMetrics) Close() error                                                           { return nil }
func (n *NoopMetrics) Handler() http.Handler                                                  { return nil }
func (n *NoopMetrics) RecordConnectionRate(direction string)                                  {}
func (n *NoopMetrics) RecordConnections(count int)                                            {}
func (n *NoopMetrics) RecordError(source string, message string, level string)                {}
func (n *NoopMetrics) RecordMessage(msgID uint32, direction string, size int)                 {}
func (n *NoopMetrics) RecordStageLatency(stage string, duration time.Duration)                {}

type MetricsProvider interface {
	// CreateMetrics 根据配置创建指标收集器
	CreateMetrics(cfg *conf.MetricsConfig) (Metrics, error)
}

// DefaultMetricsProvider 默认的指标收集器提供者
type DefaultMetricsProvider struct{}

// CreateMetrics 创建指标收集器
func (p *DefaultMetricsProvider) CreateMetrics(cfg *conf.MetricsConfig) (Metrics, error) {
	// 如果指标收集被禁用,返回空实现
	if cfg == nil || !cfg.Enabled {
		return &NoopMetrics{}, nil
	}

	// 返回 Prometheus 实现
	return NewPrometheusMetrics(cfg)
}

// NewMetrics 创建指标收集器的便捷方法
func NewMetrics(cfg *conf.MetricsConfig) (Metrics, error) {
	provider := &DefaultMetricsProvider{}
	return provider.CreateMetrics(cfg)
}
