package metrics

import (
	"context"
	"fmt"
	"gale/conf"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
)

// SystemCollector 系统指标采集器
type SystemCollector struct {
	// CPU使用率指标,按核心统计
	cpuUsage *prometheus.GaugeVec
	// 内:使用指标,包括总量、已用、堆内存等
	memoryUsage *prometheus.GaugeVec
	// 系统负载指标,包括1分钟、5分钟、15分钟负载
	sysLoad *prometheus.GaugeVec
	// Goroutine数量指标
	goroutines prometheus.Gauge
}

// ConnectionCollector 连接指标采集器
type ConnectionCollector struct {
	// 当:连接数指标,按状态统计
	connections *prometheus.GaugeVec
	// 连接速率指标,按方向统计
	connRate *prometheus.CounterVec
}

// MessageCollector 消息指标采集器
type MessageCollector struct {
	// 消:大小分布指标
	msgSize *prometheus.HistogramVec
	// 消息处理延迟指标
	msgLatency *prometheus.HistogramVec
	// 消息吞吐量指标
	msgThroughput *prometheus.GaugeVec
	// 消息总量计数器
	totalMessages *prometheus.CounterVec
}



// PrometheusMetrics Prometheus指标收集器
type PrometheusMetrics struct {
	config   *conf.MetricsConfig
	registry *prometheus.Registry // 添加 registry 字段
	server   *http.Server

	// 采集器分组
	system      SystemCollector
	connections ConnectionCollector
	messages    MessageCollector
	errors      *prometheus.CounterVec

	throughputCalculator *ThroughputCalculator
	closeOnce            sync.Once
	doneChan             chan struct{}
}

// NewPrometheusMetrics 创建新的 Prometheus 指标收集器
func NewPrometheusMetrics(cfg *conf.MetricsConfig) (Metrics, error) {

	reg := prometheus.NewRegistry()
	doneChan := make(chan struct{})

	m := &PrometheusMetrics{
		config:   cfg,
		registry: reg,
		doneChan: doneChan,
	}

	// 初始化各采集器
	if err := m.initCollectors(); err != nil {
		return nil, fmt.Errorf("初始化采集器失败: %v", err)
	}

	// 初始化吞吐量计算器
	m.throughputCalculator = NewThroughputCalculator(
		m.config.Prometheus.CollectInterval,
		m.messages.msgThroughput,
		m.messages.totalMessages,
		doneChan,
	)

	// 启动服务
	if err := m.startServices(); err != nil {
		return nil, fmt.Errorf("启动服务失败: %v", err)
	}

	return m, nil
}

// initCollectors 初始化所有采集器
func (p *PrometheusMetrics) initCollectors() error {
	p.initSystemCollector(p.registry)
	p.initConnectionCollector(p.registry)
	p.initMessageCollector(p.registry)
	p.initErrorCollector(p.registry)
	return nil
}

// startServices 启动所有服务
func (p *PrometheusMetrics) startServices() error {
	// 启动后台采集任务
	go p.startCollectors()

	// 启动HTTP服务
	go p.startServer(p.registry)

	// 启动吞吐量计算器
	go p.throughputCalculator.Run()

	return nil
}

// initSystemCollector 初始化系统指标采集器
// @param reg Prometheus注册器,用于注册系统指标
func (p *PrometheusMetrics) initSystemCollector(reg prometheus.Registerer) {
	factory := promauto.With(reg)
	p.system = SystemCollector{
		cpuUsage: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "gateway_cpu_usage_percent",
				Help: "CPU使用率百分比,按CPU核心统计",
			},
			[]string{"core"},
		),
		memoryUsage: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "gateway_memory_bytes",
				Help: "内存使用情况(字节),包括总内存、已用内存、堆内存和栈内存",
			},
			[]string{"type"},
		),
		sysLoad: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "gateway_load_average",
				Help: "系统负载平均值,包括1分钟、5分钟和15分钟",
			},
			[]string{"period"},
		),
		goroutines: factory.NewGauge(
			prometheus.GaugeOpts{
				Name: "gateway_goroutines_total",
				Help: "当前运行的Goroutine数量",
			},
		),
	}
}

// initErrorCollector 初始化错误采集器
func (p *PrometheusMetrics) initErrorCollector(reg prometheus.Registerer) {
	factory := promauto.With(reg)
	p.errors = factory.NewCounterVec(
		prometheus.CounterOpts{
			Name: "gateway_errors_total",
			Help: "错误和警告计数统计",
		},
		[]string{"level", "source", "message"},
	)
}

// initConnectionCollector 初始化连接指标采集器
// @param reg Prometheus注册器,用于注册连接指标
func (p *PrometheusMetrics) initConnectionCollector(reg prometheus.Registerer) {
	factory := promauto.With(reg)
	p.connections = ConnectionCollector{
		connections: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "gateway_connections_current",
				Help: "当前连接数量,按连接状态(total/active/idle)统计",
			},
			[]string{"state"},
		),
		connRate: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "gateway_connections_total",
				Help: "连接总数统计,按连接方向(in/out)统计",
			},
			[]string{"direction"},
		),
	}
}

// initMessageCollector 初始化消息指标采集器
// @param reg Prometheus注册器,用于注册消息指标
func (p *PrometheusMetrics) initMessageCollector(reg prometheus.Registerer) {
	factory := promauto.With(reg)
	p.messages = MessageCollector{
		msgSize: factory.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "gateway_message_size_bytes",
				Help:    "消息大小分布统计(字节),按消息ID和方向统计",
				Buckets: prometheus.ExponentialBuckets(64, 2, 8),
			},
			[]string{"msg_id", "direction"},
		),
		msgLatency: factory.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "gateway_message_duration_seconds",
				Help:    "消息处理时间(秒),按处理阶段统计",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"stage"},
		),
		msgThroughput: factory.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "gateway_messages_per_second",
				Help: "消息处理速率(每秒),按消息方向(in/out)统计",
			},
			[]string{"direction"},
		),
		totalMessages: factory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "gateway_messages_total",
				Help: "已处理消息总数,按消息方向(in/out)统计",
			},
			[]string{"direction"},
		),
	}
}



func (p *PrometheusMetrics) startCollectors() {
	ticker := time.NewTicker(p.config.Prometheus.CollectInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			p.collectSystemMetrics()
			p.collectRuntimeMetrics()
		case <-p.doneChan:
			return
		}
	}
}

// collectSystemMetrics 优化系统指标采集
func (p *PrometheusMetrics) collectSystemMetrics() {
	// CPU使用率 - 使用更短的采样周期
	if percents, err := cpu.Percent(100*time.Millisecond, true); err == nil {
		for core, usage := range percents {
			p.system.cpuUsage.WithLabelValues(fmt.Sprintf("核心%d", core)).Set(usage)
		}
	}

	// 内存使用 - 使用虚拟内存和物理内存分开统计
	if vmStat, err := mem.VirtualMemory(); err == nil {
		p.system.memoryUsage.WithLabelValues("虚拟内存总量").Set(float64(vmStat.Total))
		p.system.memoryUsage.WithLabelValues("虚拟内存使用").Set(float64(vmStat.Used))
		p.system.memoryUsage.WithLabelValues("虚拟内存空闲").Set(float64(vmStat.Free))
		p.system.memoryUsage.WithLabelValues("虚拟内存缓存").Set(float64(vmStat.Cached))
	}

	// 系统负载 - 添加更多指标
	if loadAvg, err := load.Avg(); err == nil {
		p.system.sysLoad.WithLabelValues("1分钟").Set(loadAvg.Load1)
		p.system.sysLoad.WithLabelValues("5分钟").Set(loadAvg.Load5)
		p.system.sysLoad.WithLabelValues("15分钟").Set(loadAvg.Load15)
	}
}

// collectRuntimeMetrics 优化运行时指标采集
func (p *PrometheusMetrics) collectRuntimeMetrics() {
	// Goroutine数量
	p.system.goroutines.Set(float64(runtime.NumGoroutine()))

	// GC统计
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	// 内存使用情况
	p.system.memoryUsage.WithLabelValues("堆内存分配").Set(float64(memStats.HeapAlloc))
	p.system.memoryUsage.WithLabelValues("堆内存系统").Set(float64(memStats.HeapSys))
	p.system.memoryUsage.WithLabelValues("堆内存空闲").Set(float64(memStats.HeapIdle))
	p.system.memoryUsage.WithLabelValues("堆内存使用").Set(float64(memStats.HeapInuse))
	p.system.memoryUsage.WithLabelValues("栈内存使用").Set(float64(memStats.StackInuse))
	p.system.memoryUsage.WithLabelValues("栈内存系统").Set(float64(memStats.StackSys))
	// GC统计
	p.system.memoryUsage.WithLabelValues("GC下次触发").Set(float64(memStats.NextGC))
	p.system.memoryUsage.WithLabelValues("GC上次时间").Set(float64(memStats.LastGC))
	p.system.memoryUsage.WithLabelValues("GC执行次数").Set(float64(memStats.NumGC))
	p.system.memoryUsage.WithLabelValues("GC CPU占比").Set(memStats.GCCPUFraction)
}

// 以下是业务指标接口实现
// RecordConnection 记录当前连接数
// state: 连接状态
// count: 连接数量
func (p *PrometheusMetrics) RecordConnections(count int) {
	p.connections.connections.WithLabelValues("在线总数").Set(float64(count))
}

// RecordConnectionEvent 记录连接事件
// direction: 连接方向(in/out)
func (p *PrometheusMetrics) RecordConnectionRate(direction string) {

	p.connections.connRate.WithLabelValues(direction).Inc()
}

// RecordMessage 记录消息统计
// direction: 消息方向(in/out)
// size: 消息大小(字节)
func (p *PrometheusMetrics) RecordMessage(msgID uint32, direction string, size int) {
	// 转换 msgID 为字符串，因为 Prometheus 标签值必须是字符串
	msgIDStr := fmt.Sprintf("%d", msgID)

	// 记录消息大小
	p.messages.msgSize.WithLabelValues(msgIDStr, direction).Observe(float64(size))
	// 记录消息总数
	p.messages.totalMessages.WithLabelValues(direction).Inc()
}

// RecordStageLatency 记录各阶段处理延迟
// stage: 处理阶段
// duration: 处理耗时
func (p *PrometheusMetrics) RecordStageLatency(stage string, duration time.Duration) {

	p.messages.msgLatency.WithLabelValues(stage).Observe(duration.Seconds())
}


// RecordError 记录错误
// phase: 错误发生阶段
// code: 错误码
func (p *PrometheusMetrics) RecordError(source string, message string, level string) {
	p.errors.WithLabelValues(level, source, message).Inc()
}

// Handler 返回HTTP处理器
// 返回值: http.Handler Prometheus指标接口处理器
func (p *PrometheusMetrics) Handler() http.Handler {
	return p.server.Handler
}

// startServer 优化HTTP服务器配置
func (p *PrometheusMetrics) startServer(reg prometheus.Registerer) {
	p.server = &http.Server{
		Addr: fmt.Sprintf(":%d", p.config.Prometheus.Port),
		Handler: promhttp.HandlerFor(reg.(*prometheus.Registry), promhttp.HandlerOpts{
			MaxRequestsInFlight: 10,               // 限制并发请求数
			Timeout:             30 * time.Second, // 设置超时时间
			EnableOpenMetrics:   true,             // 启用 OpenMetrics 格式
		}),
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 3 * time.Second,
	}

	if err := p.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Printf("prometheus指标服务启动失败: %v\n", err)
	}
}

// Close 优雅关闭所有服务
func (p *PrometheusMetrics) Close() error {
	var err error
	p.closeOnce.Do(func() {
		// 关闭所有服务
		close(p.doneChan)

		// 关闭HTTP服务器
		if p.server != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if e := p.server.Shutdown(ctx); e != nil {
				err = fmt.Errorf("关闭HTTP服务器失败: %v", e)
			}
		}
	})
	return err
}

// 其他接口方法类似实现...
