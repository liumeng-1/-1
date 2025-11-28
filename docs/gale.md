# ⚡ Gale 网关框架文档

> Gale 是一个基于 gnet 的高性能游戏网关框架，专为大规模并发连接场景设计。

---

## 📋 目录

- [概述](#概述)
- [性能指标](#性能指标)
- [核心组件](#核心组件)
- [快速开始](#快速开始)
- [配置说明](#配置说明)
- [协议设计](#协议设计)
- [路由系统](#路由系统)
- [中间件](#中间件)
- [性能优化](#性能优化)
- [最佳实践](#最佳实践)

---

## 概述

Gale 是专为游戏服务器设计的高性能 TCP 网关框架，核心特性：

- **🚀 极致性能**：254 万+ 消息/秒吞吐量
- **🔒 安全传输**：GZIP 压缩 + AES-256 加密
- **🛡️ DDoS 防护**：令牌桶限流 + IP 黑名单
- **📊 可观测性**：Prometheus 指标 + 结构化日志
- **🔧 易于扩展**：中间件 + 拦截器 + 钩子函数

---

## 性能指标

### 测试环境

- **CPU**: Intel Core i7-14700KF (28 核)
- **OS**: Windows 11
- **Go**: 1.23
- **测试模式**: 启用压缩 + 启用加密

### 测试结果

| 指标 | 数值 | 说明 |
|------|------|------|
| **消息吞吐量** | 2,547,796 msg/s | 28 核并发 |
| **单操作延迟** | 1.313 μs | 编解码完整周期 |
| **压缩率** | 6.47% | 1KB → 58B |
| **平均编码时间** | 5.967 μs | GZIP + AES |
| **平均解码时间** | 4.561 μs | AES + GZIP |
| **GC 暂停时间** | 310 μs/次 | 平均值 |

### Benchmark 基准测试

```
BenchmarkCodec_1024BytesWithCompressAndEncrypt-28    2847595    1313 ns/op
```

---

## 核心组件

### 系统架构

```
┌─────────────────────────────────────────────────────────────────┐
│                         GaleEngine                               │
├─────────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐  │
│  │  gnet.Engine │  │  ConnManager │  │      MsgHandler         │  │
│  │  网络引擎    │  │  连接管理器   │  │  消息处理器             │  │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘  │
│                                                                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐  │
│  │    Codec    │  │   Metrics   │  │      Middleware          │  │
│  │  编解码器    │  │  指标收集    │  │  Auth / DDoS / Monitor  │  │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘  │
│                                                                  │
│  ┌─────────────┐  ┌─────────────┐                               │
│  │  Heartbeat  │  │  WorkerPool │                               │
│  │  心跳检测    │  │  工作协程池  │                               │
│  └─────────────┘  └─────────────┘                               │
└─────────────────────────────────────────────────────────────────┘
```

### GaleEngine 核心结构

```go
type GaleEngine struct {
    gnet.BuiltinEventEngine                          // 继承 gnet 事件引擎
    eng        gnet.Engine                           // gnet 引擎实例
    connMgr    *hashmap.Map[uint64, Connection]      // 无锁连接管理器
    cID        uint64                                // 连接 ID 生成器
    
    // 核心组件
    config     *conf.Config                          // 配置
    codec      codec.Codec                           // 编解码器
    msgHandler MsgHandler                            // 消息处理器
    metrics    metrics.Metrics                       // 指标收集器
    
    // 中间件
    auth       auth.Authenticator                    // 认证处理器
    ddos       ddos.DDoSProtector                    // DDoS 防护
    
    // 工作协程池
    workerPool *goroutine.Pool                       // gnet 协程池
    
    // 心跳检测
    hc         HeartbeatChecker                      // 心跳检测器
    
    // 钩子函数
    onConnOpen  func(conn Connection)                // 连接建立钩子
    onConnClose func(conn Connection)                // 连接关闭钩子
}
```

---

## 快速开始

### 1. 创建引擎

```go
package main

import (
    "gale/engine"
    "gale/log"
)

func main() {
    // 创建引擎（自动加载 configs/gale.yaml）
    galeEngine, err := engine.NewGaleEngine()
    if err != nil {
        panic(err)
    }
    
    // 注册路由
    galeEngine.AddRouterSlices(1001, handleLogin)
    galeEngine.AddRouterSlices(1002, handleMove)
    
    // 启动引擎
    if err := galeEngine.Start(); err != nil {
        log.Fatalf("启动失败: %v", err)
    }
}

func handleLogin(req engine.Request) {
    log.Infof("收到登录请求: %s", string(req.GetData()))
    // 业务处理...
    req.GetConnection().SendMsg(...)
}
```

### 2. 使用中间件

```go
// 全局中间件
galeEngine.Use(logMiddleware, authMiddleware)

// 路由分组 + 中间件
group := galeEngine.Group(1000, 2000, validateMiddleware)
group.AddRouterSlices(1001, handleLogin)
group.AddRouterSlices(1002, handleMove)
```

### 3. 连接钩子

```go
// 连接建立时
galeEngine.SetOnConnOpen(func(conn engine.Connection) {
    log.Infof("新连接: %s", conn.RemoteAddr())
})

// 连接关闭时
galeEngine.SetOnConnClose(func(conn engine.Connection) {
    playerID, ok := conn.GetPlayerID()
    if ok {
        // 处理玩家离线逻辑
        playerService.Logout(playerID)
    }
})
```

### 4. 心跳检测

```go
// 启动心跳检测（15秒间隔）
galeEngine.StartHeartBeatWithOption(15*time.Second, &engine.HeartBeatOption{
    HeartBeatFunc:  sendHeartbeat,       // 发送心跳的函数
    RouterSlices:   []engine.RouterHandler{handleHeartbeat},
    HeartBeatMsgID: 1,                   // 心跳消息 ID
})

func sendHeartbeat(conn engine.Connection) error {
    msg := &pb.HeartBeatBoth{Timestamp: time.Now().Unix()}
    return conn.SendProtoMsg(1, msg)
}
```

---

## 配置说明

### 完整配置示例 (`configs/gale.yaml`)

```yaml
# 服务器配置
server:
  name: "gale-gateway"
  host: "0.0.0.0"
  port: 8888
  
  # 性能优化
  multicore: true                    # 启用多核
  lock_os_thread: true               # 锁定 OS 线程
  reuse_port: true                   # 端口重用
  reuse_addr: true                   # 地址重用
  tcp_keep_alive: true               # TCP 保活
  tcp_no_delay: true                 # 禁用 Nagle
  edge_triggered_io: true            # 边缘触发模式
  
  # 负载均衡
  load_balancing: "least_connections" # round_robin | least_connections
  event_loops: 2                      # 事件循环数（乘以 CPU 核心数）
  
  # 缓冲区配置
  socket_recv_size: 16384            # Socket 接收缓冲区
  socket_send_size: 16384            # Socket 发送缓冲区
  read_buffer: 8388608               # 读缓冲区 (8MB)
  write_buffer: 8388608              # 写缓冲区 (8MB)
  
  # 路由模式
  router_slices_mode: true           # 使用 RouterSlices 模式
  ticker: true                       # 启用定时器

# 协议配置
protocol:
  enable_compression: true           # 启用 GZIP 压缩
  enable_encryption: true            # 启用 AES 加密
  max_message_size: 8388608          # 最大消息大小 (8MB)
  compression_threshold: 1024        # 压缩阈值 (超过才压缩)
  aes_key: "1234567890123456"        # AES 密钥 (16/24/32 字节)
  aes_iv: "1234567890123456"         # AES IV (16 字节)

# 认证配置
auth:
  enabled: true
  auth_timeout: 5s                   # 认证超时时间
  app_secrets:
    game_client: "your_secret_key"

# IP 控制 / DDoS 防护
ip_control:
  enabled: true
  rate_limit: 30.0                   # 每秒请求数限制
  burst: 500                         # 突发请求数
  block_time: 1h                     # 封禁时间

# 日志配置
log:
  level: "info"                      # debug | info | warn | error
  format: "console"                  # console | json
  output: "stdout"                   # stdout | 文件路径
  max_size: 500                      # 单文件最大 MB
  max_backups: 30                    # 保留文件数
  max_age: 90                        # 保留天数
  compress: true                     # 压缩旧日志

# 监控配置
metrics:
  enabled: true
  prometheus:
    port: 9091
    path: "/metrics"
    collect_interval: "15s"
```

---

## 协议设计

### 消息格式

```
+----------------+----------------+----------------+------------------+
|  Length(4B)    |   MsgID(4B)    |   Flags(2B)    |   Payload(NB)    |
+----------------+----------------+----------------+------------------+
    uint32           uint32           uint16            []byte
```

### 标志位定义

| Bit | 值 | 说明 |
|-----|-----|------|
| 0 | 0x0001 | 压缩标志 (GZIP) |
| 1 | 0x0002 | 加密标志 (AES-256-CBC) |
| 2-15 | - | 保留位 |

### 编解码流程

```
编码流程：
原始数据 → [压缩?] → GZIP → [加密?] → AES-256 → 添加头部 → 发送

解码流程：
接收数据 → 解析头部 → [解密?] → AES-256 → [解压?] → GZIP → 原始数据
```

### 编解码器接口

```go
type Codec interface {
    // 编码消息
    Encode(msg Message) ([]byte, error)
    
    // 解码消息
    Decode(data []byte) (Message, error)
    
    // 创建新消息
    NewMessage(msgID uint32, data []byte) (Message, error)
    
    // 获取头部大小
    GetHeaderSize() int
}
```

---

## 路由系统

### 基本路由

```go
// 注册单个路由处理器
engine.AddRouterSlices(msgID, handler)

// 链式处理器（按顺序执行）
engine.AddRouterSlices(msgID, 
    validateRequest,
    processRequest,
    sendResponse,
)
```

### 路由分组

```go
// 创建分组（消息 ID 范围 1000-2000）
playerGroup := engine.Group(1000, 2000, authMiddleware)
playerGroup.AddRouterSlices(1001, handleMove)
playerGroup.AddRouterSlices(1002, handleAttack)

// 另一个分组
socialGroup := engine.Group(3000, 4000, authMiddleware, rateLimit)
socialGroup.AddRouterSlices(3001, handleChat)
socialGroup.AddRouterSlices(3002, handleFriend)
```

### 中间件

```go
// 全局中间件
engine.Use(loggingMiddleware, recoveryMiddleware)

// 中间件示例
func loggingMiddleware(req engine.Request) {
    start := time.Now()
    log.Infof("请求开始: MsgID=%d", req.GetMsgID())
    
    // 继续执行后续处理器
    // ...
    
    log.Infof("请求结束: 耗时=%v", time.Since(start))
}
```

### 拦截器

```go
// 设置头拦截器（最先执行）
engine.SetHeadInterceptor(headInterceptor)

// 添加拦截器（在路由处理后执行）
engine.AddInterceptor(tailInterceptor)

type Interceptor interface {
    Intercept(req Request) error
}
```

---

## 中间件

### 认证中间件 (auth)

```go
// 认证包格式
+----------------+----------------+----------------+----------------+----------------+
|  Version(2B)   | Timestamp(8B)  | AppIDLen(1B)   |    AppID(NB)   |  Signature(NB) |
+----------------+----------------+----------------+----------------+----------------+

// 认证流程
1. 客户端连接后发送认证包
2. 服务端验证版本号
3. 验证时间戳（防重放）
4. 验证 AppID
5. 验证签名
6. 返回认证结果
```

### DDoS 防护 (ddos)

```go
// 配置
ip_control:
  enabled: true
  rate_limit: 30.0      # 每秒请求数
  burst: 500            # 突发容量
  block_time: 1h        # 封禁时长
  whitelist:            # 白名单
    - "127.0.0.1"
  blacklist:            # 黑名单
    - "10.0.0.1"

// 使用令牌桶算法
// 超过限制自动封禁 IP
```

### 监控中间件 (monitor)

```go
// 自动收集指标
- gateway_connections_total      // 连接总数
- gateway_messages_total         // 消息总数
- gateway_message_duration       // 消息处理耗时
- gateway_errors_total           // 错误总数
- gateway_bytes_received         // 接收字节数
- gateway_bytes_sent             // 发送字节数
```

---

## 性能优化

### 1. 网络层优化

```yaml
server:
  multicore: true              # 多核并行处理
  lock_os_thread: true         # 减少上下文切换
  reuse_port: true             # SO_REUSEPORT
  tcp_no_delay: true           # 禁用 Nagle 算法
  edge_triggered_io: true      # 边缘触发模式
```

### 2. 内存优化

- **对象池复用**：消息对象、缓冲区池化
- **零拷贝设计**：减少数据复制
- **无锁数据结构**：连接管理使用无锁 HashMap

```go
// 消息对象池
var messagePool = sync.Pool{
    New: func() interface{} {
        return &BinaryMessage{}
    },
}

// 获取消息
msg := messagePool.Get().(*BinaryMessage)
defer messagePool.Put(msg)
```

### 3. 并发优化

```go
// 使用工作协程池控制并发
workerPool := goroutine.Default()
workerPool.Submit(func() {
    // 业务处理
})
```

### 4. 压缩阈值

```yaml
protocol:
  compression_threshold: 1024  # 只压缩大于 1KB 的消息
```

---

## 最佳实践

### 1. 消息处理

```go
// ✅ 推荐：使用 Protobuf
func handleRequest(req engine.Request) {
    var request pb.MoveRequest
    if err := proto.Unmarshal(req.GetData(), &request); err != nil {
        log.Errorf("解析失败: %v", err)
        return
    }
    
    // 处理业务逻辑
    response := &pb.MoveResponse{X: request.X, Y: request.Y}
    req.GetConnection().SendProtoMsg(msgID, response)
}

// ❌ 避免：在处理函数中阻塞
func handleRequest(req engine.Request) {
    time.Sleep(time.Second)  // 不要这样做！
}
```

### 2. 错误处理

```go
// 使用 defer recover 防止 panic
func safeHandler(req engine.Request) {
    defer func() {
        if r := recover(); r != nil {
            log.Errorf("处理异常: %v", r)
        }
    }()
    
    // 业务逻辑
}
```

### 3. 连接管理

```go
// 设置连接关闭回调，确保资源清理
engine.SetOnConnClose(func(conn engine.Connection) {
    // 1. 获取玩家 ID
    playerID, ok := conn.GetPlayerID()
    if !ok {
        return
    }
    
    // 2. 保存玩家数据
    playerService.SavePlayer(playerID)
    
    // 3. 通知其他玩家
    worldService.NotifyPlayerOffline(playerID)
    
    // 4. 清理缓存
    cache.Delete(playerID)
})
```

### 4. 监控告警

```yaml
# Prometheus 告警规则示例
groups:
  - name: gale
    rules:
      - alert: HighConnectionCount
        expr: gateway_connections_total > 10000
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "连接数过高"
          
      - alert: HighErrorRate
        expr: rate(gateway_errors_total[5m]) > 100
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: "错误率过高"
```

---

## API 参考

### GaleEngine 方法

| 方法 | 说明 |
|------|------|
| `NewGaleEngine(opts ...Option)` | 创建引擎实例 |
| `Start()` | 启动引擎 |
| `Stop(ctx)` | 停止引擎 |
| `AddRouterSlices(msgID, handlers...)` | 注册路由 |
| `Group(start, end, handlers...)` | 创建路由分组 |
| `Use(handlers...)` | 注册全局中间件 |
| `SetOnConnOpen(fn)` | 设置连接建立钩子 |
| `SetOnConnClose(fn)` | 设置连接关闭钩子 |
| `StartHeartBeat(interval)` | 启动心跳检测 |

### Connection 方法

| 方法 | 说明 |
|------|------|
| `GetConnID()` | 获取连接 ID |
| `RemoteAddr()` | 获取远程地址 |
| `SendMsg(msg)` | 发送消息 |
| `SendProtoMsg(msgID, proto)` | 发送 Protobuf 消息 |
| `GetPlayerID()` | 获取玩家 ID |
| `SetPlayerID(id)` | 设置玩家 ID |
| `IsAuthenticated()` | 是否已认证 |
| `Close()` | 关闭连接 |

### Request 方法

| 方法 | 说明 |
|------|------|
| `GetConnection()` | 获取连接对象 |
| `GetMsgID()` | 获取消息 ID |
| `GetData()` | 获取消息数据 |
| `GetMessage()` | 获取完整消息 |

---

<p align="center">
  <sub>Gale - High Performance Game Gateway Framework</sub>
</p>

