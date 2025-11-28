# 🧰 工具包文档

> Gale 框架的通用工具包集合，提供高性能的基础组件。

---

## 📋 目录

- [概述](#概述)
- [hashmap - 无锁哈希表](#hashmap---无锁哈希表)
- [bytebufferpool - 字节缓冲池](#bytebufferpool---字节缓冲池)
- [eventbus - 事件总线](#eventbus---事件总线)
- [queue - 队列实现](#queue---队列实现)
- [log - 日志系统](#log---日志系统)
- [conf - 配置管理](#conf---配置管理)
- [性能优化建议](#性能优化建议)

---

## 概述

工具包提供了一系列高性能、线程安全的基础组件：

| 包名 | 功能 | 特点 |
|------|------|------|
| `hashmap` | 无锁哈希表 | 读优化、高并发 |
| `bytebufferpool` | 字节缓冲池 | 零分配、复用 |
| `eventbus` | 事件总线 | 解耦、异步 |
| `queue` | 队列实现 | 优先级、环形 |
| `log` | 日志系统 | 高性能、轮转 |
| `conf` | 配置管理 | 热加载、监听 |

---

## hashmap - 无锁哈希表

### 简介

提供读优化的无锁线程安全 HashMap 实现，适用于读多写少的高并发场景。

### 特性

- ✅ 无锁设计，线程安全
- ✅ 读取操作优化
- ✅ 支持泛型
- ✅ 自动扩容
- ✅ 并发安全遍历

### 数据结构

```
┌─────────────────────────────────────────────────────────────┐
│                        Map[K, V]                             │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────────┐                                         │
│  │     hasher      │  键哈希函数                              │
│  └─────────────────┘                                         │
│  ┌─────────────────┐                                         │
│  │      store      │──▶ atomic.Pointer[store[K, V]]         │
│  └─────────────────┘     │                                   │
│                          ▼                                   │
│                    ┌──────────────────────────────┐         │
│                    │ index: []*ListElement[K, V]  │         │
│                    │ array: unsafe.Pointer        │         │
│                    │ keyShifts: uintptr           │         │
│                    │ count: atomic.Uintptr        │         │
│                    └──────────────────────────────┘         │
│  ┌─────────────────┐                                         │
│  │   linkedList    │──▶ 排序链表 (用于遍历)                   │
│  └─────────────────┘                                         │
│  ┌─────────────────┐                                         │
│  │    resizing     │  调整大小标志 (atomic)                   │
│  └─────────────────┘                                         │
└─────────────────────────────────────────────────────────────┘
```

### API

```go
// 创建 Map
func New[Key hashable, Value any]() *Map[Key, Value]
func NewSized[Key hashable, Value any](size uintptr) *Map[Key, Value]

// 基本操作
func (m *Map[K, V]) Get(key K) (V, bool)
func (m *Map[K, V]) Set(key K, value V)
func (m *Map[K, V]) Del(key K) bool
func (m *Map[K, V]) Len() int

// 高级操作
func (m *Map[K, V]) GetOrInsert(key K, value V) (V, bool)
func (m *Map[K, V]) Insert(key K, value V) bool
func (m *Map[K, V]) Range(f func(K, V) bool)
func (m *Map[K, V]) FillRate() int
func (m *Map[K, V]) Grow(newSize uintptr)
```

### 使用示例

```go
package main

import "gale/utils/hashmap"

func main() {
    // 创建 Map
    m := hashmap.New[string, int]()
    
    // 设置值
    m.Set("player_1001", 100)
    m.Set("player_1002", 200)
    
    // 获取值
    score, exists := m.Get("player_1001")
    if exists {
        fmt.Println("Score:", score)  // Score: 100
    }
    
    // 获取或插入
    value, loaded := m.GetOrInsert("player_1003", 300)
    // loaded=false 表示是新插入的
    
    // 遍历
    m.Range(func(key string, value int) bool {
        fmt.Printf("%s: %d\n", key, value)
        return true  // 返回 false 停止遍历
    })
    
    // 删除
    m.Del("player_1001")
    
    // 获取长度
    fmt.Println("Count:", m.Len())
}
```

### 连接管理器示例

```go
// 使用 hashmap 管理连接
type ConnManager struct {
    conns *hashmap.Map[uint64, Connection]
}

func NewConnManager() *ConnManager {
    return &ConnManager{
        conns: hashmap.New[uint64, Connection](),
    }
}

func (cm *ConnManager) Add(conn Connection) {
    cm.conns.Set(conn.GetID(), conn)
}

func (cm *ConnManager) Remove(id uint64) {
    cm.conns.Del(id)
}

func (cm *ConnManager) Broadcast(msg []byte) {
    cm.conns.Range(func(id uint64, conn Connection) bool {
        conn.Send(msg)
        return true
    })
}
```

### 性能特点

| 操作 | 复杂度 | 并发安全 |
|------|--------|---------|
| Get | O(1) 平均 | ✅ 无锁 |
| Set | O(1) 平均 | ✅ CAS |
| Del | O(1) 平均 | ✅ CAS |
| Range | O(n) | ✅ 快照 |

---

## bytebufferpool - 字节缓冲池

### 简介

提供高效的字节缓冲区池化管理，减少内存分配和 GC 压力。

### 特性

- ✅ 对象池复用
- ✅ 自动容量调整
- ✅ 防内存碎片
- ✅ 线程安全

### API

```go
// 字节缓冲区
type ByteBuffer struct {
    B []byte
}

// 获取和归还
func Get() *ByteBuffer
func Put(b *ByteBuffer)

// 缓冲区操作
func (b *ByteBuffer) Write(p []byte) (int, error)
func (b *ByteBuffer) WriteString(s string) (int, error)
func (b *ByteBuffer) WriteByte(c byte) error
func (b *ByteBuffer) Bytes() []byte
func (b *ByteBuffer) String() string
func (b *ByteBuffer) Len() int
func (b *ByteBuffer) Reset()
```

### 使用示例

```go
package main

import "gale/utils/bytebufferpool"

func main() {
    // 获取缓冲区
    buf := bytebufferpool.Get()
    defer bytebufferpool.Put(buf)  // 使用完归还
    
    // 写入数据
    buf.WriteString("Hello, ")
    buf.WriteString("World!")
    buf.WriteByte('!')
    
    // 读取数据
    data := buf.Bytes()
    fmt.Println(string(data))  // Hello, World!!
    
    // 重置后可复用
    buf.Reset()
    buf.WriteString("New content")
}
```

### 编解码器中使用

```go
func (c *BinaryCodec) Encode(msg Message) ([]byte, error) {
    // 从池中获取缓冲区
    buf := bytebufferpool.Get()
    defer bytebufferpool.Put(buf)
    
    // 写入头部
    binary.Write(buf, binary.LittleEndian, uint32(len(msg.Data)))
    binary.Write(buf, binary.LittleEndian, msg.MsgID)
    binary.Write(buf, binary.LittleEndian, msg.Flags)
    
    // 写入数据
    buf.Write(msg.Data)
    
    // 返回拷贝（因为缓冲区会被复用）
    result := make([]byte, buf.Len())
    copy(result, buf.Bytes())
    return result, nil
}
```

---

## eventbus - 事件总线

### 简介

提供发布-订阅模式的事件系统，用于模块间解耦通信。

### 特性

- ✅ 发布-订阅模式
- ✅ 支持多订阅者
- ✅ 异步事件处理
- ✅ 通配符订阅
- ✅ 线程安全

### API

```go
// 创建事件总线
func New() *EventBus

// 订阅事件
func (bus *EventBus) Subscribe(topic string, fn interface{}) error
func (bus *EventBus) SubscribeAsync(topic string, fn interface{}) error
func (bus *EventBus) SubscribeOnce(topic string, fn interface{}) error

// 发布事件
func (bus *EventBus) Publish(topic string, args ...interface{})

// 取消订阅
func (bus *EventBus) Unsubscribe(topic string, handler interface{}) error

// 检查是否有订阅者
func (bus *EventBus) HasCallback(topic string) bool
```

### 使用示例

```go
package main

import "gale/utils/eventbus"

// 定义事件
type PlayerLevelUpEvent struct {
    PlayerID uint64
    OldLevel int
    NewLevel int
}

func main() {
    bus := eventbus.New()
    
    // 订阅事件
    bus.Subscribe("player.levelup", func(event PlayerLevelUpEvent) {
        fmt.Printf("玩家 %d 升级: %d -> %d\n", 
            event.PlayerID, event.OldLevel, event.NewLevel)
    })
    
    // 异步订阅
    bus.SubscribeAsync("player.levelup", func(event PlayerLevelUpEvent) {
        // 发送成就检测（异步执行）
        checkAchievements(event.PlayerID, event.NewLevel)
    })
    
    // 发布事件
    bus.Publish("player.levelup", PlayerLevelUpEvent{
        PlayerID: 1001,
        OldLevel: 10,
        NewLevel: 11,
    })
}
```

### 游戏服务中使用

```go
// 玩家服务
type PlayerService struct {
    eventbus *eventbus.EventBus
}

func (s *PlayerService) LevelUp(playerID uint64) {
    player := s.getPlayer(playerID)
    oldLevel := player.Level
    player.Level++
    
    // 发布升级事件
    s.eventbus.Publish("player.levelup", PlayerLevelUpEvent{
        PlayerID: playerID,
        OldLevel: oldLevel,
        NewLevel: player.Level,
    })
}

// 成就服务订阅升级事件
type AchievementService struct{}

func (s *AchievementService) Init(bus *eventbus.EventBus) {
    bus.Subscribe("player.levelup", s.onPlayerLevelUp)
}

func (s *AchievementService) onPlayerLevelUp(event PlayerLevelUpEvent) {
    // 检查是否达成升级成就
    s.checkLevelAchievement(event.PlayerID, event.NewLevel)
}
```

---

## queue - 队列实现

### 简介

提供多种队列实现，包括优先级队列和环形队列。

### 队列类型

| 类型 | 特点 | 适用场景 |
|------|------|---------|
| Queue | 通用队列 | 任务队列 |
| PriorityQueue | 优先级队列 | 技能冷却、定时任务 |
| Ring | 环形缓冲区 | 消息缓存 |

### 优先级队列

```go
// 优先级队列接口
type PriorityQueue[T any] interface {
    Push(item T, priority int)
    Pop() (T, bool)
    Peek() (T, bool)
    Len() int
    IsEmpty() bool
}
```

**使用示例：**

```go
// 技能冷却管理
type SkillCooldown struct {
    SkillID   int32
    ReadyTime time.Time
}

func main() {
    pq := queue.NewPriorityQueue[SkillCooldown]()
    
    // 添加技能冷却
    pq.Push(SkillCooldown{SkillID: 1, ReadyTime: time.Now().Add(5*time.Second)}, 5)
    pq.Push(SkillCooldown{SkillID: 2, ReadyTime: time.Now().Add(3*time.Second)}, 3)
    pq.Push(SkillCooldown{SkillID: 3, ReadyTime: time.Now().Add(10*time.Second)}, 10)
    
    // 按优先级取出（最小值优先）
    for !pq.IsEmpty() {
        skill, _ := pq.Pop()
        fmt.Printf("技能 %d 将在 %v 就绪\n", skill.SkillID, skill.ReadyTime)
    }
}
```

### 环形缓冲区

```go
// 环形缓冲区
type Ring[T any] struct {
    // ...
}

// API
func NewRing[T any](capacity int) *Ring[T]
func (r *Ring[T]) Push(item T) bool
func (r *Ring[T]) Pop() (T, bool)
func (r *Ring[T]) Len() int
func (r *Ring[T]) Cap() int
func (r *Ring[T]) IsFull() bool
func (r *Ring[T]) IsEmpty() bool
```

**使用示例：**

```go
// 消息历史缓存
type MessageCache struct {
    ring *queue.Ring[ChatMessage]
}

func NewMessageCache(capacity int) *MessageCache {
    return &MessageCache{
        ring: queue.NewRing[ChatMessage](capacity),
    }
}

func (c *MessageCache) Add(msg ChatMessage) {
    // 环形缓冲区满时自动覆盖最旧的消息
    c.ring.Push(msg)
}

func (c *MessageCache) GetRecent(count int) []ChatMessage {
    // 获取最近的消息
    // ...
}
```

---

## log - 日志系统

### 简介

基于 zap 的高性能日志系统，支持日志分级、轮转和格式化输出。

### 特性

- ✅ 基于 zap 高性能实现
- ✅ 支持 JSON 和 Console 格式
- ✅ 文件自动轮转
- ✅ 日志钩子支持
- ✅ 多级别日志

### 配置

```go
type Config struct {
    Level      string // 日志级别: debug/info/warn/error
    Format     string // 输出格式: json/console
    Output     string // 输出目标: stdout/文件路径
    MaxSize    int    // 单个文件最大尺寸(MB)
    MaxBackups int    // 最多保留备份数
    MaxAge     int    // 最多保留天数
    Compress   bool   // 是否压缩归档
}
```

### API

```go
// 初始化
func Init(cfg *Config) error

// 日志输出
func Debug(msg string, fields ...zap.Field)
func Info(msg string, fields ...zap.Field)
func Warn(msg string, fields ...zap.Field)
func Error(msg string, fields ...zap.Field)
func Fatal(msg string, fields ...zap.Field)

// 格式化输出
func Debugf(template string, args ...interface{})
func Infof(template string, args ...interface{})
func Warnf(template string, args ...interface{})
func Errorf(template string, args ...interface{})
func Fatalf(template string, args ...interface{})

// 钩子
func RegisterHook(hook func(zapcore.Entry) error)

// 获取 Logger
func GetLogger() *zap.Logger
func Sync() error
```

### 使用示例

```go
package main

import "gale/log"

func main() {
    // 初始化日志
    cfg := &log.Config{
        Level:      "info",
        Format:     "console",
        Output:     "logs/app.log",
        MaxSize:    500,
        MaxBackups: 30,
        MaxAge:     90,
        Compress:   true,
    }
    log.Init(cfg)
    defer log.Sync()
    
    // 输出日志
    log.Info("服务启动")
    log.Infof("监听端口: %d", 8888)
    
    // 带字段的日志
    log.Info("玩家登录",
        zap.Uint64("player_id", 1001),
        zap.String("ip", "192.168.1.1"),
    )
    
    // 错误日志
    if err != nil {
        log.Errorf("处理失败: %v", err)
    }
}
```

### 日志钩子

```go
// 注册错误日志钩子（用于监控告警）
log.RegisterHook(func(entry zapcore.Entry) error {
    if entry.Level >= zapcore.ErrorLevel {
        // 发送告警通知
        alertService.Send(entry.Message)
        
        // 记录到指标
        metrics.RecordError(entry.Caller.String(), entry.Message)
    }
    return nil
})
```

---

## conf - 配置管理

### 简介

提供配置文件加载和热更新功能，支持 YAML 格式。

### 特性

- ✅ YAML 配置支持
- ✅ 配置热更新
- ✅ 默认值支持
- ✅ 环境变量支持
- ✅ 类型自动转换

### API

```go
// 加载配置
func Load(filename string, v interface{}) error
func LoadAndWatch(filename string, v interface{}) error

// 配置监听
type FileWatcher[T any] struct {}
func NewFileWatcher[T any](filename string) *FileWatcher[T]
func (w *FileWatcher[T]) OnChange(fn func(*T))
func (w *FileWatcher[T]) GetConfig() *T

// 工具函数
func YamlToJson(data []byte) ([]byte, error)
func SetDefaults(v interface{}) error
```

### 使用示例

```go
package main

import "gale/conf"

// 配置结构体
type GameConfig struct {
    Server struct {
        Host string `yaml:"host" default:"0.0.0.0"`
        Port int    `yaml:"port" default:"8080"`
    } `yaml:"server"`
    
    Database struct {
        URI      string        `yaml:"uri"`
        Timeout  time.Duration `yaml:"timeout" default:"10s"`
        PoolSize int           `yaml:"pool_size" default:"100"`
    } `yaml:"database"`
}

func main() {
    var cfg GameConfig
    
    // 加载并监听配置变化
    if err := conf.LoadAndWatch("configs/game.yaml", &cfg); err != nil {
        panic(err)
    }
    
    fmt.Printf("服务器: %s:%d\n", cfg.Server.Host, cfg.Server.Port)
    
    // 配置变化时自动重新加载
}
```

### 配置验证

```go
type Config struct {
    Port int `yaml:"port" validate:"required,min=1,max=65535"`
    Host string `yaml:"host" validate:"required,ip"`
}

func (c *Config) Validate() error {
    if c.Port <= 0 || c.Port > 65535 {
        return errors.New("端口号无效")
    }
    return nil
}
```

---

## 性能优化建议

### hashmap 优化

```go
// ✅ 预分配容量
m := hashmap.NewSized[string, int](10000)

// ✅ 读多写少场景最适合
// ❌ 避免频繁删除操作（会产生碎片）
```

### bytebufferpool 优化

```go
// ✅ 使用完及时归还
buf := bytebufferpool.Get()
defer bytebufferpool.Put(buf)

// ✅ 重用前 Reset
buf.Reset()
buf.WriteString("new data")

// ❌ 不要长时间持有池化对象
```

### eventbus 优化

```go
// ✅ 使用异步订阅处理耗时操作
bus.SubscribeAsync("heavy.task", func(data interface{}) {
    // 耗时操作
})

// ❌ 避免在同步处理器中阻塞
bus.Subscribe("event", func(data interface{}) {
    time.Sleep(time.Second)  // 不要这样做！
})
```

### log 优化

```go
// ✅ 使用适当的日志级别
log.Debug("详细调试信息")  // 生产环境关闭
log.Info("重要信息")

// ✅ 使用结构化日志
log.Info("请求处理",
    zap.String("method", "GET"),
    zap.Int("status", 200),
    zap.Duration("latency", time.Millisecond*50),
)

// ❌ 避免在热路径中使用格式化日志
log.Infof("请求: %v", req)  // 格式化有额外开销
```

---

## 线程安全说明

| 包 | 读操作 | 写操作 | 遍历 |
|-----|--------|--------|------|
| hashmap | ✅ 无锁 | ✅ CAS | ✅ 快照 |
| bytebufferpool | ✅ | ✅ | - |
| eventbus | ✅ | ✅ | ✅ |
| queue | ✅ | ✅ | ⚠️ |
| log | ✅ | ✅ | - |
| conf | ✅ | ⚠️ 重载时 | - |

---

<p align="center">
  <sub>Gale Utils - High Performance Utility Libraries</sub>
</p>

