package log

import (
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
)

// setupTestLogger 设置测试用的日志配置
func setupTestLogger(tb testing.TB) string {
	// 创建临时目录用于测试
	tempDir, err := os.MkdirTemp("", "log_test")
	if err != nil {
		tb.Fatalf("创建临时目录失败: %v", err)
	}

	// 初始化日志
	if err := Init(nil); err != nil {
		tb.Fatalf("初始化日志失败: %v", err)
	}

	return tempDir
}

// cleanupTestLogger 清理测试日志
func cleanupTestLogger(tempDir string) {
	_ = Sync()
	os.RemoveAll(tempDir)
}

// TestLoggerBasic 基本功能测试
func TestLoggerBasic(t *testing.T) {
	tempDir := setupTestLogger(t)
	defer cleanupTestLogger(tempDir)

	tests := []struct {
		name  string
		level string
		log   func(string, ...interface{})
	}{
		{"Debug", "debug", Debugf},
		{"Info", "info", Infof},
		{"Warn", "warn", Warnf},
		{"Error", "error", Errorf},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.log("这是一条%s日志", tt.level)
		})
	}
}

// BenchmarkLoggerLevels 测试不同日志级别的性能
func BenchmarkLoggerLevels(b *testing.B) {
	tempDir := setupTestLogger(b)
	defer cleanupTestLogger(tempDir)

	tests := []struct {
		name string
		log  func(string, ...interface{})
	}{
		{"Debug", Debugf},
		{"Info", Infof},
		{"Warn", Warnf},
		{"Error", Errorf},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tt.log("这是第%d条性能测试日志", i)
			}
		})
	}
}

// BenchmarkLoggerFormats 测试不同日志格式的性能
func BenchmarkLoggerFormats(b *testing.B) {
	formats := []string{"console", "json"}

	for _, format := range formats {
		b.Run(format, func(b *testing.B) {
			tempDir := setupTestLogger(b)
			defer cleanupTestLogger(tempDir)

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				Infof("这是第%d条%s格式的日志", i, format)
			}
		})
	}
}

// BenchmarkLoggerConcurrent 测试并发写入性能
func BenchmarkLoggerConcurrent(b *testing.B) {
	tempDir := setupTestLogger(b)
	defer cleanupTestLogger(tempDir)

	concurrencyLevels := []int{1, 10, 50, 100, 500}

	for _, concurrency := range concurrencyLevels {
		b.Run(fmt.Sprintf("Goroutines-%d", concurrency), func(b *testing.B) {
			b.ResetTimer()
			var wg sync.WaitGroup
			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func(id int) {
					defer wg.Done()
					for j := 0; j < b.N; j++ {
						Infof("并发测试 goroutine-%d: 消息-%d", id, j)
					}
				}(i)
			}
			wg.Wait()
		})
	}
}

// BenchmarkLoggerBurst 测试突发大量日志的性能
func BenchmarkLoggerBurst(b *testing.B) {
	tempDir := setupTestLogger(b)
	defer cleanupTestLogger(tempDir)

	burstSizes := []int{100, 1000, 10000}

	for _, size := range burstSizes {
		b.Run(fmt.Sprintf("Burst-%d", size), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for j := 0; j < size; j++ {
					Infof("突发测试: 批次-%d, 消息-%d", i, j)
				}
			}
		})
	}
}

// BenchmarkLoggerWithFields 测试带字段日志的性能
func BenchmarkLoggerWithFields(b *testing.B) {
	tempDir := setupTestLogger(b)
	defer cleanupTestLogger(tempDir)

	// 模拟一些常见的结构化日志场景
	scenarios := []struct {
		name   string
		fields map[string]interface{}
	}{
		{
			name: "Basic",
			fields: map[string]interface{}{
				"user_id": 12345,
				"action":  "login",
			},
		},
		{
			name: "Complex",
			fields: map[string]interface{}{
				"user_id":   12345,
				"action":    "purchase",
				"item_id":   "ABC123",
				"price":     99.99,
				"timestamp": time.Now().Unix(),
				"metadata": map[string]string{
					"platform": "ios",
					"version":  "1.2.3",
					"region":   "us-west",
				},
			},
		},
	}

	for _, s := range scenarios {
		b.Run(s.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				sugar.With("fields", s.fields).Infof("结构化日志测试 %d", i)
			}
		})
	}
}

// BenchmarkLoggerRotation 测试日志轮转的性能影响
func BenchmarkLoggerRotation(b *testing.B) {
	tempDir := setupTestLogger(b)
	defer cleanupTestLogger(tempDir)

	// 使用较小的MaxSize触发频繁轮转

	if err := Init(nil); err != nil {
		b.Fatalf("初始化日志失败: %v", err)
	}

	// 生成足够大的日志触发轮转
	largeMessage := string(make([]byte, 1024)) // 1KB的消息

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Infof("大量日志测试-%d: %s", i, largeMessage)
	}
}
