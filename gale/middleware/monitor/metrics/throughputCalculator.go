package metrics

import (
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

type ThroughputCalculator struct {
	mu               sync.Mutex
	lastCounts       map[string]uint64 // 方向 -> 上次计数
	interval         time.Duration
	throughputMetric *prometheus.GaugeVec
	counterMetric    *prometheus.CounterVec
	doneChan         chan struct{} // 使用外部传入的doneChan
}

func NewThroughputCalculator(interval time.Duration, throughput *prometheus.GaugeVec, counter *prometheus.CounterVec, doneChan chan struct{}) *ThroughputCalculator {
	return &ThroughputCalculator{
		lastCounts:       make(map[string]uint64),
		interval:         interval,
		throughputMetric: throughput,
		counterMetric:    counter,
		doneChan:         doneChan, // 使用外部传入的doneChan
	}
}

func (tc *ThroughputCalculator) Run() {
	ticker := time.NewTicker(tc.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			tc.calculate()
		case <-tc.doneChan: // 使用doneChan来控制退出
			return
		}
	}
}

func (tc *ThroughputCalculator) calculate() {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	// 获取所有可能的标签组合
	ch := make(chan prometheus.Metric, 100)
	go func() {
		tc.counterMetric.Collect(ch)
		close(ch)
	}()

	for metric := range ch {
		dtoMetric := &dto.Metric{}
		if err := metric.Write(dtoMetric); err != nil {
			continue
		}

		// 解析标签
		var labels []string
		for _, label := range dtoMetric.Label {
			labels = append(labels, *label.Value)
		}

		// 计算吞吐量
		current := uint64(*dtoMetric.Counter.Value)
		last := tc.lastCounts[strings.Join(labels, ":")]
		rate := float64(current-last) / tc.interval.Seconds()

		// 更新吞吐量指标
		tc.throughputMetric.WithLabelValues(labels...).Set(rate)
		tc.lastCounts[strings.Join(labels, ":")] = current
	}
}
