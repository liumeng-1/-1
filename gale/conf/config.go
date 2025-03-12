package conf

import (
	"fmt"
	"strings"
	"time"
)

// Config 网关配置
type Config struct {
	Server   ServerConfig   `json:"server"`   // 服务器配置
	Protocol ProtocolConfig `json:"protocol"` // 协议配置
	Log      LogConfig      `json:"log"`      // 日志配置

	Metrics   MetricsConfig    `json:"metrics"`    // 指标配置
	Auth      AuthConfig       `json:"auth"`       // 认证配置
	IPControl IPControlConfig  `json:"ip_control"` // DDoS防护配置
	Services  []ServicesConfig `json:"services"`   // 服务配置

}

// ServerConfig 服务器配置
type ServerConfig struct {
	Name string `json:"name" default:"Gale"`
	Host string `json:"host" default:"0.0.0.0"`
	Port int    `json:"port" default:"8888"`

	// 多核心支持
	Multicore    bool `json:"multicore" default:"true"`      // 是否启用多核
	LockOSThread bool `json:"lock_os_thread" default:"true"` // 是否锁定线程

	// 路由配置
	RouterSlicesMode bool `json:"router_slices_mode" default:"false"` // 是否启用路由切片模式

	// 网络优化
	ReusePort bool `json:"reuse_port" default:"true"` // 是否启用端口重用
	ReuseAddr bool `json:"reuse_addr" default:"true"` // 是否启用地址重用

	// TCP配置
	TCPNoDelay      bool          `json:"tcp_nodelay" default:"true"`     // 是否禁用Nagle算法
	TCPKeepAlive    bool          `json:"tcp_keepalive" default:"true"`   // 是否启用TCP Keep-Alive
	KeepAlivePeriod time.Duration `json:"keepalive_period" default:"60s"` // TCP Keep-Alive周期

	// 负载均衡
	LoadBalancing string `json:"load_balancing" default:"least_connections"` // 负载均衡策略(least_connections/round_robin)

	// 边缘触发模式配置
	EdgeTriggeredIO bool `json:"edge_triggered_io" default:"true"` // 是否启用边缘触发模式

	// 多播和设备绑定配置
	MulticastInterfaceIndex int    `json:"multicast_interface_index" default:"0"` // 多播接口索引
	BindDevice              string `json:"bind_device" default:""`                // 绑定的网络设备名称
	Ticker                  bool   `json:"ticker" default:"true"`                 // 是否启用ticker

	// 网络参数
	EventLoops     int `json:"event_loops" default:"2"`          // 事件循环数量
	SocketRecvSize int `json:"socket_recv_size" default:"16384"` // Socket接收缓冲区大小
	SocketSendSize int `json:"socket_send_size" default:"16384"` // Socket发送缓冲区大小
	ReadBuffer     int `json:"read_buffer" default:"8192"`       // 读缓冲区大小
	WriteBuffer    int `json:"write_buffer" default:"8192"`      // 写缓冲区大小

}

// ProtocolConfig 协议配置
type ProtocolConfig struct {
	EnableCompression    bool   `json:"enable_compression" default:"true"`
	EnableEncryption     bool   `json:"enable_encryption" default:"true"`
	AesKey               string `json:"aes_key" default:"1234567890123456"`
	AesIv                string `json:"aes_iv" default:"1234567890123456"`
	MaxMessageSize       uint32 `json:"max_message_size" default:"8388608"`
	CompressionThreshold int    `json:"compression_threshold" default:"1024"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `json:"level" default:"info"`
	Format     string `json:"format" default:"console"`
	Output     string `json:"output" default:"stdout"`
	MaxSize    int    `json:"max_size" default:"500"`
	MaxBackups int    `json:"max_backups" default:"30"`
	MaxAge     int    `json:"max_age" default:"90"`
	Compress   bool   `json:"compress" default:"true"`
}

// MetricsConfig 指标配置
type MetricsConfig struct {
	Enabled bool `json:"enabled" default:"true"` // 是否启用指标收集

	// Prometheus相关配置
	Prometheus struct {
		Port            int           `json:"port" default:"9090"`            // 监听端口
		Path            string        `json:"path" default:"/metrics"`        // 指标路径
		CollectInterval time.Duration `json:"collect_interval" default:"15s"` // 指标收集间隔
	} `json:"prometheus"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Enabled     bool              `json:"enabled" default:"true"`     // 是否启用认证
	AuthTimeout time.Duration     `json:"auth_timeout" default:"30s"` // 认证超时时间
	AppSecrets  map[string]string `json:"app_secrets"`                // 应用密钥
}

// IPControlConfig DDoS防护配置
type IPControlConfig struct {
	Enabled   bool          `json:"enabled" default:"true"`   // 是否启用
	RateLimit float64       `json:"rate_limit" default:"100"` // IP限制速率(次/秒)
	Burst     int           `json:"burst" default:"200"`      // 突发连接数
	BlockTime time.Duration `json:"block_time" default:"1h"`  // 封禁时间
	Whitelist []string      `json:"whitelist"`                // IP白名单
	Blacklist []string      `json:"blacklist"`                // IP黑名单
}

// RPCConfig RPC配置
type ClientCfg struct {
	Mode            string        `json:"mode" default:"Game"`               // 通信模式: call_method/forward/stream
	Target          string        `json:"target" default:"127.0.0.1:8888"`   // 直连地址
	Timeout         time.Duration `json:"timeout" default:"30s"`             // 超时时间
	RetryDelay      time.Duration `json:"retry_delay" default:"1s"`          // 重试间隔
	MaxRetries      int           `json:"max_retries" default:"3"`           // 最大重试次数
	StreamQueueSize uint64        `json:"stream_queue_size" default:"32768"` // 流模式队列大小
}

// 服务配置
type ServicesConfig struct {
	Name     string    `json:"name"`      // 服务名称
	MsgRange [2]uint32 `json:"msg_range"` // 消息ID范围 [开始ID, 结束ID]

	Client ClientCfg `json:"client"` // RPC配置
}

// Validate 验证配置
func (c *Config) Validate() error {

	// 2. 验证网络配置
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("port必须在1-65535之间")
	}

	// 3. 验证日志配置
	if c.Log.Level == "" {
		return fmt.Errorf("log.level不能为空")
	}
	if c.Log.Format == "" {
		return fmt.Errorf("log.format不能为空")
	}

	return nil
}

var (
	galeLogo = `
             ██████╗  █████╗ ██╗     ███████╗                
            ██╔════╝ ██╔══██╗██║     ██╔════╝                
            ██║  ███╗███████║██║     █████╗                  
            ██║   ██║██╔══██║██║     ██╔══╝                  
            ╚██████╔╝██║  ██║███████╗███████╗                
             ╚═════╝ ╚═╝  ╚═╝╚══════╝╚══════╝                   `
	//网关logo
	gatewayLogo = 
`██████╗  █████╗ ████████╗███████╗██╗    ██╗ █████╗ ██╗   ██╗
██╔════╝ ██╔══██╗╚══██╔══╝██╔════╝██║    ██║██╔══██╗╚██╗ ██╔╝
██║  ███╗███████║   ██║   █████╗  ██║ █╗ ██║███████║ ╚████╔╝ 
██║   ██║██╔══██║   ██║   ██╔══╝  ██║███╗██║██╔══██║  ╚██╔╝  
╚██████╔╝██║  ██║   ██║   ███████╗╚███╔███╔╝██║  ██║   ██║   
 ╚═════╝ ╚═╝  ╚═╝   ╚═╝   ╚══════╝ ╚══╝╚══╝ ╚═╝  ╚═╝   ╚═╝ `
	//游戏LOGO
	gameLogo = 
`	   ██████╗  █████╗ ███╗   ███╗███████╗
	  ██╔════╝ ██╔══██╗████╗ ████║██╔════╝
	  ██║  ███╗███████║██╔████╔██║█████╗  
	  ██║   ██║██╔══██║██║╚██╔╝██║██╔══╝  
	  ╚██████╔╝██║  ██║██║ ╚═╝ ██║███████╗
	   ╚═════╝ ╚═╝  ╚═╝╚═╝     ╚═╝╚══════╝`
)

// 添加一个计算字符串显示宽度的函数
func displayWidth(s string) int {
	width := 0
	for _, r := range s {
		if r > 255 {
			width += 2 // 中文字符占用2个宽度
		} else {
			width += 1 // ASCII字符占用1个宽度
		}
	}
	return width
}

const (
	//常量用来判断显示什么logo
	GatewayLogo = "gateway"
	GameLogo    = "game"
)

// 显示配置信息的改进版本
func (c *Config) Show(logoType string) {
	// 常量定义
	const (
		totalWidth   = 67                     // 总显示宽度
		leftWidth    = 15                     // 左侧键区域宽度(包含边框)
		rightWidth   = totalWidth - leftWidth // 右侧值区域宽度(包含边框)
		titlePadding = 0                      // 标题两侧填充

	)

	// 生成动态标题
	title := fmt.Sprintf(" Gateway配置")
	titleLine := fmt.Sprintf(
		"╔%s╦%s╗",
		strings.Repeat("═", leftWidth-2),
		centerPad(title, rightWidth-2, "═", titlePadding),
	)

	// 生成分隔线
	separator := fmt.Sprintf(
		"╠%s╬%s╣",
		strings.Repeat("═", leftWidth-2),
		strings.Repeat("═", rightWidth-2),
	)

	// 生成底部边框
	bottomLine := fmt.Sprintf(
		"╚%s╩%s╝",
		strings.Repeat("═", leftWidth-2),
		strings.Repeat("═", rightWidth-2),
	)

	// 打印LOGO和标题
	fmt.Println(galeLogo)
	if logoType == GatewayLogo {
		fmt.Println(gatewayLogo)
	} else if logoType == GameLogo {
		fmt.Println(gameLogo)
	}
	fmt.Println(titleLine)
	// 配置项生成函数
	printRow := func(left, right string) {
		leftPart := centerPad(left, leftWidth-2, " ")
		rightPart := centerPad(right, rightWidth-2, " ")
		fmt.Printf("║%s║%s║\n", leftPart, rightPart)
	}

	// 基础信息
	printRow("监听地址", fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port))
	fmt.Println(separator)

	// 服务器配置
	printRow("多核处理", fmt.Sprintf("多可核心：%-6v 线程锁定: %-6v", c.Server.Multicore, c.Server.LockOSThread))
	printRow("网络优化", fmt.Sprintf("端口复用: %-6v 地址复用: %-6v", c.Server.ReusePort, c.Server.ReuseAddr))
	printRow("TCP配置", fmt.Sprintf("NoDelay: %-6v KeepAlive: %v", c.Server.TCPNoDelay, c.Server.KeepAlivePeriod))
	fmt.Println(separator)

	// 协议配置
	printRow("消息压缩", fmt.Sprintf("启用压缩：%-6v (阈值: %dKB)", c.Protocol.EnableCompression, c.Protocol.CompressionThreshold/1024))
	printRow("消息加密", fmt.Sprintf("启用加密：%-6v (密钥: %s)", c.Protocol.EnableEncryption, maskString(c.Protocol.AesKey, 6)))
	printRow("消息限制", fmt.Sprintf("最大尺寸: %dMB", c.Protocol.MaxMessageSize/(1024*1024)))
	fmt.Println(separator)

	// 安全配置
	printRow("认证系统", fmt.Sprintf("开启认证：%-6v (超时: %v)", c.Auth.Enabled, c.Auth.AuthTimeout))
	printRow("IP防护", fmt.Sprintf("限速: %.0f/秒 封禁: %v", c.IPControl.RateLimit, c.IPControl.BlockTime))
	fmt.Println(separator)

	// 监控配置
	printRow("指标收集", fmt.Sprintf("开启指标：%-6v (采样率: %v)", c.Metrics.Enabled, c.Metrics.Prometheus.CollectInterval))

	fmt.Println(separator)

	// 日志配置
	printRow("日志输出", fmt.Sprintf("级别: %-6s 格式: %-6s 目录: %-6s", strings.ToUpper(c.Log.Level), c.Log.Format, c.Log.Output))
	printRow("日志归档", fmt.Sprintf("保留: %-3d天 备份: %-3d个 最大: %dMB 压缩: %v", c.Log.MaxAge, c.Log.MaxBackups, c.Log.MaxSize, c.Log.Compress))

	fmt.Println(separator)

	// 显示服务配置
	printRow("已注册服务", fmt.Sprintf("数量: %d", len(c.Services)))
	for _, svc := range c.Services {
		// 格式化服务信息，保持对齐
		info := fmt.Sprintf("消息范围: %-11s 目标: %-15s ", fmt.Sprintf("%d-%d", svc.MsgRange[0], svc.MsgRange[1]), svc.Client.Target)
		printRow(fmt.Sprintf("%-10s", svc.Name), info)
	}

	fmt.Println(bottomLine)
}

// 居中填充工具函数
func centerPad(s string, width int, padStr string, extraPad ...int) string {
	actualWidth := displayWidth(s)
	if actualWidth >= width {
		return s
	}

	padding := width - actualWidth
	leftPadding := padding / 2
	rightPadding := padding - leftPadding

	// 处理额外填充
	if len(extraPad) > 0 {
		addPadding := extraPad[0]
		leftPadding += addPadding
		rightPadding += addPadding
	}

	return strings.Repeat(padStr, leftPadding) + s + strings.Repeat(padStr, rightPadding)
}

// 字符串掩码处理
func maskString(s string, visibleLen int) string {
	if len(s) <= visibleLen*2 {
		return s
	}
	return s[:visibleLen] + "****" + s[len(s)-visibleLen:]
}
