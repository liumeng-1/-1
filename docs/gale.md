# Gateway 网关服务文档

## 1. 概述

Gateway是一个高性能的游戏网关服务,基于gnet实现,提供了以下核心功能:

- 高性能TCP连接管理
- 自定义协议编解码
- 消息路由分发
- gRPC服务代理
- 认证和DDoS防护
- 指标监控
- 健康检查

## 2. 系统架构

### 2.1 核心组件

```go
type Engine struct {
    gnet.BuiltinEventEngine // 继承内置引擎实现
    connMgr *hashmap.Map[uint64, gnet.Conn] // 连接管理器
    cID     uint64                          // 连接ID生成器
    
    // 核心组件
    config  *config.Config  // 配置
    codec   codec.GameCodec // 编解码器
    router  *router.Router  // 路由
    metrics metrics.Metrics // 指标收集器
    rpcMgr  *client.Manager // RPC客户端管理器
    
    // 健康检查
    healthCheckers map[string]*health.Checker // 服务健康检查器
    
    // 中间件
    auth auth.Authenticator  // 认证接口
    ddos ddos.DDoSProtector // DDoS防护接口
}
```

### 2.2 启动流程

1. 加载配置文件
2. 初始化核心组件
3. 启动健康检查
4. 启动指标收集
5. 启动网络监听

## 3. 协议设计

### 3.1 消息格式

```
+----------------+----------------+----------------+----------------+
|  Length(4B)    |   MsgID(4B)   |   Flags(2B)   |    Payload    |
+----------------+----------------+----------------+----------------+
```

- Length: 消息体长度(不包含头部)
- MsgID: 消息ID
- Flags: 标志位(压缩、加密等)
- Payload: 消息内容

### 3.2 编解码流程

1. 编码:
   - 写入消息头(预留空间)
   - 处理消息体(压缩、加密)
   - 更新消息头

2. 解码:
   - 检查头部数据
   - 读取完整消息
   - 解密、解压
   - 返回消息对象

## 4. 认证系统

### 4.1 认证包格式

```
+----------------+----------------+----------------+----------------+----------------+
|  Version(2B)   | Timestamp(8B) | AppIDLen(1B)  |    AppID      |   Signature   |
+----------------+----------------+----------------+----------------+----------------+
```

### 4.2 认证流程

1. 客户端发送认证包
2. 服务端验证:
   - 检查版本号
   - 验证时间戳
   - 验证AppID
   - 验证签名
3. 返回认证结果

## 5. RPC代理

### 5.1 客户端管理

- 支持多服务注册
- 自动重连机制
- 健康检查
- 连接池管理

### 5.2 消息转发

1. 解析消息ID
2. 查找目标服务
3. 转发请求
4. 等待响应
5. 返回结果

## 6. 性能优化

### 6.1 网络优化

```yaml
server:
  multicore: true        # 启用多核
  lock_os_thread: true   # 线程锁定
  reuse_port: true       # 端口重用
  tcp_nodelay: true      # 禁用Nagle
  tcp_keepalive: true    # TCP保活
  edge_triggered_io: true # 边缘触发
```

### 6.2 内存优化

- 对象池复用
- 零拷贝设计
- 内存预分配
- GC优化

### 6.3 并发优化

- 无锁数据结构
- 协程池控制
- 批量处理
- 延迟写入

## 7. 监控指标

### 7.1 基础指标

- 连接数
- 消息处理量
- 响应时间
- 错误率

### 7.2 系统指标

- CPU使用率
- 内存使用
- GC状态
- 协程数量

### 7.3 业务指标

- 认证成功率
- 消息转发成功率
- RPC调用成功率
- 服务健康状态

## 8. 配置说明

### 8.1 服务器配置

```yaml
server:
  host: "0.0.0.0"
  port: 8888
  multicore: true
  load_balancing: "least_connections"
```

### 8.2 协议配置

```yaml
protocol:
  enable_compression: true
  enable_encryption: true
  max_message_size: 8388608
  compression_threshold: 1024
```

### 8.3 认证配置

```yaml
auth:
  enabled: true
  auth_timeout: 5s
  app_secrets:
    test_app: "test_secret"
```

### 8.4 DDoS防护

```yaml
ip_control:
  enabled: true
  rate_limit: 30.0
  burst: 500
  block_time: 1h
```

## 9. 部署说明

### 9.1 环境要求

- Go 1.23+
- Linux/MacOS/Windows
- 8GB+ RAM
- 4+ CPU核心

### 9.2 Docker部署

```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /build
COPY . .
RUN go build -o gateway-service ./cmd/main.go

FROM alpine:latest
COPY --from=builder /build/gateway-service .
EXPOSE 8888
CMD ["./gateway-service"]
```

### 9.3 监控集成

- Prometheus指标收集
- Grafana仪表盘
- 告警配置
- 日志聚合

## 10. 最佳实践

### 10.1 配置优化

1. 根据机器配置调整参数:
   - worker数量
   - 缓冲区大小
   - 超时时间
   - 限流阈值

2. 开启必要的优化选项:
   - 多核支持
   - 边缘触发
   - 端口重用
   - TCP优化

### 10.2 监控告警

1. 设置合理的告警阈值:
   - 连接数告警
   - 错误率告警
   - 延迟告警
   - 资源使用告警

2. 建立完整的监控体系:
   - 实时监控
   - 历史趋势
   - 告警通知
   - 问题定位

### 10.3 安全防护

1. 加强认证安全:
   - 定期轮换密钥
   - 限制认证次数
   - 防重放攻击
   - 日志审计

2. DDoS防护:
   - 合理的限流配置
   - IP黑白名单
   - 自动封禁
   - 攻击检测

## 11. 常见问题

### 11.1 性能问题

1. 连接数过高:
   - 检查客户端连接释放
   - 调整系统限制
   - 使用连接池
   - 增加负载均衡

2. 内存泄漏:
   - 检查对象池使用
   - 监控GC状态
   - 分析内存占用
   - 及时释放资源

### 11.2 稳定性问题

1. 服务崩溃:
   - 完善错误处理
   - 添加panic恢复
   - 资源限制保护
   - 监控告警

2. 连接断开:
   - TCP保活检测
   - 自动重连机制
   - 会话保持
   - 错误重试

## 12. 开发指南

### 12.1 新增服务

1. 配置文件添加服务定义:
```yaml
services:
  - name: "NewService"
    msg_range: [6000-7000]
    rpc:
      target: "localhost:18002"
      mode: "stream"
```

2. 实现消息处理器:
```go
func (h *Handler) HandleMessage(ctx context.Context, msg *codec.Message) error {
    // 处理消息
    return nil
}
```

### 12.2 自定义编解码

1. 实现GameCodec接口:
```go
type GameCodec interface {
    Encode(msg *Message) ([]byte, error)
    Decode(gnet.Conn) (*Message, error)
    PutMessage(msg *Message)
}
```

2. 注册到引擎:
```go
engine.WithCodec(myCodec)
```

### 12.3 添加中间件

1. 实现中间件接口:
```go
type Middleware interface {
    Process(conn gnet.Conn, msg *codec.Message) error
}
```

2. 注册到路由:
```go
router.Use(myMiddleware)
```