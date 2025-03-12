package tcp

import (
	"context"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"gale/client"

	"github.com/panjf2000/gnet/v2"
	"github.com/panjf2000/gnet/v2/pkg/pool/goroutine"
)

// handler 客户端连接处理器
type handler struct {
	network string      // 网络类型
	rspCh   chan []byte // 响应数据通道
	data    []byte      // 数据缓冲区
}

// tcpClient TCP客户端实现
type tcpClient struct {
	*gnet.BuiltinEventEngine
	config       *client.Config     // 客户端配置
	client       *gnet.Client       // gnet客户端实例
	connected    int32              // 已连接数量
	disconnected int32              // 已断开连接数量
	clientActive int32              // 活跃客户端数量
	workerPool   *goroutine.Pool    // 工作协程池
	ctx          context.Context    // 上下文
	cancel       context.CancelFunc // 取消函数
	conns        sync.Map           // 连接管理器
}

// New 创建新的TCP客户端
func New(config *client.Config, opts ...gnet.Option) (client.Client, error) {
	if config == nil {
		config = &client.Config{
			Network:       "tcp",
			Address:       "127.0.0.1:9999",
			MultiCore:     true,
			Async:         false,
			NumClients:    1,
			ReadTimeout:   5 * time.Second,
			WriteTimeout:  5 * time.Second,
			RetryInterval: 3 * time.Second,
			MaxRetries:    3,
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	c := &tcpClient{
		config:     config,
		ctx:        ctx,
		cancel:     cancel,
		workerPool: goroutine.Default(),
	}

	// 添加基本选项
	defaultOpts := []gnet.Option{
		gnet.WithMulticore(config.MultiCore),
		gnet.WithTCPKeepAlive(time.Minute),
		gnet.WithTicker(true),
	}
	opts = append(defaultOpts, opts...)

	var err error
	c.client, err = gnet.NewClient(c, opts...)
	if err != nil {
		return nil, fmt.Errorf("创建客户端失败: %v", err)
	}

	return c, nil
}

// OnBoot 实现gnet.EventHandler接口
func (c *tcpClient) OnBoot(eng gnet.Engine) (action gnet.Action) {
	fmt.Printf("客户端启动成功, 配置: %+v\n", c.config)
	return
}

// OnShutdown 实现gnet.EventHandler接口
func (c *tcpClient) OnShutdown(eng gnet.Engine) {
	fmt.Printf("客户端关闭\n")
	c.workerPool.Release()
}

// OnOpen 实现gnet.EventHandler接口
func (c *tcpClient) OnOpen(conn gnet.Conn) (out []byte, action gnet.Action) {
	h := &handler{
		network: c.config.Network,
		rspCh:   make(chan []byte, 100),
		data:    make([]byte, 0),
	}
	conn.SetContext(h)

	atomic.AddInt32(&c.connected, 1)
	atomic.AddInt32(&c.clientActive, 1)
	c.conns.Store(conn.RemoteAddr().String(), conn)

	fmt.Printf("连接建立: %s\n", conn.RemoteAddr().String())

	return nil, gnet.None
}

// OnClose 实现gnet.EventHandler接口
func (c *tcpClient) OnClose(conn gnet.Conn, err error) (action gnet.Action) {
	if err != nil {
		fmt.Printf("连接关闭出错: %v\n", err)
	}

	atomic.AddInt32(&c.disconnected, 1)
	atomic.AddInt32(&c.clientActive, -1)
	c.conns.Delete(conn.RemoteAddr().String())

	fmt.Printf("连接关闭: %s\n", conn.RemoteAddr().String())

	// 如果所有客户端都已断开，则关闭
	if atomic.LoadInt32(&c.clientActive) == 0 {
		return gnet.Shutdown
	}
	return gnet.None
}

// OnTraffic 实现gnet.EventHandler接口
func (c *tcpClient) OnTraffic(conn gnet.Conn) (action gnet.Action) {
	h := conn.Context().(*handler)

	// 读取数据
	buf, err := conn.Next(-1)
	if err != nil {
		if err != io.EOF {
			fmt.Printf("读取数据错误: %v\n", err)
		}
		return
	}

	// 处理PING响应
	if string(buf) == "PING\r\n" {
		h.data = nil
		return
	}

	h.data = append(h.data, buf...)

	// 异步处理
	if c.config.Async {
		_ = c.workerPool.Submit(func() {
			h.rspCh <- h.data
			h.data = nil
		})
		return
	}

	// 同步处理
	h.rspCh <- h.data
	h.data = nil
	return
}

// OnTick 实现定时器回调
func (c *tcpClient) OnTick() (time.Duration, gnet.Action) {
	return 15 * time.Millisecond, gnet.None
}

// Connect 连接到服务器
func (c *tcpClient) Connect() error {
	if err := c.client.Start(); err != nil {
		return fmt.Errorf("启动客户端失败: %v", err)
	}

	// 创建多个客户端连接
	for i := 0; i < c.config.NumClients; i++ {
		if err := c.connectWithRetry(); err != nil {
			return err
		}
	}

	return nil
}

// connectWithRetry 带重试的连接
func (c *tcpClient) connectWithRetry() error {
	var err error
	for i := 0; i < c.config.MaxRetries; i++ {
		conn, err := c.client.Dial(c.config.Network, c.config.Address)
		if err == nil {
			c.conns.Store(conn.RemoteAddr().String(), conn)
			return nil
		}

		fmt.Printf("连接失败，正在重试(%d/%d): %v\n", i+1, c.config.MaxRetries, err)
		time.Sleep(c.config.RetryInterval)
	}
	return fmt.Errorf("连接服务器失败，已重试%d次: %v", c.config.MaxRetries, err)
}

// Send 发送数据到指定连接
func (c *tcpClient) Send(addr string, data []byte) error {
	conn, ok := c.conns.Load(addr)
	if !ok {
		return fmt.Errorf("连接不存在: %s", addr)
	}

	gconn := conn.(gnet.Conn)
	h := gconn.Context().(*handler)

	// 发送数据
	_, err := gconn.Write(data)
	if err != nil {
		return fmt.Errorf("发送数据失败: %v", err)
	}

	// 等待响应
	select {
	case response := <-h.rspCh:
		fmt.Printf("收到响应: %s\n", string(response))
	case <-time.After(c.config.ReadTimeout):
		return fmt.Errorf("等待响应超时")
	}

	return nil
}

// Broadcast 广播消息到所有连接
func (c *tcpClient) Broadcast(data []byte) error {
	var lastErr error
	c.conns.Range(func(key, value interface{}) bool {
		addr := key.(string)
		if err := c.Send(addr, data); err != nil {
			lastErr = err
			fmt.Printf("广播到%s失败: %v\n", addr, err)
		}
		return true
	})
	return lastErr
}

// GetConnections 获取所有连接
func (c *tcpClient) GetConnections() []string {
	var addrs []string
	c.conns.Range(func(key, _ interface{}) bool {
		addrs = append(addrs, key.(string))
		return true
	})
	return addrs
}

// Close 关闭客户端
func (c *tcpClient) Close() error {
	c.cancel()
	c.conns.Range(func(_, value interface{}) bool {
		conn := value.(gnet.Conn)
		conn.Close()
		return true
	})
	return c.client.Stop()
}
