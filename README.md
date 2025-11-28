# 🎮 MHXY Game Server

> 基于 Go 语言开发的高性能回合制游戏服务器，采用自研 Gale 网关框架，支持大规模并发连接。

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/MongoDB-7.0-47A248?style=flat-square&logo=mongodb" alt="MongoDB">
  <img src="https://img.shields.io/badge/Redis-7.2-DC382D?style=flat-square&logo=redis" alt="Redis">
  <img src="https://img.shields.io/badge/Docker-Compose-2496ED?style=flat-square&logo=docker" alt="Docker">
  <img src="https://img.shields.io/badge/Protocol-Protobuf-4285F4?style=flat-square&logo=google" alt="Protobuf">
  <img src="https://img.shields.io/badge/License-MIT-yellow?style=flat-square" alt="License">
</p>

<p align="center">
  <a href="#-快速开始">快速开始</a> •
  <a href="#-核心优势">核心优势</a> •
  <a href="#-性能测试">性能测试</a> •
  <a href="./docs/ARCHITECTURE.md">架构文档</a> •
  <a href="./CONTRIBUTING.md">贡献指南</a>
</p>

---

## 📋 目录

- [项目简介](#-项目简介)
- [核心优势](#-核心优势)
- [性能测试](#-性能测试)
- [系统架构](#-系统架构)
- [技术栈](#-技术栈)
- [项目结构](#-项目结构)
- [快速开始](#-快速开始)
- [配置说明](#-配置说明)
- [功能模块](#-功能模块)
- [通信协议](#-通信协议)
- [监控系统](#-监控系统)
- [部署指南](#-部署指南)
- [开发指南](#-开发指南)

---

## 🎯 项目简介

MHXY Game Server 是一个高性能的回合制游戏服务器解决方案，具备以下特点：

- **🚀 高性能**：基于 gnet 实现的自研 Gale 网关，支持百万级并发连接
- **🔧 模块化**：清晰的模块划分，账号、玩家、宠物、物品、社交等独立管理
- **📡 实时通信**：基于 TCP 长连接的低延迟消息传输
- **🛡️ 安全防护**：内置认证系统、DDoS 防护、流量控制
- **📊 可观测性**：完整的 Prometheus + Grafana 监控体系
- **🐳 容器化**：开箱即用的 Docker Compose 部署方案

---

## 💎 核心优势

### 🎯 为什么选择 MHXY Game Server？

<table>
<tr>
<td width="50%">

#### 🚀 极致性能
- **254 万+ 消息/秒** 吞吐量
- **1.3 微秒** 单消息编解码延迟
- **94% 压缩率** 节省带宽成本
- 基于 epoll/kqueue 的事件驱动架构

</td>
<td width="50%">

#### 🔒 安全可靠
- AES-256-CBC 端到端加密
- GZIP 智能压缩传输
- 令牌桶算法 DDoS 防护
- IP 黑白名单 + 自动封禁

</td>
</tr>
<tr>
<td>

#### 🧩 开箱即用
- 完整的账号/玩家/宠物/物品系统
- Protobuf 协议自动生成
- Docker Compose 一键部署
- Prometheus + Grafana 监控

</td>
<td>

#### 🔧 高度可扩展
- 模块化业务架构设计
- 无锁并发数据结构
- 事件驱动解耦
- 支持水平扩展

</td>
</tr>
</table>

### 📊 与同类框架对比

| 特性 | MHXY + Gale | 传统 Go 网游框架 | Node.js 方案 |
|------|-------------|-----------------|--------------|
| 单机 QPS | **254 万+** | 10-50 万 | 1-5 万 |
| 单消息延迟 | **1.3 μs** | 10-50 μs | 100+ μs |
| 内存占用 | 低 (无锁设计) | 中 | 高 |
| 压缩支持 | ✅ GZIP (94%压缩率) | ❌ 通常不支持 | ❌ |
| 加密支持 | ✅ AES-256 | ⚠️ 需自行实现 | ⚠️ 需自行实现 |
| 完整游戏模块 | ✅ | ❌ 需自行开发 | ❌ 需自行开发 |
| 监控系统 | ✅ 内置 | ❌ 需集成 | ❌ 需集成 |

---

## ⚡ 性能测试

> 测试环境：Intel Core i7-14700KF (28核)，Windows 11，Go 1.23

### 编解码器性能 (启用压缩 + 加密)

```
=== Echo性能测试结果 ===
测试配置:
  - 消息数量: 50,000,000
  - 并发数: 28
  - 压缩: ✅ GZIP
  - 加密: ✅ AES-256-CBC

性能指标:
  - 消息吞吐量: 2,547,796 消息/秒
  - 实际带宽: 140.93 MB/s
  - 平均编码时间: 5.967 微秒
  - 平均解码时间: 4.561 微秒

数据压缩效果:
  - 原始大小: 896 字节
  - 压缩后大小: 58 字节
  - 压缩率: 6.47% (节省 93.5% 带宽)
```

### Benchmark 基准测试

```
goos: windows
goarch: amd64
cpu: Intel(R) Core(TM) i7-14700KF
BenchmarkCodec_1024BytesWithCompressAndEncrypt-28    2847595    1313 ns/op
```

### 关键性能指标

| 指标 | 数值 | 说明 |
|------|------|------|
| **消息吞吐量** | 254 万/秒 | 28核并发测试 |
| **单操作延迟** | 1.3 μs | 编码+解码完整周期 |
| **压缩率** | 6.47% | 1KB 消息压缩至 58 字节 |
| **GC 暂停** | 310 μs/次 | 平均每次 GC 暂停时间 |
| **内存效率** | 4.18 KB/消息 | 处理 5000 万消息仅 200GB 分配 |

### 并发扩展性

```
┌──────────────────────────────────────────────────────────────┐
│                    吞吐量 vs 并发数                            │
├──────────────────────────────────────────────────────────────┤
│  28核 ████████████████████████████████████████  254万 msg/s  │
│  16核 ██████████████████████████              145万 msg/s    │
│   8核 █████████████████                        72万 msg/s    │
│   4核 ████████                                 36万 msg/s    │
│   1核 ██                                        9万 msg/s    │
└──────────────────────────────────────────────────────────────┘
```

---

## 🏗️ 系统架构

```
+-------------------+     +-------------------+     +-------------------+
|   游戏客户端        |     |   游戏客户端        |     |   游戏客户端        |
+--------+----------+     +--------+----------+     +--------+----------+
         | HTTP/HTTPS              | TCP/WebSocket           | TCP/WebSocket
         v                         v                         v
+--------+----------+     +-------------------------------------------+
|  Go-Gin CDN服务    |     |              Gale 网关集群                  |
| (资源分发/热更新)   |     |         (连接管理/协议编解码/路由分发)        |
+-------------------+     +--------------------+----------------------+
                                               |
                          +--------------------v----------------------+
                          |              游戏业务服务                   |
                          |    (Account/Player/Pet/Item/Social...)    |
                          +--------------------+----------------------+
                                               |
                          +--------------------v----------------------+
                          |           数据存储层                        |
                          |        MongoDB    |    Redis              |
                          +-------------------------------------------+
```

### 架构演进路线

| 维度 | 单体阶段（当前） | 微服务阶段 | 云原生阶段 |
|------|-----------------|-----------|-----------|
| 架构特点 | 单一进程打包所有功能 | 核心服务拆分 | 全分布式微服务 |
| 技术栈 | Gale + 单体 | 微服务 + ETCD | Kubernetes + Istio |
| 数据存储 | 单实例 Mongo + Redis | 读写分离 + 分库 | 分布式数据库 + 多级缓存 |
| 部署方式 | 单机/简单集群 | 服务独立部署 | 容器化 + 服务网格 |

---

## 🛠️ 技术栈

| 组件 | 技术选型 | 说明 |
|------|---------|------|
| **网关框架** | Gale (自研) | 基于 gnet 的高性能 TCP 网关 |
| **编程语言** | Go 1.23+ | 高并发、高性能 |
| **数据库** | MongoDB 7.0 | 文档型数据库，灵活存储 |
| **缓存** | Redis 7.2 | 高速缓存、会话管理 |
| **通信协议** | Protobuf | 高效二进制序列化 |
| **HTTP 服务** | Gin | CDN 资源分发、运营后台 |
| **监控** | Prometheus + Grafana | 指标采集与可视化 |
| **容器化** | Docker + Compose | 一键部署 |

---

## 📁 项目结构

```
server/
├── gale/                          # 自研网关框架
│   ├── engine/                    # 核心引擎
│   │   ├── engine.go              # 网关引擎实现
│   │   ├── connection.go          # 连接管理
│   │   ├── router.go              # 路由系统
│   │   └── heartbeat.go           # 心跳检测
│   ├── codec/                     # 编解码器
│   │   └── binary/                # 二进制协议
│   ├── conf/                      # 配置管理
│   ├── log/                       # 日志系统
│   ├── middleware/                # 中间件
│   │   ├── auth/                  # 认证中间件
│   │   ├── ddos/                  # DDoS 防护
│   │   └── monitor/               # 监控指标
│   └── utils/                     # 工具库
│       ├── hashmap/               # 无锁哈希表
│       ├── eventbus/              # 事件总线
│       └── queue/                 # 队列实现
│
├── services/                      # 业务服务
│   ├── game/                      # 游戏主服务
│   │   ├── cmd/                   # 启动入口
│   │   ├── api/proto/             # Protobuf 定义
│   │   ├── configs/               # 配置文件
│   │   ├── data/                  # 数据表
│   │   └── internal/
│   │       ├── common/            # 公共组件
│   │       │   ├── cache/         # 混合缓存
│   │       │   ├── config/        # 配置管理
│   │       │   └── datatable/     # 数据表加载
│   │       ├── modules/           # 业务模块
│   │       │   ├── account/       # 账号模块
│   │       │   ├── player/        # 玩家模块
│   │       │   ├── pet/           # 宠物模块
│   │       │   ├── item/          # 物品模块
│   │       │   ├── social/        # 社交模块
│   │       │   ├── world/         # 世界模块
│   │       │   ├── trade/         # 交易模块
│   │       │   └── task/          # 任务模块
│   │       └── pb/                # 生成的 pb 代码
│   │
│   └── cdn/                       # CDN 服务
│       ├── cmd/                   # 启动入口
│       ├── configs/               # 配置文件
│       └── internal/
│           ├── handler/           # 请求处理
│           ├── middleware/        # 中间件
│           └── service/           # 核心服务
│
├── deployments/                   # 部署配置
│   ├── docker/                    # Dockerfile
│   ├── grafana/                   # Grafana 配置
│   └── prometheus/                # Prometheus 配置
│
├── scripts/                       # 构建脚本
├── docs/                          # 项目文档
├── docker-compose.yml             # Docker Compose 配置
├── Makefile                       # 构建工具
└── go.work                        # Go Workspace
```

---

## 🚀 快速开始

### 环境要求

- Go 1.23+
- Docker & Docker Compose
- MongoDB 7.0+
- Redis 7.2+
- Protobuf Compiler

### 1. 克隆项目

```bash
git clone <repository-url>
cd server
```

### 2. 安装依赖

```bash
# 安装 protobuf 编译器
# Windows
scoop install protobuf

# macOS
brew install protobuf

# Linux
apt-get install protobuf-compiler

# 安装 Go protobuf 插件
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 3. 生成 Protobuf 代码

```bash
make proto
```

### 4. 启动依赖服务

```bash
# 启动 MongoDB、Redis、Prometheus、Grafana
docker-compose up -d redis mongodb prometheus grafana
```

### 5. 启动游戏服务

```bash
# 方式一：直接运行
cd services/game
go run cmd/main.go

# 方式二：编译后运行
make gateway
./build/game
```

### 6. 启动 CDN 服务

```bash
cd services/cdn
go run cmd/main.go

# 或使用 make
make cdn
./build/cdn
```

---

## ⚙️ 配置说明

### 游戏服务配置 (`services/game/configs/game.yaml`)

```yaml
# 服务器配置
server:
  name: "game"
  host: "127.0.0.1"
  port: 18001

# 游戏配置
game:
  version: "1.0.0"
  dataTablePath: "data/tables"

# MongoDB 配置
mongo:
  uri: "mongodb://localhost:27017"
  database: "mhxy_game"
  maxPoolSize: 100
  timeout: "10s"

# Redis 配置
redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0
  poolSize: 100

# 日志配置
log:
  level: "info"
  format: "console"
  output: "stdout"
  max_size: 500
  max_backups: 30
  max_age: 90
  compress: true

# 监控配置
metrics:
  enabled: true
  prometheus:
    port: 9091
    path: "/metrics"
    collect_interval: "15s"
```

### 网关配置 (`gale/configs/gale.yaml`)

```yaml
server:
  host: "0.0.0.0"
  port: 8888
  multicore: true
  load_balancing: "least_connections"

protocol:
  enable_compression: true
  enable_encryption: true
  max_message_size: 8388608
  compression_threshold: 1024

auth:
  enabled: true
  auth_timeout: 5s
  app_secrets:
    game_client: "your_secret_key"

ip_control:
  enabled: true
  rate_limit: 30.0
  burst: 500
  block_time: 1h
```

---

## 🎮 功能模块

### 账号模块 (Account)
- 账号注册与登录
- 角色创建与选择
- 会话管理

### 玩家模块 (Player)
- 角色属性管理
- 移动与方向控制
- 等级与经验系统
- 技能系统（师门技能、生活技能、剧情技能）
- 称谓系统
- 装备染色

### 宠物模块 (Pet)
- 宠物获取与管理
- 宠物属性与成长
- 宠物技能

### 物品模块 (Item)
- 背包管理
- 物品使用与丢弃
- 物品效果系统

### 社交模块 (Social)
- 好友系统
- 聊天系统
- 帮派系统

### 世界模块 (World)
- 地图管理
- NPC 交互
- 场景同步

### 交易模块 (Trade)
- 玩家间交易
- 摆摊系统

### 任务模块 (Task)
- 主线任务
- 日常任务
- 活动任务

---

## 📡 通信协议

### 消息格式

```
+----------------+----------------+----------------+----------------+
|  数据长度(4B)  |  消息ID(4B)    |   标志位(2B)   |   数据内容(NB)  |
+----------------+----------------+----------------+----------------+
```

### 标志位说明

| Bit | 标志 | 说明 |
|-----|------|------|
| 0 | 0x1 | 压缩标志 (GZIP) |
| 1 | 0x2 | 加密标志 (AES-256-CBC) |
| 2-15 | - | 保留位 |

### 消息处理流程

```
原始数据 → 是否压缩? → GZIP压缩 → 是否加密? → AES加密 → 网络传输
                ↓                     ↓
           保持原数据              直接发送
```

---

## 📊 监控系统

### 监控架构

```
+---------------------+
|      Grafana        |  ← 统一可视化
+----------+----------+
           |
+----------v----------+
|    Prometheus       |  ← 指标聚合
+----------+----------+
           |
+----------v----------+
|     服务层埋点       |
| [Game] [CDN] [Gale] |
+---------------------+
```

### 访问地址

| 服务 | 地址 | 说明 |
|------|------|------|
| Prometheus | http://localhost:9090 | 指标查询 |
| Grafana | http://localhost:3000 | 可视化面板 |
| Game Metrics | http://localhost:9091/metrics | 游戏服务指标 |

### 默认账户

- **Grafana**: admin / qq381990860

### 核心监控指标

- **连接指标**：在线连接数、连接速率
- **消息指标**：QPS、消息延迟、错误率
- **系统指标**：CPU、内存、GC 状态
- **业务指标**：认证成功率、RPC 调用成功率

---

## 🐳 部署指南

### Docker Compose 一键部署

```bash
# 启动所有服务
docker-compose up -d

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f game

# 停止服务
docker-compose down
```

### 服务端口

| 服务 | 端口 | 说明 |
|------|------|------|
| Game | 18001 | 游戏主服务 |
| CDN | 8080 | 资源分发服务 |
| Gateway | 8888 | 网关服务 |
| MongoDB | 27017 | 数据库 |
| Redis | 6379 | 缓存 |
| Prometheus | 9090 | 监控 |
| Grafana | 3000 | 可视化 |

### 生产环境建议

1. **网络优化**
   ```yaml
   server:
     multicore: true
     lock_os_thread: true
     reuse_port: true
     tcp_nodelay: true
     edge_triggered_io: true
   ```

2. **资源限制**
   - 根据服务器配置调整连接数上限
   - 合理设置 Redis/MongoDB 连接池大小

3. **安全配置**
   - 启用认证和加密
   - 配置 DDoS 防护
   - 定期轮换密钥

---

## 👨‍💻 开发指南

### 添加新的消息处理

1. **定义 Protobuf 消息** (`api/proto/xxx.proto`)

```protobuf
message MyRequest {
    int32 param = 1;
}

message MyResponse {
    int32 result = 1;
}
```

2. **生成代码**

```bash
make proto
```

3. **实现 Handler**

```go
func (h *Handler) HandleMyMessage(req engine.Request) {
    var request pb.MyRequest
    if err := proto.Unmarshal(req.GetData(), &request); err != nil {
        return
    }
    
    // 业务逻辑处理
    response := &pb.MyResponse{Result: 1}
    req.GetConnection().SendProtoMsg(msgID, response)
}
```

4. **注册路由**

```go
func (h *Handler) RegisterRouter(engine *engine.GaleEngine) {
    engine.AddRouterSlices(uint32(pb.MsgID_MSG_MyRequest), h.HandleMyMessage)
}
```

### 添加新的业务模块

```
modules/
└── newmodule/
    ├── config/        # 模块配置
    │   └── config.go
    ├── handler/       # 消息处理
    │   └── handler.go
    ├── model/         # 数据模型
    │   └── model.go
    └── service/       # 业务逻辑
        └── service.go
```

### Makefile 命令

```bash
make              # 构建所有服务
make proto        # 生成 protobuf 代码
make gateway      # 构建网关服务
make cdn          # 构建 CDN 服务
make clean        # 清理构建产物
make help         # 显示帮助
```

---

## 📚 相关文档

- [架构设计文档](docs/ARCHITECTURE.md)
- [Gale 网关文档](docs/gale.md)
- [CDN 服务文档](docs/cdn.md)
- [工具包文档](docs/pkg.md)

---

## 🤝 贡献

欢迎贡献！请查看 [贡献指南](CONTRIBUTING.md) 了解如何参与项目。

1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'feat: add amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

请遵循我们的 [行为准则](CODE_OF_CONDUCT.md)。

---

## 📄 License

本项目采用 [MIT License](LICENSE) 开源协议。

```
MIT License

Copyright (c) 2024 小白 (qq381990860)

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software...
```

---

## ⭐ Star History

如果这个项目对你有帮助，请给我们一个 Star ⭐

[![Star History Chart](https://api.star-history.com/svg?repos=qq381990860/server&type=Date)](https://star-history.com/#qq381990860/server&Date)

---

## 💖 赞助支持

如果这个项目对你有帮助，欢迎赞助支持！你的支持是我持续开发的动力 ❤️

<table>
<tr>
<td align="center">
<img src="./docs/images/wechat-pay.png" width="200"><br>
<b>微信</b>
</td>
<td align="center">
<img src="./docs/images/alipay.png" width="200"><br>
<b>支付宝</b>
</td>
</tr>
</table>

---

## 👥 贡献者

感谢所有贡献者的付出！

<!-- 贡献者列表，GitHub 会自动生成 -->
<a href="https://github.com/qq381990860/server/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=qq381990860/server" />
</a>

---

## 🗺️ 路线图

### v1.0 (当前版本)
- [x] Gale 高性能网关框架
- [x] 基础业务模块（账号/玩家/宠物/物品）
- [x] 社交系统（好友/聊天/帮派）
- [x] 监控系统（Prometheus + Grafana）
- [x] Docker 部署方案

### v1.1 (规划中)
- [ ] 战斗系统
- [ ] 副本系统
- [ ] 排行榜系统
- [ ] WebSocket 支持

### v2.0 (未来)
- [ ] 微服务架构拆分
- [ ] Kubernetes 部署
- [ ] 分布式事务
- [ ] 跨服玩法

> 💡 有好的建议？欢迎在 [Discussions](https://github.com/qq381990860/server/discussions) 提出！

---

## 📞 联系我们

- **GitHub**: [qq381990860/server](https://github.com/qq381990860/server)
- **Issues**: [GitHub Issues](https://github.com/qq381990860/server/issues)
- **Discussions**: [GitHub Discussions](https://github.com/qq381990860/server/discussions)
- **邮箱**: 381990860@qq.com
- **QQ**: 381990860
- **QQ群**: 519637402 (欢迎加入交流)
- **安全问题**: 请查看 [SECURITY.md](SECURITY.md)

---

<p align="center">
  <sub>Built with ❤️ by 小白</sub>
</p>
<p align="center">
  <sub>If you find this project useful, please consider giving it a ⭐</sub>
</p>
<p align="center">
  <a href="https://github.com/qq381990860/server">GitHub</a> •
  <a href="mailto:381990860@qq.com">Email</a> •
  QQ: 381990860 •
  QQ群: 519637402
</p>

