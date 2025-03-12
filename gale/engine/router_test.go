package engine

import (
	"bytes"
	"context"
	"fmt"
	"gale/codec/binary"
	"gale/conf"
	"gale/log"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/panjf2000/gnet/v2"
	"github.com/stretchr/testify/assert"
)

// 阶段耗时统计
type StageLatency struct {
	encode    time.Duration // 消息编码
	decode    time.Duration // 消息解码
	route     time.Duration // 路由匹配
	intercept time.Duration // 拦截器执行
	handle    time.Duration // 路由处理
	total     time.Duration // 完整流程
}

func (s *StageLatency) String() string {
	return fmt.Sprintf(
		"\n编码耗时: %v\n解码耗时: %v\n路由匹配耗时: %v\n拦截器耗时: %v\n路由处理耗时: %v\n总耗时: %v",
		s.encode, s.decode, s.route, s.intercept, s.handle, s.total,
	)
}

// 测试消息ID定义
const (
	MsgIDNormal      uint32 = 1   // 普通路由测试
	MsgIDSlice       uint32 = 2   // 切片路由测试
	MsgIDGroup1      uint32 = 100 // 路由分组测试1
	MsgIDGroup2      uint32 = 101 // 路由分组测试2
	MsgIDInterceptor uint32 = 3   // 拦截器测试
)

// 用于记录执行顺序的全局变量
var (
	executionOrder []string
	orderMutex     sync.Mutex
	stageLatency   StageLatency
	latencyMutex   sync.Mutex
	// 添加结果验证通道
	resultChan chan IcResp

	// 新增的全局变量
	interceptorTotal time.Duration // 拦截器总耗时
	chainBuildTotal  time.Duration // 责任链构建总耗时
	routerStats      RouterStats   // 路由处理耗时统计
)

// 记录执行顺序的辅助函数
func recordExecution(name string) {
	orderMutex.Lock()
	executionOrder = append(executionOrder, name)
	orderMutex.Unlock()
}

// 清理执行顺序记录
func clearExecutionOrder() {
	orderMutex.Lock()
	executionOrder = []string{}
	orderMutex.Unlock()
}

// 清理耗时统计
func clearLatency() {
	latencyMutex.Lock()
	stageLatency = StageLatency{}
	latencyMutex.Unlock()
}

// 记录阶段耗时
func recordLatency(stage string, d time.Duration) {
	latencyMutex.Lock()
	defer latencyMutex.Unlock()

	switch stage {
	case "encode":
		stageLatency.encode += d
	case "decode":
		stageLatency.decode += d
	case "route":
		stageLatency.route += d
	case "intercept":
		stageLatency.intercept += d
	case "handle":
		stageLatency.handle += d
	case "total":
		stageLatency.total += d
	}
}

// 1. 测试普通路由
type TestRouter struct {
	BaseRouter
	t *testing.T
}

func (r *TestRouter) PreHandle(request Request) {
	start := time.Now()
	recordExecution("PreHandle")
	atomic.AddInt64((*int64)(&routerStats.PreHandleTime), time.Since(start).Nanoseconds())
}

func (r *TestRouter) Handle(request Request) {
	start := time.Now()
	recordExecution("Handle")
	request.SetResponse("success")
	atomic.AddInt64((*int64)(&routerStats.HandleTime), time.Since(start).Nanoseconds())
	// 发送结果到通道
	resultChan <- request.GetResponse()
}

func (r *TestRouter) PostHandle(request Request) {
	start := time.Now()
	recordExecution("PostHandle")
	atomic.AddInt64((*int64)(&routerStats.PostHandleTime), time.Since(start).Nanoseconds())
}

// 2. 测试切片路由处理器
func sliceHandler1(request Request) {
	start := time.Now()
	recordExecution("SliceHandler1")
	recordLatency("handle", time.Since(start))
}

func sliceHandler2(request Request) {
	start := time.Now()
	recordExecution("SliceHandler2")
	request.SetResponse("slice success")
	recordLatency("handle", time.Since(start))
	// 发送结果到通道
	resultChan <- request.GetResponse()
}

func sliceHandler3(request Request) {
	start := time.Now()
	recordExecution("SliceHandler3")
	recordLatency("handle", time.Since(start))
}

// 3. 测试拦截器
type TestInterceptor struct {
	name string
	t    *testing.T
}

func (i *TestInterceptor) Intercept(chain Chain) IcResp {
	// 记录拦截器进入时间
	start := time.Now()
	recordExecution("Interceptor_" + i.name + "_Before")

	// 执行责任链
	resp := chain.Proceed(chain.Request())

	// 记录拦截器退出
	recordExecution("Interceptor_" + i.name + "_After")

	// 只记录当前拦截器的执行时间，不包括子拦截器的时间
	atomic.AddInt64((*int64)(&interceptorTotal), time.Since(start).Nanoseconds())

	return resp
}

// 测试主函数
func TestRouting(t *testing.T) {
	// 初始化结果通道
	resultChan = make(chan IcResp, 1)
	defer close(resultChan)

	// 创建配置
	cfg := &conf.Config{
		Server: conf.ServerConfig{
			Host:      "127.0.0.1",
			Port:      8889,
			Multicore: true,
			// 设置路由切片模式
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
			EnableCompression:    true,               // 启用压缩
			EnableEncryption:     true,               // 启用加密
			MaxMessageSize:       1024,               // 限制消息大小为1KB
			AesKey:               "1234567890123456", // AES密钥
			AesIv:                "1234567890123456", // AES IV
			CompressionThreshold: 1024,               // 压缩阈值
		},
		Auth: conf.AuthConfig{
			Enabled: false, // 关闭认证
		},
		Log: conf.LogConfig{
			Level:  "debug", // 设置日志级别为 info
			Format: "console",
			Output: "stdout",
		},
		Services: []conf.ServicesConfig{
			{
				Name:     "test",
				MsgRange: [2]uint32{1, 1000},
				Client: conf.ClientCfg{
					Mode:            "stream",
					Target:          "127.0.0.1:50051",
					Timeout:         time.Second * 5,
					MaxRetries:      3,
					RetryDelay:      time.Second,
					StreamQueueSize: 1024,
				},
			},
		},
	}

	// 创建引擎实例
	engine, err := NewGaleEngine(WithConfig(cfg))
	assert.NoError(t, err)

	// 创建编解码器(用于编码消息)
	codec, err := binary.New(true, true, 1024, 1024, []byte("1234567890123456"), []byte("1234567890123456"))
	assert.NoError(t, err)

	// 1. 测试普通路由
	t.Run("Normal Router", func(t *testing.T) {
		// 设置为普通路由模式
		engine.config.Server.RouterSlicesMode = false
		clearExecutionOrder()
		clearLatency()
		executionOrder = make([]string, 0)

		var (
			start       time.Time
			encodeStart time.Time
		)

		engine.AddRouter(MsgIDNormal, &TestRouter{t: t})

		// 创建并编码消息
		encodeStart = time.Now()
		msg, err := codec.NewMessage(MsgIDNormal, []byte("test normal router"))
		assert.NoError(t, err)
		encodedMsg, err := codec.Encode(msg)
		assert.NoError(t, err)
		recordLatency("encode", time.Since(encodeStart))

		// 创建模拟连接并写入编码后的消息
		mockConn := &mockEngineConn{}
		mockConn.buffer.Write(encodedMsg)

		// 解码消息(模拟引擎的解码过程)
		start = time.Now()
		decodedMsg, err := codec.Decode(mockConn.buffer.Bytes())
		assert.NoError(t, err)
		recordLatency("decode", time.Since(start))
		totalStart := time.Now()
		// 创建请求
		req := GetRequest(nil, decodedMsg)
		log.Debugf("[耗时检测]获取路由请求: %.3fμs", float64(time.Since(totalStart).Nanoseconds())/1000)
		// 统计路由匹配耗时
		start = time.Now()
		if !engine.config.Server.RouterSlicesMode {
			_, ok := engine.msgHandler.(*msgHandler).Apis[MsgIDNormal]
			if !ok {
				t.Errorf("路由匹配失败")
				return
			}
		} else {
			_, ok := engine.msgHandler.(*msgHandler).RouterSlices.GetHandlers(MsgIDNormal)
			if !ok {
				t.Errorf("路由匹配失败")
				return
			}
		}
		recordLatency("route", time.Since(start))

		// 执行请求
		start = time.Now()
		engine.msgHandler.Execute(req)

		// 等待结果
		select {
		case result := <-resultChan:
			assert.Equal(t, "success", result)
		case <-time.After(2 * time.Second):
			t.Error("等待路由执行结果超时")
		}

		recordLatency("handle", time.Since(start))

		// 记录总耗时(从编码开始到处理完成的全过程)
		recordLatency("total", time.Since(encodeStart))

		// 验证执行顺序
		assert.Equal(t, []string{
			"PreHandle",
			"Handle",
			"PostHandle",
		}, executionOrder)

		t.Logf("普通路由耗时统计:%v", &stageLatency)
	})

	// 2. 测试切片路由
	t.Run("Slice Router", func(t *testing.T) {
		// 设置为切片路由模式
		clearExecutionOrder()
		clearLatency()
		engine.config.Server.RouterSlicesMode = true
		var (
			start       time.Time
			encodeStart time.Time
		)

		// 打印初始配置
		t.Logf("当前路由模式: RouterSlicesMode=%v", engine.config.Server.RouterSlicesMode)

		engine.AddRouterSlices(MsgIDSlice, sliceHandler1, sliceHandler2, sliceHandler3)

		// 打印注册的处理器
		handlers, ok := engine.msgHandler.(*msgHandler).RouterSlices.GetHandlers(MsgIDSlice)
		t.Logf("MsgIDSlice=%d 处理器注册状态: exists=%v, handlers=%d", MsgIDSlice, ok, len(handlers))

		// 创建并编码消息
		encodeStart = time.Now()
		msg, err := codec.NewMessage(MsgIDSlice, []byte("test slice router"))
		assert.NoError(t, err)
		encodedMsg, err := codec.Encode(msg)
		assert.NoError(t, err)
		recordLatency("encode", time.Since(encodeStart))

		// 创建模拟连接并写入编码后的消息
		mockConn := &mockEngineConn{}
		mockConn.buffer.Write(encodedMsg)

		// 解码消息(模拟引擎的解码过程)
		start = time.Now()
		decodedMsg, err := codec.Decode(mockConn.buffer.Bytes())
		assert.NoError(t, err)
		recordLatency("decode", time.Since(start))

		// 创建请求
		req := GetRequest(nil, decodedMsg)

		// 执行请求
		start = time.Now()
		engine.msgHandler.Execute(req)

		// 等待结果
		select {
		case result := <-resultChan:
			assert.Equal(t, "slice success", result)
		case <-time.After(2 * time.Second):
			t.Error("等待路由执行结果超时")
		}

		recordLatency("handle", time.Since(start))

		// 记录总耗时
		recordLatency("total", time.Since(encodeStart))

		// 验证切片路由的消息流转
		expectedOrder := []string{
			"SliceHandler1",
			"SliceHandler2",
			"SliceHandler3",
		}

		if !assert.Equal(t, expectedOrder, executionOrder) {
			t.Errorf("切片路由消息流转失败！期望顺序: %v, 实际顺序: %v", expectedOrder, executionOrder)
		} else {
			t.Log("消息成功通过所有切片处理器")
		}

		// 只有在出错时才显示详细的耗时统计
		if t.Failed() {
			t.Logf("切片路由耗时统计:%v", &stageLatency)
		}
	})

	// 3. 测试路由分组
	t.Run("Group Router", func(t *testing.T) {
		// 设置为切片路由模式，因为分组路由基于切片路由实现
		engine.config.Server.RouterSlicesMode = true
		clearExecutionOrder()
		clearLatency()

		var (
			start       time.Time
			encodeStart time.Time
		)

		// 创建路由分组
		group := engine.Group(100, 200,
			func(request Request) {
				start = time.Now()
				recordExecution("GroupMiddleware")
				recordLatency("handle", time.Since(start))
			},
		)

		// 添加组内路由
		group.AddHandler(MsgIDGroup1, func(request Request) {
			start = time.Now()
			recordExecution("GroupHandler1")
			recordLatency("handle", time.Since(start))
		})
		group.AddHandler(MsgIDGroup2, func(request Request) {
			start = time.Now()
			recordExecution("GroupHandler2")
			recordLatency("handle", time.Since(start))
		})

		// 在执行请求前添加
		handlers, ok := engine.msgHandler.(*msgHandler).RouterSlices.GetHandlers(MsgIDGroup1)
		t.Logf("执行前检查路由: msgId=%d, exists=%v, handlers=%d", MsgIDGroup1, ok, len(handlers))
		t.Logf("当前RouterSlicesMode设置: %v", engine.config.Server.RouterSlicesMode)
		t.Logf("msgHandler的RouterSlicesMode设置: %v", engine.msgHandler.(*msgHandler).config.Server.RouterSlicesMode)

		// 测试组内第一个路由
		encodeStart = time.Now()
		msg1, err := codec.NewMessage(MsgIDGroup1, []byte("test group router 1"))
		assert.NoError(t, err)
		encodedMsg1, err := codec.Encode(msg1)
		assert.NoError(t, err)
		recordLatency("encode", time.Since(encodeStart))

		mockConn1 := &mockEngineConn{}
		mockConn1.buffer.Write(encodedMsg1)

		start = time.Now()
		decodedMsg1, err := codec.Decode(mockConn1.buffer.Bytes())
		assert.NoError(t, err)
		recordLatency("decode", time.Since(start))

		req1 := GetRequest(nil, decodedMsg1)

		// 执行请求
		start = time.Now()
		engine.msgHandler.Execute(req1)
		recordLatency("handle", time.Since(start))

		// 记录总耗时
		recordLatency("total", time.Since(encodeStart))

		// 验证第一个路由的消息流转
		expectedOrder1 := []string{
			"GroupMiddleware",
			"GroupHandler1",
		}

		if !assert.Equal(t, expectedOrder1, executionOrder) {
			t.Errorf("路由分组1消息流转失败！期望顺序: %v, 实际顺序: %v", expectedOrder1, executionOrder)
		} else {
			t.Log("路由分组1消息成功通过中间件和处理器")
		}

		// 只有在出错时才显示详细的耗时统计
		if t.Failed() {
			t.Logf("路由分组(1)耗时统计:%v", &stageLatency)
		}

		clearExecutionOrder()
		clearLatency()

		// 测试组内第二个路由
		encodeStart = time.Now()
		msg2, err := codec.NewMessage(MsgIDGroup2, []byte("test group router 2"))
		assert.NoError(t, err)
		encodedMsg2, err := codec.Encode(msg2)
		assert.NoError(t, err)
		recordLatency("encode", time.Since(encodeStart))

		mockConn2 := &mockEngineConn{}
		mockConn2.buffer.Write(encodedMsg2)

		start = time.Now()
		decodedMsg2, err := codec.Decode(mockConn2.buffer.Bytes())
		assert.NoError(t, err)
		recordLatency("decode", time.Since(start))

		req2 := GetRequest(nil, decodedMsg2)

		// 执行请求
		start = time.Now()
		engine.msgHandler.Execute(req2)
		recordLatency("handle", time.Since(start))

		// 记录总耗时
		recordLatency("total", time.Since(encodeStart))

		// 验证第二个路由的消息流转
		expectedOrder2 := []string{
			"GroupMiddleware",
			"GroupHandler2",
		}

		if !assert.Equal(t, expectedOrder2, executionOrder) {
			t.Errorf("路由分组2消息流转失败！期望顺序: %v, 实际顺序: %v", expectedOrder2, executionOrder)
		} else {
			t.Log("路由分组2消息成功通过中间件和处理器")
		}

		// 只有在出错时才显示详细的耗时统计
		if t.Failed() {
			t.Logf("路由分组(2)耗时统计:%v", &stageLatency)
		}

		// 在测试代码中添加
		handlers, ok = engine.msgHandler.(*msgHandler).RouterSlices.GetHandlers(MsgIDGroup1)
		t.Logf("分组路由注册状态: msgId=%d, exists=%v, handlers=%d", MsgIDGroup1, ok, len(handlers))
	})

	// 4. 测试拦截器
	t.Run("Interceptors", func(t *testing.T) {
		// 设置为普通路由模式
		engine.config.Server.RouterSlicesMode = false
		clearExecutionOrder()
		clearLatency()

		var (
			start       time.Time
			encodeStart time.Time
		)

		// 添加多个拦截器
		engine.msgHandler.AddInterceptor(&TestInterceptor{name: "First", t: t})
		engine.msgHandler.AddInterceptor(&TestInterceptor{name: "Second", t: t})

		// 添加测试路由
		engine.AddRouter(MsgIDInterceptor, &TestRouter{t: t})

		// 创建并编码消息
		encodeStart = time.Now()
		msg, err := codec.NewMessage(MsgIDInterceptor, []byte("test interceptor"))
		assert.NoError(t, err)
		encodedMsg, err := codec.Encode(msg)
		assert.NoError(t, err)
		recordLatency("encode", time.Since(encodeStart))

		// 创建模拟连接并写入编码后的消息
		mockConn := &mockEngineConn{}
		mockConn.buffer.Write(encodedMsg)

		// 解码消息(模拟引擎的解码过程)
		start = time.Now()
		decodedMsg, err := codec.Decode(mockConn.buffer.Bytes())
		assert.NoError(t, err)
		recordLatency("decode", time.Since(start))

		// 创建请求
		req := GetRequest(nil, decodedMsg)

		// 执行请求(包含拦截器链和路由处理)
		start = time.Now()
		engine.msgHandler.Execute(req)
		processDuration := time.Since(start)

		// 等待结果
		select {
		case result := <-resultChan:
			assert.Equal(t, "success", result)
		case <-time.After(2 * time.Second):
			t.Error("等待路由执行结果超时")
		}

		// 记录总耗时
		recordLatency("total", processDuration)

		// 验证消息是否完整通过了所有拦截器和路由
		expectedOrder := []string{
			"Interceptor_First_Before",
			"Interceptor_Second_Before",
			"PreHandle",
			"Handle",
			"PostHandle",
			"Interceptor_Second_After",
			"Interceptor_First_After",
		}

		// 验证执行顺序
		if !assert.Equal(t, expectedOrder, executionOrder) {
			t.Errorf("消息流转失败！期望顺序: %v, 实际顺序: %v", expectedOrder, executionOrder)
		} else {
			t.Log("消息成功通过所有拦截器和路由处理器")
		}

		// 只有在出错时才显示详细的耗时统计
		if t.Failed() {
			t.Logf("拦截器链耗时统计:%v", &stageLatency)
		}
	})

}

// 测试工具函数
type mockEngineConn struct {
	buffer bytes.Buffer
	ctx    any
}

func (m *mockEngineConn) Read(p []byte) (n int, err error) {
	return m.buffer.Read(p)
}

func (m *mockEngineConn) Write(p []byte) (n int, err error) {
	return m.buffer.Write(p)
}

func (m *mockEngineConn) Peek(n int) ([]byte, error) {
	if n <= 0 {
		n = m.buffer.Len()
	}
	return m.buffer.Bytes()[:n], nil
}

func (m *mockEngineConn) Skip(n int) error {
	m.buffer.Next(n)
	return nil
}

func (m *mockEngineConn) Release() error {
	return nil
}

func (m *mockEngineConn) Len() (size int) {
	return m.buffer.Len()
}

func (m *mockEngineConn) Cap() (size int) {
	return m.buffer.Cap()
}

func (m *mockEngineConn) Malloc(n int) (buf []byte, err error) {
	return make([]byte, n), nil
}

func (m *mockEngineConn) Flush() (err error) {
	return nil
}

func (m *mockEngineConn) AsyncWrite(buf []byte, callback gnet.AsyncCallback) (err error) {
	_, err = m.Write(buf)
	if callback != nil {
		callback(m, err)
	}
	return err
}

func (m *mockEngineConn) AsyncWritev(bs [][]byte, callback gnet.AsyncCallback) (err error) {
	for _, buf := range bs {
		if _, err = m.Write(buf); err != nil {
			break
		}
	}
	if callback != nil {
		callback(m, err)
	}
	return err
}

func (m *mockEngineConn) InboundBuffered() int {
	return m.buffer.Len()
}

func (m *mockEngineConn) OutboundBuffered() int {
	return 0
}

func (m *mockEngineConn) Context() (ctx any) {
	return m.ctx
}

func (m *mockEngineConn) SetContext(ctx any) {
	m.ctx = ctx
}

func (m *mockEngineConn) LocalAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 8888}
}

func (m *mockEngineConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 12345}
}

func (m *mockEngineConn) Wake(callback gnet.AsyncCallback) error {
	if callback != nil {
		callback(m, nil)
	}
	return nil
}

func (m *mockEngineConn) CloseWithCallback(callback gnet.AsyncCallback) (err error) {
	err = m.Close()
	if callback != nil {
		callback(m, err)
	}
	return err
}

func (m *mockEngineConn) Close() (err error) {
	return nil
}

func (m *mockEngineConn) SetDeadline(t time.Time) (err error) {
	return nil
}

func (m *mockEngineConn) SetReadDeadline(t time.Time) (err error) {
	return nil
}

func (m *mockEngineConn) SetWriteDeadline(t time.Time) (err error) {
	return nil
}

func (m *mockEngineConn) Discard(n int) (int, error) {
	discarded := m.buffer.Next(n)
	return len(discarded), nil
}

func (m *mockEngineConn) Dup() (int, error) {
	return m.buffer.Len(), nil
}

func (m *mockEngineConn) Fd() int {
	return 0 // 模拟连接，返回0作为文件描述符
}

func (m *mockEngineConn) Next(n int) ([]byte, error) {
	return m.buffer.Next(n), nil
}

func (m *mockEngineConn) ReadFrom(r io.Reader) (n int64, err error) {
	return io.Copy(&m.buffer, r)
}

func (m *mockEngineConn) SetKeepAlivePeriod(d time.Duration) error {
	return nil
}

func (m *mockEngineConn) SetLinger(sec int) error {
	return nil
}

func (m *mockEngineConn) SetNoDelay(nodelay bool) error {
	return nil
}

func (m *mockEngineConn) SetReadBuffer(bytes int) error {
	return nil
}

func (m *mockEngineConn) SetWriteBuffer(bytes int) error {
	return nil
}

func (m *mockEngineConn) WriteTo(w io.Writer) (n int64, err error) {
	return m.buffer.WriteTo(w)
}

func (m *mockEngineConn) Writev(bs [][]byte) (n int, err error) {
	for _, b := range bs {
		written, err := m.Write(b)
		n += written
		if err != nil {
			return n, err
		}
	}
	return n, nil
}

// 性能测试专用的路由
type PerfTestRouter struct {
	BaseRouter
	t            *testing.T
	successCount *int32 // 成功计数
	totalCount   int    // 总请求数
	doneChan     chan struct{}
}

func (r *PerfTestRouter) Handle(request Request) {
	// 只有在实际路由处理时才计数成功
	atomic.AddInt32(r.successCount, 1)
	request.SetResponse("success")

	// 如果所有消息都已处理完成,发送完成信号
	if atomic.LoadInt32(r.successCount) >= int32(r.totalCount) {
		select {
		case <-r.doneChan: // 避免重复关闭
		default:
			close(r.doneChan)
		}
	}
}

// 性能测试函数
func TestPerformance(t *testing.T) {
	// 1. 创建引擎配置
	cfg := &conf.Config{
		Server: conf.ServerConfig{
			Host:         "127.0.0.1",
			Port:         12345,
			Multicore:    true,
			ReusePort:    true,
			ReuseAddr:    true,
			TCPKeepAlive: true,
			// 添加更多网络优化配置
			TCPNoDelay:      true,                // 禁用 Nagle 算法
			EdgeTriggeredIO: true,                // 使用边缘触发
			LoadBalancing:   "least_connections", // 最小连接数负载均衡
			EventLoops:      4,                   // 增加事件循环数量
			SocketRecvSize:  32768,               // 增加Socket接收缓冲区大小
			SocketSendSize:  32768,               // 增加Socket发送缓冲区大小
			ReadBuffer:      16 * 1024 * 1024,    // 增加读缓冲区大小
			WriteBuffer:     16 * 1024 * 1024,    // 增加写缓冲区大小
		},
		Protocol: conf.ProtocolConfig{
			EnableCompression:    true,               // 启用压缩
			EnableEncryption:     true,               // 启用加密
			MaxMessageSize:       10 * 1024 * 1024,   // 增加消息大小限制到10MB
			AesKey:               "1234567890123456", // AES密钥
			AesIv:                "1234567890123456", // AES IV
			CompressionThreshold: 1024,               // 压缩阈值设为1KB
		},
		Log: conf.LogConfig{
			Level:  "info",
			Format: "console",
			Output: "stdout",
		},
	}

	// 2. 创建引擎实例
	t.Log("创建引擎实例...")
	engine, err := NewGaleEngine(WithConfig(cfg))
	assert.NoError(t, err)

	// 3. 启动引擎
	t.Log("启动引擎...")
	go func() {
		if err := engine.Start(); err != nil {
			t.Errorf("启动引擎失败: %v", err)
		}
	}()

	// 等待引擎启动完成
	time.Sleep(time.Second)

	// 4. 创建测试消息
	t.Log("创建测试消息...")
	// 创建一个更大的测试消息，包含一些重复数据以测试压缩效果
	testData := make([]byte, 1024) // 1KB的测试数据
	for i := 0; i < len(testData); i++ {
		testData[i] = byte(i % 256) // 填充一些重复模式的数据
	}

	msg, err := engine.codec.NewMessage(uint32(1), testData)
	assert.NoError(t, err)
	// 使用引擎的编解码器来编码消息
	encodedMsg, err := engine.codec.Encode(msg)
	assert.NoError(t, err)

	// 5. 创建模拟连接
	t.Log("创建模拟连接...")
	mockConn := &mockEngineConn{}
	conn := NewConnection(1, mockConn, engine.codec)
	mockConn.SetContext(conn)

	// 6. 执行测试
	msgCount := 1000000 // 测试10万条消息
	t.Logf("开始执行 %d 条消息的测试...", msgCount)

	// 添加性能统计
	var (
		sendStart    time.Time
		processStart time.Time
	)

	successCount := int32(0)
	doneChan := make(chan struct{})
	resultChan = make(chan IcResp, msgCount)

	// 注册性能测试路由
	t.Log("注册性能测试路由...")
	engine.AddRouter(1, &PerfTestRouter{
		BaseRouter:   BaseRouter{},
		t:            t,
		successCount: &successCount,
		totalCount:   msgCount,
		doneChan:     doneChan,
	})

	// 发送消息
	t.Log("开始发送消息...")
	sendStart = time.Now()
	processStart = time.Now()

	// 批量发送,每批1000条消息
	batchSize := 1000
	for i := 0; i < msgCount; i += batchSize {
		// 计算本批次实际发送数量
		currentBatch := batchSize
		if i+batchSize > msgCount {
			currentBatch = msgCount - i
		}

		// 批量写入消息
		for j := 0; j < currentBatch; j++ {
			mockConn.buffer.Write(encodedMsg)
		}

		// 一次性处理一批消息
		engine.OnTraffic(mockConn)
		mockConn.buffer.Reset()

		// 每处理完一批,打印进度
		if (i+batchSize)%(msgCount/10) == 0 {
			t.Logf("已处理 %d/%d 条消息...", i+batchSize, msgCount)
		}
	}

	sendDuration := time.Since(sendStart)
	t.Logf("消息发送完成,耗时: %v", sendDuration)

	// 等待处理完成
	t.Log("等待消息处理完成...")
	select {
	case <-doneChan:
		t.Log("所有消息处理完成")
	case <-time.After(10 * time.Second):
		t.Error("等待消息处理超时!")
	}
	processDuration := time.Since(processStart)

	// 计算性能指标
	actualSuccess := atomic.LoadInt32(&successCount)
	qps := float64(actualSuccess) / processDuration.Seconds()
	avgLatency := float64(processDuration.Nanoseconds()) / float64(actualSuccess) / 1000.0 // 转换为微秒

	// 输出性能测试结果
	t.Logf("性能测试结果:")
	t.Logf("消息大小: %d bytes", len(encodedMsg))
	t.Logf("总请求数: %d", msgCount)
	t.Logf("实际成功处理: %d", actualSuccess)
	t.Logf("发送耗时: %v", sendDuration)
	t.Logf("处理耗时: %v", processDuration)
	t.Logf("总耗时: %v", sendDuration+processDuration)
	t.Logf("处理QPS: %.2f", qps)
	t.Logf("平均处理延迟: %.2f us", avgLatency)

	if actualSuccess == 0 {
		t.Error("没有消息被成功处理!")
	}

	// 关闭引擎
	t.Log("测试完成,关闭引擎...")
	engine.Stop(context.Background())
}

type RouterStats struct {
	PreHandleTime  time.Duration
	HandleTime     time.Duration
	PostHandleTime time.Duration
}
