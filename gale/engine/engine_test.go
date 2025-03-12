package engine

import (
	"bytes"
	"context"
	"gale/codec"
	"gale/codec/binary"
	binarycodec "gale/codec/binary"
	"gale/conf"
	"io"
	"math"
	"net"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/panjf2000/gnet/v2"
	"github.com/panjf2000/gnet/v2/pkg/pool/goroutine"
)

// TestEnginePerformance 测试引擎的完整处理流程性能
func TestEnginePerformance(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 创建各种信号通道
	gatewayReady := make(chan struct{}) // 网关就绪信号
	clientsReady := make(chan struct{}) // 所有客户端就绪信号
	allMsgsSent := make(chan struct{})  // 所有消息发送完成信号
	allRespsRecv := make(chan struct{}) // 所有响应接收完成信号
	shutdownDone := make(chan struct{}) // 关闭完成信号

	// 测试参数
	messageSize := 1024                 // 消息大小
	messageCount := 5000000             // 增加到200万条消息
	batchSize := 200                    // 增加批处理大小到100
	concurrency := runtime.NumCPU() * 2 // 增加并发数到CPU核心数的2倍

	// 2. 创建配置
	cfg := &conf.Config{
		Server: conf.ServerConfig{
			Host:             "127.0.0.1",
			Port:             8888,
			Multicore:        true,
			RouterSlicesMode: true,
			// 网络优化
			ReusePort:       true,                // 启用端口重用
			ReuseAddr:       true,                // 启用地址重用
			TCPKeepAlive:    true,                // 启用 TCP keepalive
			TCPNoDelay:      true,                // 禁用 Nagle 算法
			EdgeTriggeredIO: true,                // 使用边缘触发
			LoadBalancing:   "least_connections", // 最小连接数负载均衡
			EventLoops:      2,                   // 事件循环数量
			SocketRecvSize:  16384,               // Socket接收缓冲区大小
			SocketSendSize:  16384,               // Socket发送缓冲区大小
			ReadBuffer:      8 * 1024 * 1024,     // 读缓冲区大小
			WriteBuffer:     8 * 1024 * 1024,     // 写缓冲区大小

		},
		Protocol: conf.ProtocolConfig{
			EnableCompression:    true,               // 压缩
			EnableEncryption:     true,               // 加密
			MaxMessageSize:       8388608,            // 限制消息大小为64KB
			AesKey:               "1234567890123456", // AES密钥
			AesIv:                "1234567890123456", // AES IV
			CompressionThreshold: 8192,               // 增加压缩阈值，减少小消息压缩
		},
		Auth: conf.AuthConfig{
			Enabled: false, // 关闭认证
		},
		Log: conf.LogConfig{
			Level:  "info", // 设置日志级别为 error
			Format: "console",
			Output: "stdout",
		},
	}

	// 3. 创建编解码器
	codec, err := binarycodec.New(
		true,                       // 启用压缩
		true,                       // 启用加密
		8388608,                    // 最大消息大小
		1024,                       // 压缩阈值
		[]byte("1234567890123456"), // AES密钥
		[]byte("1234567890123456"), // AES IV
	)
	if err != nil {
		t.Fatalf("创建编解码器失败: %v", err)
	}
	// 创建客户端事件处理器
	clientEV := &clientEvents{
		tester:     t,
		workerPool: goroutine.Default(),
		packetLen:  messageSize,
		codec:      codec,
		minLatency: math.MaxInt64, // 初始化最小延迟为最大值
	}

	// 创建 gnet 客户端
	clientEV.client, err = gnet.NewClient(clientEV,
		gnet.WithMulticore(true),
		gnet.WithTCPKeepAlive(time.Minute),
		gnet.WithTicker(true),
	)
	if err != nil {
		t.Fatalf("创建客户端失败: %v", err)
	}
	// 准备测试数据
	data := bytes.Repeat([]byte("Hello, World! "), messageSize/16)
	msg, err := codec.NewMessage(1, data)
	if err != nil {
		t.Fatalf("创建消息失败: %v", err)
	}

	// 预编码消息
	encodedMsg, err := codec.Encode(msg)
	if err != nil {
		t.Fatalf("预编码消息失败: %v", err)
	}

	// 创建并启动网关
	t.Log("正在启动网关服务...")
	engine, err := NewGaleEngine(WithConfig(cfg))
	if err != nil {
		t.Fatalf("创建网关引擎失败: %v", err)
	}

	// 注册测试路由 - 直接返回消息
	engine.AddRouterSlices(1, func(request Request) {
		msg := request.GetMessage()

		

		// 发送响应
		conn := request.GetConnection()
		err = conn.SendMsg(msg)
		if err != nil {
			t.Errorf("发送响应失败: %v", err)

			return
		}

	})

	// 启动网关
	go func() {
		if err := engine.Start(); err != nil {
			t.Errorf("启动网关失败: %v", err)
			return
		}
	}()

	// 等待网关就绪
	go func() {
		for i := 0; i < 5; i++ {
			conn, err := net.Dial("tcp", "127.0.0.1:8888")
			if err == nil {
				conn.Close()
				close(gatewayReady)
				t.Log("网关服务已就绪")
				return
			}
			time.Sleep(time.Second)
		}
		t.Fatal("等待网关就绪超时")
	}()

	select {
	case <-gatewayReady:
		t.Log("网关服务就绪确认")
	case <-time.After(10 * time.Second):
		t.Fatal("等待网关就绪超时")
	}

	// 5. 启动所有客户端
	t.Log("正在启动客户端...")
	var (
		failureCount  uint64        // 失败消息数
		sendBytes     uint64        // 发送字节数
		activeClients int32         // 活跃客户端数
		monitorDone   chan struct{} // 监控结束信号
		gcDone        chan struct{} // GC结束信号
		expectedMsgs  uint64        // 期望处理的消息总数
		batchFailures uint64        // 批处理失败次数
		wg            sync.WaitGroup
		clientConns   = make([]gnet.Conn, concurrency)
		clientWg      sync.WaitGroup
		sendWg        sync.WaitGroup
	)

	// 初始化期望处理的消息总数
	expectedMsgs = uint64(messageCount)

	// 在main函数开始时初始化
	monitorDone = make(chan struct{})

	// 启动客户端
	if err = clientEV.client.Start(); err != nil {
		t.Fatalf("启动客户端失败: %v", err)
	}
	defer clientEV.client.Stop()

	// 启动所有客户端连接
	clientWg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func(id int) {
			defer clientWg.Done()

			conn, err := clientEV.client.Dial("tcp", "127.0.0.1:8888")
			if err != nil {
				t.Errorf("客户端连接失败[%d]: %v", id, err)
				return
			}
			clientConns[id] = conn
		}(i)
	}

	// 等待所有客户端连接完成
	clientWg.Wait()

	// 确认所有连接都已经建立
	if atomic.LoadInt32(&clientEV.connected) != int32(concurrency) {
		t.Fatalf("客户端连接数不匹配: 期望 %d, 实际 %d", concurrency, atomic.LoadInt32(&clientEV.connected))
	}

	close(clientsReady)
	t.Log("所有客户端已就绪")

	// 6. 开始测试
	var (
		testStartTime time.Time // 实际测试开始时间
		testEndTime   time.Time // 实际测试结束时间
	)

	startTime := time.Now()
	wg.Add(concurrency)

	// 等待所有客户端就绪后，再记录实际开始时间
	<-clientsReady
	testStartTime = time.Now()

	// 启动消息发送
	sendWg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func(id int, conn gnet.Conn) {
			defer sendWg.Done()
			defer wg.Done()
			defer atomic.AddInt32(&activeClients, -1)

			if conn == nil {
				t.Errorf("客户端连接为空[%d]", id)
				return
			}

			// 计算这个goroutine需要处理的消息数
			msgsPerGoroutine := messageCount / concurrency
			if id < messageCount%concurrency {
				msgsPerGoroutine++
			}

			// 预分配发送缓冲区
			buffers := make([][]byte, batchSize)
			for k := 0; k < batchSize; k++ {
				buffers[k] = encodedMsg
			}

			// 批量发送消息
			for j := 0; j < msgsPerGoroutine; j += batchSize {
				currentBatch := batchSize
				if j+batchSize > msgsPerGoroutine {
					currentBatch = msgsPerGoroutine - j
				}

				// 使用 Writev 批量发送
				n, err := conn.Writev(buffers[:currentBatch])
				if err != nil {
					atomic.AddUint64(&failureCount, 1)
					t.Logf("批量发送失败[goroutine-%d]: %v", id, err)
					continue
				}
				atomic.AddUint64(&sendBytes, uint64(n))

				// 每批次发送后添加小延迟
				time.Sleep(time.Microsecond * 100)
			}
		}(i, clientConns[i])
	}

	// 等待所有消息发送完成
	go func() {
		sendWg.Wait()
		close(allMsgsSent)
	}()

	// 等待所有消息处理完成
	timeout := time.After(30 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			processed := atomic.LoadUint64(&clientEV.processedCount)
			if processed >= uint64(messageCount) {
				t.Log("所有消息处理完成")
				goto DONE
			}
		case <-timeout:
			t.Errorf("等待消息处理超时 - 已处理: %d/%d",
				atomic.LoadUint64(&clientEV.processedCount), messageCount)
			goto DONE
		}
	}

DONE:
	// 等待所有响应处理完成
	wg.Wait()
	testEndTime = time.Now() // 记录实际结束时间
	close(allRespsRecv)
	t.Log("所有响应确认接收完成")

	// 7. 开始优雅关闭
	t.Log("开始优雅关闭...")
	duration := time.Since(startTime)

	// 先关闭网关（优雅关闭）
	t.Log("正在关闭网关服务...")
	engineCloseChan := make(chan struct{})
	go func() {
		engine.Stop(ctx)
		close(engineCloseChan)
	}()

	// 等待网关完全关闭
	select {
	case <-engineCloseChan:
		t.Log("网关服务已完全关闭")
	case <-time.After(10 * time.Second):
		t.Fatal("等待网关关闭超时")
	}

	// 最后关闭所有客户端连接
	t.Log("正在关闭客户端连接...")
	clientCloseChan := make(chan struct{})
	go func() {
		for _, conn := range clientConns {
			conn.Close()
		}
		wg.Wait() // 等待所有客户端 goroutine 完成
		close(clientCloseChan)
	}()

	// 等待所有客户端完全关闭
	select {
	case <-clientCloseChan:
		t.Log("所有客户端已完全关闭")
	case <-time.After(10 * time.Second):
		t.Fatal("等待客户端关闭超时")
	}

	// 8. 所有组件都已完全关闭，现在可以输出测试结果
	close(shutdownDone)
	t.Log("=== 开始输出测试结果 ===")

	actualTotal := atomic.LoadUint64(&clientEV.successCount) + atomic.LoadUint64(&clientEV.failureCount)

	if actualTotal != expectedMsgs {
		t.Errorf("客户端消息总数不匹配: 实际处理 %d, 期望处理 %d", actualTotal, expectedMsgs)
	}

	t.Logf("测试配置:")
	t.Logf("  - 消息大小: %d 字节", messageSize)
	t.Logf("  - 总消息数: %d", messageCount)
	t.Logf("  - 并发数: %d", concurrency)
	t.Logf("  - 批处理大小: %d", batchSize)
	t.Logf("  - 压缩: %v", cfg.Protocol.EnableCompression)
	t.Logf("  - 加密: %v", cfg.Protocol.EnableEncryption)

	t.Logf("  - 成功消息数: %d", atomic.LoadUint64(&clientEV.successCount))
	t.Logf("  - 失败消息数: %d", atomic.LoadUint64(&clientEV.failureCount))
	t.Logf("  - 消息总数: %d/%d (实际/期望)", actualTotal, expectedMsgs)
	t.Logf("  - 发送字节数: %.2f MB", float64(atomic.LoadUint64(&sendBytes))/1024/1024)
	t.Logf("  - 接收字节数: %.2f MB", float64(atomic.LoadUint64(&clientEV.recvBytes))/1024/1024)
	t.Logf("延迟统计:")
	t.Logf("  - 平均延迟: %.2f μs", float64(atomic.LoadInt64(&clientEV.totalLatency))/float64(actualTotal))
	t.Logf("  - 最大延迟: %.2f μs", float64(atomic.LoadInt64(&clientEV.maxLatency)))
	t.Logf("  - 最小延迟: %.2f μs", float64(atomic.LoadInt64(&clientEV.minLatency)))
	t.Logf("")
	t.Logf("性能指标:")
	testDuration := testEndTime.Sub(testStartTime)
	t.Logf("  - 总耗时: %v", duration)
	t.Logf("  - 实际测试时间: %v", testDuration)
	t.Logf("  - 发送吞吐量: %.2f 消息/秒", float64(actualTotal)/testDuration.Seconds())
	t.Logf("  - 发送带宽: %.2f MB/s", float64(atomic.LoadUint64(&sendBytes))/1024/1024/testDuration.Seconds())
	t.Logf("  - 接收带宽: %.2f MB/s", float64(atomic.LoadUint64(&clientEV.recvBytes))/1024/1024/testDuration.Seconds())
	t.Logf("  - 消息成功率: %.2f%%", float64(atomic.LoadUint64(&clientEV.successCount))/float64(actualTotal)*100)
	t.Logf("==============================")

	// 建议添加CPU使用率监控
	var cpuStats runtime.MemStats
	runtime.ReadMemStats(&cpuStats)

	// 在测试结束前添加系统资源统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	t.Logf("系统资源:")
	t.Logf("  - 堆内存使用: %.2f MB", float64(m.Alloc)/1024/1024)
	t.Logf("  - 系统内存: %.2f MB", float64(m.Sys)/1024/1024)
	t.Logf("  - GC次数: %d", m.NumGC)
	t.Logf("  - GC暂停总时间: %v", time.Duration(m.PauseTotalNs))

	// 修改监控goroutine，使用actualTotal计算平均延迟
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				currentTotal := atomic.LoadUint64(&clientEV.successCount) + atomic.LoadUint64(&clientEV.failureCount)
				if currentTotal > 0 {
					t.Logf("实时监控 - 成功: %d, 失败: %d, 批处理失败: %d, 平均延迟: %.2fμs",
						atomic.LoadUint64(&clientEV.successCount),
						atomic.LoadUint64(&clientEV.failureCount),
						atomic.LoadUint64(&batchFailures),
						float64(atomic.LoadInt64(&clientEV.totalLatency))/float64(currentTotal))
				}
			case <-monitorDone:
				return
			}
		}
	}()

	// 修改GC触发器，添加正确的退出机制
	gcDone = make(chan struct{})
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				runtime.GC()
			case <-gcDone:
				return
			}
		}
	}()

	// 输出更详细的统计信息
	t.Logf("详细统计:")
	t.Logf("  - 成功消息数: %d", atomic.LoadUint64(&clientEV.successCount))
	t.Logf("  - 失败消息数: %d", atomic.LoadUint64(&clientEV.failureCount))
	t.Logf("  - 批处理失败数: %d", atomic.LoadUint64(&batchFailures))
	t.Logf("  - 消息总数: %d/%d (实际/期望)", actualTotal, expectedMsgs)
	t.Logf("  - 实际成功率: %.2f%%", float64(atomic.LoadUint64(&clientEV.successCount))/float64(expectedMsgs)*100)
	t.Logf("  - 批处理成功率: %.2f%%", (1-float64(atomic.LoadUint64(&batchFailures))/float64(expectedMsgs/uint64(batchSize)))*100)

	// 在测试结束时关闭所有goroutine
	close(monitorDone)
	close(gcDone)
}

// clientEvents 客户端事件处理器
type clientEvents struct {
	*gnet.BuiltinEventEngine
	tester         *testing.T
	client         *gnet.Client
	connected      int32
	clientActive   int32
	disconnected   int32
	workerPool     *goroutine.Pool
	packetLen      int
	processedCount uint64      // 已处理消息计数
	successCount   uint64      // 成功消息数
	failureCount   uint64      // 失败消息数
	recvBytes      uint64      // 接收字节数
	codec          codec.Codec // 编解码器
	totalLatency   int64       // 总延迟时间(微秒)
	maxLatency     int64       // 最大延迟
	minLatency     int64       // 最小延迟
}

// OnTraffic 处理并计数
func (ev *clientEvents) OnTraffic(c gnet.Conn) gnet.Action {
	data, err := c.Peek(-1)
	if err != nil {
		ev.tester.Logf("读取数据失败: %v", err)
		return gnet.None
	}
	// 处理所有完整的消息
	for len(data) >= ev.codec.GetHeaderSize() {
		startTime := time.Now()
		// 解析协议头 内部已经拷贝
		respMsg, err := ev.codec.Decode(data)
		if err != nil {
			if err == io.ErrShortBuffer {
				break
			} else if err == binary.ErrMessageTooLarge {
				// 消息过大,直接丢弃所有数据
				ev.tester.Logf("消息过大,丢弃所有数据")
				atomic.AddUint64(&ev.failureCount, 1)
				atomic.AddUint64(&ev.processedCount, 1)
				_, _ = c.Discard(len(data))
				return gnet.None
			}
			// 其他解码错误,丢弃头部长度继续尝试
			ev.tester.Logf("解码失败: %v", err)
			atomic.AddUint64(&ev.failureCount, 1)
			atomic.AddUint64(&ev.processedCount, 1)
			_, _ = c.Discard(ev.codec.GetHeaderSize())
			data = data[ev.codec.GetHeaderSize():]
			continue
		}

		// 解码成功,处理消息
		latency := time.Since(startTime).Microseconds()
		atomic.AddInt64(&ev.totalLatency, latency)

		// 更新最大最小延迟
		for {
			oldMax := atomic.LoadInt64(&ev.maxLatency)
			if latency <= oldMax || atomic.CompareAndSwapInt64(&ev.maxLatency, oldMax, latency) {
				break
			}
		}
		for {
			oldMin := atomic.LoadInt64(&ev.minLatency)
			if latency >= oldMin || atomic.CompareAndSwapInt64(&ev.minLatency, oldMin, latency) {
				break
			}
		}

		// 更新统计信息
		msgSize := respMsg.GetOriginalPackLen() + ev.codec.GetHeaderSize()
		atomic.AddUint64(&ev.successCount, 1)
		atomic.AddUint64(&ev.processedCount, 1)
		atomic.AddUint64(&ev.recvBytes, uint64(msgSize))

		// 移除已处理的消息
		data = data[msgSize:]
		_, _ = c.Discard(msgSize)

		// 打印处理进度
		processed := atomic.LoadUint64(&ev.processedCount)
		if processed%1000000 == 0 {
			ev.tester.Logf("消息处理进度: %d, 连接: %s, 当前延迟: %dμs",
				processed, c.RemoteAddr(), latency)
		}

	}

	return gnet.None
}

// OnBoot 引擎启动回调
func (ev *clientEvents) OnBoot(e gnet.Engine) (action gnet.Action) {
	return gnet.None
}

// OnShutdown 引擎关闭回调
func (ev *clientEvents) OnShutdown(e gnet.Engine) {
	atomic.AddInt32(&ev.connected, -1)
	atomic.AddInt32(&ev.clientActive, -1)
}

// OnOpen 连接建立回调
func (ev *clientEvents) OnOpen(c gnet.Conn) (out []byte, action gnet.Action) {
	atomic.AddInt32(&ev.connected, 1)
	atomic.AddInt32(&ev.clientActive, 1)

	return
}

// OnClose 连接关闭回调
func (ev *clientEvents) OnClose(c gnet.Conn, err error) (action gnet.Action) {
	if err != nil && err != io.EOF {
		ev.tester.Logf("连接关闭出错: %v", err)
	}
	atomic.AddInt32(&ev.disconnected, 1)
	atomic.AddInt32(&ev.clientActive, -1)
	return gnet.None
}

// OnTick 定时器回调
func (ev *clientEvents) OnTick() (delay time.Duration, action gnet.Action) {
	delay = 100 * time.Millisecond
	return
}
