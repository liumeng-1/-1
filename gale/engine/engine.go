package engine

import (
	"gale/codec"
	"gale/codec/binary"
	"gale/conf"
	"gale/log"
	"gale/middleware/auth"
	"gale/middleware/ddos"

	"context"
	"fmt"
	"gale/middleware/monitor/metrics"
	"gale/utils/hashmap"
	"io"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/panjf2000/gnet/pkg/pool/goroutine"
	"github.com/panjf2000/gnet/v2"
	"github.com/panjf2000/gnet/v2/pkg/logging"
	"go.uber.org/zap/zapcore"
)

// GatewayEngine 网关引擎
type GaleEngine struct {
	gnet.BuiltinEventEngine // 继承内置引擎实现
	eng                     gnet.Engine
	// connection id
	connMgr *hashmap.Map[uint64, Connection] // 连接管理器
	cID     uint64
	// 核心组件
	config *conf.Config // 配置
	codec  codec.Codec  // 编解码器

	msgHandler MsgHandler      //消息处理
	metrics    metrics.Metrics // 指标收集器

	//中间件
	auth auth.Authenticator // 认证接口
	ddos ddos.DDoSProtector // DDoS防护接口

	// 工作协程池
	workerPool *goroutine.Pool // 工作协程池
	// Heartbeat checker
	// (心跳检测器)
	hc HeartbeatChecker
	// 连接钩子函数
	onConnOpen  func(conn Connection) // 连接建立时的钩子函数
	onConnClose func(conn Connection) // 连接关闭时的钩子函数

}

// NewGatewayEngine 创建网关引擎
func NewGaleEngine(opts ...Option) (*GaleEngine, error) {

	// 1. 加载默认配置
	configPath := "configs/gale.yaml"
	cfg := new(conf.Config)
	if err := conf.LoadAndWatch(configPath, cfg); err != nil {
		return nil, fmt.Errorf("加载配置失败: %v", err)
	}
	//2.验证配置
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("配置验证失败: %v", err)
	}

	// 4. 创建引擎实例
	e := &GaleEngine{
		config:     cfg,
		connMgr:    hashmap.New[uint64, Connection](),
		workerPool: goroutine.Default(), // 使用默认的工作协程池

	}

	// 5. 应用自定义选项
	for _, opt := range opts {
		opt(e)
	}
	e.msgHandler = NewMsgHandler(e.workerPool, e.config)
	// 3. 初始化日志
	if err := log.Init(&log.Config{
		Level:      e.config.Log.Level,
		Format:     e.config.Log.Format,
		Output:     e.config.Log.Output,
		MaxSize:    e.config.Log.MaxSize,
		MaxAge:     e.config.Log.MaxAge,
		MaxBackups: e.config.Log.MaxBackups,
		Compress:   e.config.Log.Compress,
	}); err != nil {
		log.Errorf("初始化日志失败: %v", err)
	}
	e.config.Show(e.config.Server.Name)

	return e, nil
}

// Start 启动引擎
func (e *GaleEngine) Start() error {
	addr := fmt.Sprintf("tcp://%s:%d", e.config.Server.Host, e.config.Server.Port)

	// 设置负载均衡策略
	var lb gnet.LoadBalancing = gnet.LeastConnections
	if e.config.Server.LoadBalancing == "round_robin" {
		lb = gnet.RoundRobin
	}

	// 设置TCP NoDelay选项
	tcpNoDelay := gnet.TCPNoDelay
	if !e.config.Server.TCPNoDelay {
		tcpNoDelay = gnet.TCPDelay
	}

	err := gnet.Run(e, addr,
		// 多核心支持
		gnet.WithMulticore(e.config.Server.Multicore),
		gnet.WithLockOSThread(e.config.Server.LockOSThread),

		// 网络优化
		gnet.WithReusePort(e.config.Server.ReusePort),
		gnet.WithReuseAddr(e.config.Server.ReuseAddr),

		// TCP配置
		gnet.WithTCPKeepAlive(e.config.Server.KeepAlivePeriod),
		gnet.WithTCPNoDelay(tcpNoDelay),

		// 负载均衡
		gnet.WithLoadBalancing(lb),

		// 边缘触发模式
		gnet.WithEdgeTriggeredIO(e.config.Server.EdgeTriggeredIO),

		// 日志配置
		gnet.WithLogger(logging.Logger(log.GetLogger())),

		// 多播接口配置
		gnet.WithMulticastInterfaceIndex(e.config.Server.MulticastInterfaceIndex),

		// 绑定设备配置
		gnet.WithBindToDevice(e.config.Server.BindDevice),

		// 添加 ticker 配置，启用 OnTick
		gnet.WithTicker(e.config.Server.Ticker),

		// 网络参数配置(从配置文件读取)
		gnet.WithNumEventLoop(e.config.Server.EventLoops*runtime.NumCPU()),
		gnet.WithSocketRecvBuffer(e.config.Server.SocketRecvSize),
		gnet.WithSocketSendBuffer(e.config.Server.SocketSendSize),
		gnet.WithReadBufferCap(e.config.Server.ReadBuffer),
		gnet.WithWriteBufferCap(e.config.Server.WriteBuffer),
	)
	if err != nil {
		return fmt.Errorf("启动网络服务失败: %w", err)
	}

	return nil
}

// initComponents 初始化组件
func (e *GaleEngine) initComponents() error {

	// 2. 初始化核心组件(如果未设置则使用默认值)
	var err error

	// 编解码器
	if e.codec == nil {
		if e.codec, err = binary.New(
			e.config.Protocol.EnableCompression,
			e.config.Protocol.EnableEncryption,
			e.config.Protocol.MaxMessageSize,
			e.config.Protocol.CompressionThreshold,
			[]byte(e.config.Protocol.AesKey),
			[]byte(e.config.Protocol.AesIv),
		); err != nil {
			return fmt.Errorf("初始化编解码器失败: %w", err)
		}
	}

	// 指标收集器
	if e.metrics == nil {
		if e.metrics, err = metrics.NewMetrics(&e.config.Metrics); err != nil {
			return fmt.Errorf("初始化指标收集器失败: %w", err)
		}
		// 设置日志 Hook
		log.RegisterHook(func(entry zapcore.Entry) error {
			switch entry.Level {
			case zapcore.ErrorLevel:
				e.metrics.RecordError(
					fmt.Sprintf("%s:%d", entry.Caller.File, entry.Caller.Line),
					entry.Message,
					"error",
				)
			case zapcore.WarnLevel:
				e.metrics.RecordError(
					fmt.Sprintf("%s:%d", entry.Caller.File, entry.Caller.Line),
					entry.Message,
					"warning",
				)
			}
			return nil
		})
	}

	// 3. 初始化中间件组件(按配置决定是否启用)
	// 认证处理器
	if e.auth == nil && e.config.Auth.Enabled {
		e.auth = auth.NewHandler(&e.config.Auth)
	}

	// DDoS防护
	if e.ddos == nil && e.config.IPControl.Enabled {
		e.ddos = ddos.NewProtector(&e.config.IPControl)
	}

	return nil
}

// OnBoot 引擎启动回调
func (e *GaleEngine) OnBoot(eng gnet.Engine) (action gnet.Action) {
	e.eng = eng
	// 初始化组件
	if err := e.initComponents(); err != nil {
		log.Errorf("初始化组件失败: %v", err)
	}
	log.Info("网关引擎启动完成")
	return gnet.None
}

// Stop 停止引擎
func (e *GaleEngine) Stop(ctx context.Context) {
	// 2. 停止接收新请求
	log.Info("停止接收新请求...")
	if err := e.eng.Stop(ctx); err != nil {
		log.Errorf("停止引擎失败: %v", err)
	}

}

// OnShutdown 引擎关闭回调
func (e *GaleEngine) OnShutdown(eng gnet.Engine) {

	// 4. 清理所有连接
	e.connMgr.Range(func(connID uint64, conn Connection) bool {
		conn.Close()
		return true
	})

	// 5. 关闭指标收集
	if e.metrics != nil {
		if err := e.metrics.Close(); err != nil {
			log.Errorf("关闭指标收集器失败: %v", err)
		}
	}

	// 6. 释放工作协程池
	if e.workerPool != nil {
		e.workerPool.Release()
	}
	// 5. 最后记录关闭信息并同步日志

	// 忽略同步错误，因为在 Windows 上这是预期的
	_ = log.Sync()

}

// NextID 生成下一个连接ID
func (e *GaleEngine) nextID() uint64 {
	return atomic.AddUint64(&e.cID, 1)
}

// OnOpen 新连接回调
func (e *GaleEngine) OnOpen(c gnet.Conn) (out []byte, action gnet.Action) {
	addr := c.RemoteAddr().String()

	// DDoS检查
	if e.config.IPControl.Enabled && !e.ddos.Allow(addr) {
		log.Warnf("IP限流,拒绝连接 - 地址: %s", addr)
		return nil, gnet.Close
	}
	newCid := e.nextID()
	conn := NewConnection(newCid, c, e.codec)
	c.SetContext(conn)
	// 添加到连接管理器
	e.connMgr.Set(newCid, conn)

	log.Infof("新连接建立 - 地址: %s", addr)
	e.metrics.RecordConnectionRate("in")
	e.metrics.RecordConnections(e.connMgr.Len())
	if e.hc != nil {
		// Clone a heart-beat checker from the server side
		heartBeatChecker := e.hc.Clone()

		// Bind current connection
		heartBeatChecker.BindConn(conn)
		heartBeatChecker.Start()
	}
	// 调用连接建立钩子函数
	if e.onConnOpen != nil {
		e.onConnOpen(conn)
	}
	return
}

// OnTick 定时执行的任务
func (e *GaleEngine) OnTick() (delay time.Duration, action gnet.Action) {
	now := time.Now()

	// 连接超时检查（每 AuthTimeout 秒）
	if e.config.Auth.Enabled && now.Unix()%int64(e.config.Auth.AuthTimeout.Seconds()) == 0 {
		// 使用 workerPool,因为:
		// 1. 可能有大量连接需要遍历
		// 2. 是周期性任务
		// 3. 需要控制资源使用
		_ = e.workerPool.Submit(func() {
			e.connMgr.Range(func(connID uint64, conn Connection) bool {
				if !conn.IsAuthenticated() {
					log.Warnf("认证超时 - 连接ID: %d, 地址: %s", connID, conn.RemoteAddr())
					conn.Close()
				}
				return true
			})
		})
	}
	return 1 * time.Second, gnet.None
}

// OnTraffic 收到数据回调
func (e *GaleEngine) OnTraffic(c gnet.Conn) (action gnet.Action) {
	// 获取连接信息
	data, err := c.Peek(-1)
	if err != nil {
		return gnet.Close
	}
	ctx := c.Context()
	if ctx == nil {
		return gnet.Close
	}

	connInfo := ctx.(Connection)
	connInfo.UpdateActivity()
	// 认证检查
	if e.config.Auth.Enabled && !connInfo.IsAuthenticated() {
		if err := e.auth.Validate(data); err != nil {
			return gnet.Close
		}

		connInfo.SetAuthenticated()
	}

	// 处理所有完整的消息
	for len(data) >= e.codec.GetHeaderSize() {
		start := time.Now()
		// 解析协议头 内部已经拷贝
		msg, err := e.codec.Decode(data)
		if err != nil {
			if err == io.ErrShortBuffer {
				break
			} else if err == binary.ErrMessageTooLarge {
				_, _ = c.Discard(len(data))
				return gnet.None
			}
			// 解包失败时,丢弃当前包头长度的数据,继续处理
			_, _ = c.Discard(e.codec.GetHeaderSize())
			data = data[e.codec.GetHeaderSize():]
			log.Errorf("解包失败: %v - 地址: %s", err, c.RemoteAddr().String())
			continue
		}

		e.metrics.RecordStageLatency("decode", time.Since(start))

		req := GetRequest(connInfo, msg)
		log.Debugf("收到消息==>id=%v", msg.GetMsgID())
		e.msgHandler.Execute(req)

		// 移动读取指针,需要加上消息头的长度
		totalLen := msg.GetOriginalPackLen() + e.codec.GetHeaderSize()
		data = data[totalLen:]
		_, _ = c.Discard(totalLen)

		e.metrics.RecordStageLatency("total", time.Since(start))
		e.metrics.RecordMessage(msg.GetMsgID(), "in", msg.GetOriginalPackLen())
	}
	return gnet.None
}

func (e *GaleEngine) OnClose(c gnet.Conn, err error) (action gnet.Action) {
	// 添加非空检查
	if c.Context() == nil {
		return
	}
	conn := c.Context().(Connection)
	connID := conn.GetConnID()

	// 调用连接关闭钩子函数
	if e.onConnClose != nil {
		e.onConnClose(conn)
	}

	// 清理连接
	e.connMgr.Del(connID)
	e.metrics.RecordConnections(e.connMgr.Len())
	e.metrics.RecordConnectionRate("out")
	log.Infof("连接关闭 - 地址: %s 总人数: %d", conn.RemoteAddr(), e.connMgr.Len())

	return
}

// AddRouter 添加路由
func (e *GaleEngine) AddRouter(msgID uint32, router Router) {
	e.msgHandler.AddRouter(msgID, router)
}

// AddRouterSlices 添加路由切片
func (e *GaleEngine) AddRouterSlices(msgID uint32, handler ...RouterHandler) RouterSlices {
	return e.msgHandler.AddRouterSlices(msgID, handler...)
}

// Group 路由分组
func (e *GaleEngine) Group(start, end uint32, Handlers ...RouterHandler) GroupRouterSlices {
	return e.msgHandler.Group(start, end, Handlers...)
}

// Use 使用中间件
func (e *GaleEngine) Use(Handlers ...RouterHandler) {
	e.msgHandler.Use(Handlers...)
}

// AddInterceptor 添加拦截器
func (e *GaleEngine) AddInterceptor(interceptor Interceptor) {
	e.msgHandler.AddInterceptor(interceptor)
}

// SetHeadInterceptor 设置头拦截器
func (e *GaleEngine) SetHeadInterceptor(interceptor Interceptor) {
	e.msgHandler.SetHeadInterceptor(interceptor)
}

// 启动心跳检测
// (option 心跳检测的配置)
func (e *GaleEngine) StartHeartBeatWithOption(interval time.Duration, option *HeartBeatOption) {
	checker := NewHeartbeatChecker(interval)

	// Configure the heartbeat checker with the provided options
	if option != nil {
		checker.SetHeartbeatMsgFunc(option.MakeMsg)
		checker.SetOnRemoteNotAlive(option.OnRemoteNotAlive)
		checker.SetHeartbeatFunc(option.HeartBeatFunc)
		//检测当前路由模式
		if e.config.Server.RouterSlicesMode {
			checker.BindRouterSlices(option.HeartBeatMsgID, option.RouterSlices...)
		} else {
			checker.BindRouter(option.HeartBeatMsgID, option.Router)
		}
	}

	// Add the heartbeat checker's router to the server's router (添加心跳检测的路由)
	//检测当前路由模式
	if e.config.Server.RouterSlicesMode {
		e.AddRouterSlices(checker.MsgID(), checker.RouterSlices()...)
	} else {
		e.AddRouter(checker.MsgID(), checker.Router())
	}

	// Bind the server with the heartbeat checker (server绑定心跳检测器)
	e.hc = checker
}
func (e *GaleEngine) GetHeartBeat() HeartbeatChecker {
	return e.hc
}

// (启动心跳检测
// interval 每次发送心跳的时间间隔)
func (e *GaleEngine) StartHeartBeat(interval time.Duration) {
	checker := NewHeartbeatChecker(interval)

	// Add the heartbeat check router. (添加心跳检测的路由)
	//检测当前路由模式
	if e.config.Server.RouterSlicesMode {
		e.AddRouterSlices(checker.MsgID(), checker.RouterSlices()...)
	} else {
		e.AddRouter(checker.MsgID(), checker.Router())
	}

	// Bind the heartbeat checker to the server. (server绑定心跳检测器)
	e.hc = checker
}

func (e *GaleEngine) SetOnConnClose(onConnClose func(conn Connection)) {
	e.onConnClose = onConnClose
}
