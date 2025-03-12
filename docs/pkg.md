# pkg 包文档

## 1. 概述

pkg包提供了一系列通用工具和基础设施,包括:

- hashmap: 无锁线程安全的哈希映射实现
- pool: 对象池和字节缓冲池
- table: 数据表和读取器
- password: 密码加密和验证
- log: 日志工具
- conf: 配置管理
- event: 事件系统

## 2. hashmap 包

### 2.1 简介

提供了一个针对读取优化的无锁线程安全HashMap实现。

### 2.2 主要特性

- 无锁设计,线程安全
- 读取操作优化
- 支持泛型
- 自动扩容
- 支持并发访问

### 2.3 核心类型

```go
type Map[Key hashable, Value any] struct {
    // ... 内部字段
}
```

### 2.4 主要方法

- `New[Key, Value]()`: 创建新的Map实例
- `Get(key Key)`: 获取值
- `GetOrInsert(key Key, value Value)`: 获取或插入值
- `Del(key Key)`: 删除键值对
- `Len()`: 获取元素数量
- `Range(f func(Key, Value) bool)`: 遍历所有元素

### 2.5 使用示例

```go
// 创建map
m := hashmap.New[string, int]()

// 设置值
m.GetOrInsert("key", 123)

// 获取值
value, exists := m.Get("key")

// 删除值
deleted := m.Del("key")
```

## 3. pool 包

### 3.1 简介

提供了通用对象池和字节缓冲池的实现。

### 3.2 主要特性

- 支持泛型对象池
- 内置字节缓冲池
- 自动容量优化
- 防内存碎片

### 3.3 核心类型

```go
// 泛型对象池
type Pool[T any] struct {
    // ... 内部字段
}

// 字节缓冲区
type ByteBuffer struct {
    B []byte
}
```

### 3.4 主要方法

- `NewPool[T](newFn, capacityFn)`: 创建新的对象池
- `Get()`: 获取对象
- `Put(obj)`: 归还对象
- `ByteBuffer.Write(p []byte)`: 写入数据
- `ByteBuffer.Reset()`: 重置缓冲区

### 3.5 使用示例

```go
// 创建对象池
pool := pool.NewPool[*ByteBuffer](
    func() *ByteBuffer { return &ByteBuffer{} },
    func(b *ByteBuffer) int { return len(b.B) },
)

// 获取对象
buf := pool.Get()

// 使用后归还
pool.Put(buf)
```

## 4. table 包

### 4.1 简介

提供了数据表基类和数据读取器的实现。

### 4.2 主要特性

- 支持泛型数据表
- 无锁读取设计
- ID索引支持
- 二进制数据读取

### 4.3 核心类型

```go
// 数据表基类
type DataTableBase[T Entity] struct {
    // ... 内部字段
}

// 数据读取器
type DataReader struct {
    // ... 内部字段
}
```

### 4.4 主要方法

数据表:
- `NewDataTableBase[T]()`: 创建数据表
- `AddEntity(entity T)`: 添加实体
- `GetById(id int32)`: 获取实体
- `GetList()`: 获取所有实体

数据读取器:
- `NewDataReader(data []byte)`: 创建读取器
- `ReadInt32()`: 读取整数
- `ReadString()`: 读取字符串
- `ReadFloat32()`: 读取浮点数

### 4.5 使用示例

```go
// 创建数据表
table := table.NewDataTableBase[MyEntity]()

// 添加实体
table.AddEntity(entity)

// 获取实体
entity := table.GetById(1)
```

## 5. password 包

### 5.1 简介

提供了基于Argon2的密码哈希生成和验证功能。

### 5.2 主要特性

- 使用Argon2id算法
- 可配置的哈希参数
- 安全的密码验证
- 内置盐值生成

### 5.3 核心类型

```go
type Params struct {
    Memory      uint32
    Iterations  uint32
    Parallelism uint8
    SaltLength  uint32
    KeyLength   uint32
}
```

### 5.4 主要方法

- `GenerateHash(password string, p *Params)`: 生成密码哈希
- `VerifyPassword(password, encodedHash string)`: 验证密码

### 5.5 使用示例

```go
// 生成密码哈希
hash, _ := password.GenerateHash("mypassword", nil)

// 验证密码
valid, _ := password.VerifyPassword("mypassword", string(hash))
```

## 6. 性能优化建议

1. hashmap:
   - 读多写少的场景最适合
   - 预估容量并使用NewSized创建
   - 避免频繁删除操作

2. pool:
   - 对象池大小根据实际并发量设置
   - 重用对象前确保Reset
   - 避免长时间持有池化对象

3. table:
   - 批量添加数据时预分配容量
   - 利用ID索引加速查找
   - 读取大数据时注意内存使用

## 7. 线程安全说明

1. hashmap:
   - 所有操作都是线程安全的
   - 写操作可能会触发自动扩容
   - Range遍历不阻塞写操作

2. pool:
   - Get/Put操作是线程安全的
   - 对象使用期间需要自行保证线程安全
   - 池化对象的Reset非线程安全

3. table:
   - 读操作是无锁的且线程安全
   - 写操作(AddEntity)是原子的
   - GetList返回的切片仅供读取

## 8. log 包

### 8.1 简介

基于zap的高性能日志系统,支持日志分级、轮转和格式化输出。

### 8.2 主要特性

- 基于zap的高性能实现
- 支持JSON和Console输出格式
- 文件自动轮转
- 支持日志钩子
- 支持多级别日志
- 支持格式化输出

### 8.3 核心类型

```go
type Config struct {
    Level      string // 日志级别
    Format     string // 输出格式(json/console)
    Output     string // 输出目标
    MaxSize    int    // 单个文件最大尺寸,单位MB
    MaxBackups int    // 最多保留多少个备份
    MaxAge     int    // 最多保留多少天
    Compress   bool   // 是否压缩归档
}
```

### 8.4 主要方法

- `Init(cfg *Config)`: 初始化日志系统
- `Debug/Info/Warn/Error/Fatal`: 输出不同级别日志
- `Debugf/Infof/Warnf/Errorf/Fatalf`: 格式化输出日志
- `RegisterHook(hook func(zapcore.Entry) error)`: 注册日志钩子
- `GetLogger()`: 获取日志实例

### 8.5 使用示例

```go
// 初始化日志
cfg := &log.Config{
    Level:  "info",
    Format: "console",
    Output: "logs/app.log",
}
log.Init(cfg)

// 输出日志
log.Info("这是一条信息")
log.Errorf("发生错误: %v", err)
```

## 9. conf 包

### 9.1 简介

提供配置文件加载和热更新功能,支持YAML格式配置文件。

### 9.2 主要特性

- YAML配置文件支持
- 配置自动重载
- 支持默认值
- 支持环境变量
- 类型自动转换
- 支持时间格式

### 9.3 核心类型

```go
// 文件监听器
type FileWatcher[T any] struct {
    // ... 内部字段
}
```

### 9.4 主要方法

- `Load(filename string, v interface{})`: 加载配置文件
- `LoadAndWatch(filename string, v interface{})`: 加载并监听配置变化
- `YamlToJson(data []byte)`: YAML转JSON
- `SetDefaults(v interface{})`: 设置默认值

### 9.5 使用示例

```go
// 定义配置结构
type Config struct {
    Port     int           `yaml:"port" default:"8080"`
    LogLevel string        `yaml:"log_level" default:"info"`
    Timeout  time.Duration `yaml:"timeout" default:"5s"`
}

// 加载配置
var cfg Config
err := conf.LoadAndWatch("config.yaml", &cfg)
```

## 10. event 包

### 10.1 简介

提供泛型事件派发系统,支持异步事件处理和超时控制。

### 10.2 主要特性

- 泛型事件支持
- 异步事件处理
- Worker池控制
- 超时处理
- 错误处理
- 并发安全

### 10.3 核心类型

```go
// 事件处理器
type EventHandler[T any, E EventTyper] func(ctx context.Context, data T) error

// 事件派发器
type EventDispatcher[T any, E EventTyper] struct {
    // ... 内部字段
}
```

### 10.4 主要方法

- `NewEventDispatcher[T, E]()`: 创建事件派发器
- `AddEventListener()`: 添加事件监听
- `RemoveEventListener()`: 移除事件监听
- `DispatchEvent()`: 派发事件
- `RemoveAllEventListener()`: 移除所有监听

### 10.5 使用示例

```go
// 创建事件派发器
dispatcher := event.NewEventDispatcher[MyData, string](
    100,                // 最大worker数
    5*time.Second,      // 超时时间
    func(err error) {   // 错误处理
        log.Error(err)
    },
)

// 添加监听器
dispatcher.AddEventListener("user.login", func(ctx context.Context, data MyData) error {
    // 处理事件
    return nil
})

// 派发事件
dispatcher.DispatchEvent("user.login", data)
```

## 11. 最佳实践

1. 日志使用:
   - 合理设置日志级别
   - 使用结构化日志
   - 定期清理日志文件
   - 注意日志内容安全性

2. 配置管理:
   - 使用环境变量覆盖配置
   - 合理设置默认值
   - 注意配置文件权限
   - 定期备份配置

3. 事件处理:
   - 合理设置超时时间
   - 控制worker数量
   - 避免长时间阻塞
   - 做好错误处理

## 12. 性能优化

1. 日志系统:
   - 使用适当的日志级别
   - 避免频繁日志轮转
   - 使用异步日志
   - 批量写入日志

2. 配置系统:
   - 缓存配置数据
   - 限制配置文件大小
   - 控制重载频率
   - 使用高效的解析器

3. 事件系统:
   - 合理设置worker池大小
   - 避免事件处理超时
   - 使用合适的缓冲区大小
   - 及时清理无用监听器 