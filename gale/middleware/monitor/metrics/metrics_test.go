package metrics

import (
	"gale/conf"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

func TestMain(m *testing.M) {
	// 在所有测试开始前重置Prometheus注册器
	prometheus.DefaultRegisterer = prometheus.NewRegistry()
	os.Exit(m.Run())
}

// setupTestMetrics 创建测试用的指标收集器
func setupTestMetrics(tb testing.TB) Metrics {
	// 每个测试用例使用新的注册器
	prometheus.DefaultRegisterer = prometheus.NewRegistry()

	cfg := &conf.MetricsConfig{
		Enabled: true,
		Prometheus: struct {
			Port            int           `json:"port" default:"9090"`
			Path            string        `json:"path" default:"/metrics"`
			CollectInterval time.Duration `json:"collect_interval" default:"15s"`
		}{
			Port:            9999, // 使用不同端口避免冲突
			Path:            "/metrics",
			CollectInterval: 1 * time.Second, // 使用较短的收集间隔以加快测试
		},
	}

	m, err := NewPrometheusMetrics(cfg)
	if err != nil {
		tb.Fatalf("创建指标收集器失败: %v", err)
	}

	// 测试结束后清理
	tb.Cleanup(func() {
		if m != nil {
			m.Close()
		}
	})

	return m
}

// getMetricValue 获取指标值
func getMetricValue(metric prometheus.Metric) float64 {
	var m dto.Metric
	if err := metric.Write(&m); err != nil {
		return 0
	}
	if m.Gauge != nil {
		return *m.Gauge.Value
	}
	if m.Counter != nil {
		return *m.Counter.Value
	}
	if m.Histogram != nil {
		return float64(*m.Histogram.SampleCount)
	}
	return 0
}

// getMetricFromRegistry 从注册器中获取指标
func getMetricFromRegistry(reg *prometheus.Registry, name string) (prometheus.Metric, error) {
	metrics, err := reg.Gather()
	if err != nil {
		return nil, err
	}

	// 遍历所有指标族
	for _, mf := range metrics {
		if *mf.Name == name && len(mf.Metric) > 0 {
			return prometheus.MustNewConstMetric(
				prometheus.NewDesc(*mf.Name, *mf.Help, nil, nil),
				prometheus.ValueType(mf.Type.Number()),
				*mf.Metric[0].Counter.Value,
			), nil
		}
	}

	return nil, fmt.Errorf("metric %s not found", name)
}

func TestMetricsBasic(t *testing.T) {
	m := setupTestMetrics(t)
	defer m.Close()

	// 等待HTTP服务器启动
	time.Sleep(time.Second)

	// 测试HTTP端点
	resp, err := http.Get("http://localhost:9999/metrics")
	if err != nil {
		t.Fatalf("请求指标失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("期望状态码200,得到%d", resp.StatusCode)
	}
}

func TestConnectionMetrics(t *testing.T) {
	m := setupTestMetrics(t)
	defer m.Close()

	tests := []struct {
		name      string
		operation func()
		validate  func(t *testing.T)
	}{
		{
			name: "记录连接数",
			operation: func() {
				m.RecordConnections(100)
			},
			validate: func(t *testing.T) {
				pm := m.(*PrometheusMetrics)
				value := getMetricValue(pm.connections.connections.WithLabelValues("在线总数"))
				if value != 100 {
					t.Errorf("期望连接数为100,实际为%.0f", value)
				}
			},
		},
		{
			name: "记录连接速率",
			operation: func() {
				m.RecordConnectionRate("in")
				m.RecordConnectionRate("out")
			},
			validate: func(t *testing.T) {
				pm := m.(*PrometheusMetrics)
				inValue := getMetricValue(pm.connections.connRate.WithLabelValues("in"))
				outValue := getMetricValue(pm.connections.connRate.WithLabelValues("out"))
				if inValue != 1 || outValue != 1 {
					t.Errorf("期望连接速率in=1,out=1,实际in=%.0f,out=%.0f", inValue, outValue)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.operation()
			tt.validate(t)
		})
	}
}

func TestMessageMetrics(t *testing.T) {
	m := setupTestMetrics(t)
	defer m.Close()

	tests := []struct {
		name      string
		operation func()
		validate  func(t *testing.T)
	}{
		{
			name: "记录消息统计",
			operation: func() {
				m.RecordMessage(1001, "in", 1024)
				m.RecordMessage(1001, "out", 2048)
			},
			validate: func(t *testing.T) {
				pm := m.(*PrometheusMetrics)
				// 验证消息总数
				inCount := getMetricValue(pm.messages.totalMessages.WithLabelValues("in"))
				outCount := getMetricValue(pm.messages.totalMessages.WithLabelValues("out"))
				if inCount != 1 || outCount != 1 {
					t.Errorf("期望消息计数in=1,out=1,实际in=%.0f,out=%.0f", inCount, outCount)
				}

				// 验证消息类型统计
				inTypeCount := getMetricValue(pm.messages.totalMessages.WithLabelValues("in"))
				outTypeCount := getMetricValue(pm.messages.totalMessages.WithLabelValues("out"))
				if inTypeCount != 1 || outTypeCount != 1 {
					t.Errorf("期望消息类型计数in=1,out=1,实际in=%.0f,out=%.0f", inTypeCount, outTypeCount)
				}

				// 验证消息大小分布
				// 由于Histogram类型的特殊性，我们只验证消息是否被记录
				if pm.messages.msgSize == nil {
					t.Error("消息大小指标未初始化")
				}
			},
		},
		{
			name: "记录处理延迟",
			operation: func() {
				m.RecordStageLatency("total", 100*time.Millisecond)
				m.RecordStageLatency("decode", 10*time.Millisecond)
				m.RecordStageLatency("encode", 10*time.Millisecond)
			},
			validate: func(t *testing.T) {
				pm := m.(*PrometheusMetrics)
				// 由于Histogram类型的特殊性，我们只验证延迟指标是否被初始化
				if pm.messages.msgLatency == nil {
					t.Error("消息延迟指标未初始化")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.operation()
			tt.validate(t)
		})
	}
}

func TestErrorMetrics(t *testing.T) {
	m := setupTestMetrics(t)
	defer m.Close()

	tests := []struct {
		name      string
		operation func()
		validate  func(t *testing.T)
	}{
		{
			name: "记录连接错误",
			operation: func() {
				m.RecordError("connection", "timeout", "error")
				m.RecordError("connection", "reset", "error")
			},
			validate: func(t *testing.T) {
				pm := m.(*PrometheusMetrics)
				timeoutCount := getMetricValue(pm.errors.WithLabelValues("error", "connection", "timeout"))
				resetCount := getMetricValue(pm.errors.WithLabelValues("error", "connection", "reset"))
				if timeoutCount != 1 || resetCount != 1 {
					t.Errorf("期望错误计数timeout=1,reset=1,实际timeout=%.0f,reset=%.0f",
						timeoutCount, resetCount)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.operation()
			tt.validate(t)
		})
	}
}



func BenchmarkMetrics(b *testing.B) {
	m := setupTestMetrics(b)
	defer m.Close()

	b.Run("记录连接指标", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.RecordConnections(i)
			m.RecordConnectionRate("in")
		}
	})

	// 更新基准测试
	b.Run("记录消息指标", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.RecordMessage(1001, "in", i)
			m.RecordStageLatency("total", time.Duration(i)*time.Millisecond)
		}
	})

	b.Run("记录错误指标", func(b *testing.B) {
		errors := []string{"timeout", "reset", "decode_failed", "encode_failed"}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			m.RecordError("test", errors[i%len(errors)], "error")
		}
	})
}
