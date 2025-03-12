package client

import "time"

// Config 客户端配置
type Config struct {
	Network      string        // 网络类型(tcp/udp/unix)
	Address      string        // 服务器地址
	MultiCore    bool          // 是否启用多核
	Async        bool          // 是否异步处理
	NumClients   int           // 客户端数量
	ReadTimeout  time.Duration // 读取超时时间
	WriteTimeout time.Duration // 写入超时时间
	MaxRetries   int           // 最大重试次数
	RetryInterval time.Duration // 重试间隔

}

// Client 客户端接口
type Client interface {
	// Connect 连接到服务器
	Connect() error
	// Send 发送数据到指定连接
	Send(addr string, data []byte) error
	// Broadcast 广播消息到所有连接
	Broadcast(data []byte) error
	// GetConnections 获取所有连接
	GetConnections() []string
	// Close 关闭客户端
	Close() error
}
