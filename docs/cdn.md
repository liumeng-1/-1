# 📦 CDN 文件管理系统

> 基于 Go-Gin 的轻量级游戏资源分发服务，支持热更新补丁下载和运营后台 API。

---

## 📋 目录

- [系统概述](#系统概述)
- [主要特性](#主要特性)
- [系统架构](#系统架构)
- [快速开始](#快速开始)
- [API 接口](#api-接口)
- [配置说明](#配置说明)
- [前端功能](#前端功能)
- [安全特性](#安全特性)
- [部署说明](#部署说明)

---

## 系统概述

CDN 文件管理系统是专为游戏资源分发设计的轻量级服务，提供以下核心能力：

- **资源分发**：游戏静态资源的 HTTP 下载服务
- **热更新**：游戏补丁包的版本管理和分发
- **运营后台**：文件管理的 Web 界面和 API
- **权限控制**：基于 API Key 的管理员认证

---

## 主要特性

### 🚀 核心功能

| 功能 | 说明 |
|------|------|
| 文件管理 | 支持文件上传、下载、删除和列表查看 |
| 安全认证 | 基于 API Key 的管理员认证机制 |
| 存储统计 | 实时显示存储空间使用情况 |
| 拖拽上传 | 支持文件拖拽和多文件批量上传 |
| 跨域支持 | 内置 CORS 跨域支持 |

### 🎨 界面特性

- **Glass UI 设计风格**：现代化毛玻璃效果
- **响应式布局**：适配桌面和移动设备
- **深色/浅色主题**：支持主题切换
- **动画效果**：流畅的过渡动画
- **Toast 消息**：优雅的操作反馈

---

## 系统架构

### 目录结构

```
services/cdn/
├── cmd/
│   ├── main.go              # 程序入口
│   └── static/              # 静态资源文件
│       ├── index.html       # 前端页面
│       ├── index.css        # 样式文件
│       └── index.js         # 前端逻辑
├── configs/
│   └── cdn.yaml             # 配置文件
└── internal/
    ├── config/              # 配置管理
    │   └── config.go
    ├── handler/             # 请求处理器
    │   ├── file.go          # 文件操作处理
    │   └── index.go         # 首页处理
    ├── middleware/          # 中间件
    │   ├── auth.go          # 认证中间件
    │   └── cors.go          # CORS 中间件
    └── service/             # 核心服务
        └── service.go       # CDN 服务实现
```

### 核心组件

```
┌─────────────────────────────────────────────────────────────┐
│                        CDN Server                            │
├─────────────────────────────────────────────────────────────┤
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │  Gin Router │  │ FileHandler │  │    StaticServer     │  │
│  │  路由管理    │  │  文件处理    │  │    静态资源服务      │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
│                                                              │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │  AdminAuth  │  │    CORS     │  │     ConfigMgr       │  │
│  │  认证中间件  │  │  跨域处理    │  │    配置管理          │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

---

## 快速开始

### 1. 编译程序

```bash
cd services/cdn
go build -o cdn cmd/main.go
```

### 2. 准备配置文件

```bash
mkdir -p configs
cat > configs/cdn.yaml << EOF
port: 8080
host: "0.0.0.0"
storage_dir: "storage"
admin_key: "your-secure-api-key"
debug: true
EOF
```

### 3. 启动服务

```bash
./cdn
```

### 4. 访问服务

| 地址 | 说明 |
|------|------|
| http://localhost:8080/static/index.html | 管理页面 |
| http://localhost:8080/api/v1/ | API 接口 |

---

## API 接口

### 公开接口

#### 获取文件列表

```http
GET /api/v1/files
```

**响应示例：**

```json
[
  {
    "name": "game_patch_1.0.1.zip",
    "size": 1048576,
    "url": "/api/v1/download/game_patch_1.0.1.zip",
    "modified": "2024-01-15T10:30:00Z"
  },
  {
    "name": "resources.pck",
    "size": 52428800,
    "url": "/api/v1/download/resources.pck",
    "modified": "2024-01-14T08:00:00Z"
  }
]
```

#### 下载文件

```http
GET /api/v1/download/:filename
```

**响应：** 直接返回文件内容

### 需要认证的接口

> 所有需要认证的接口都需要在请求头中携带 `X-API-Key`

#### 上传文件

```http
POST /api/v1/upload
Content-Type: multipart/form-data
X-API-Key: your-api-key

file: [文件内容]
```

**响应示例：**

```json
{
  "message": "上传成功",
  "file": {
    "name": "new_patch.zip",
    "size": 2097152,
    "url": "/api/v1/download/new_patch.zip"
  }
}
```

#### 删除文件

```http
DELETE /api/v1/delete/:filename
X-API-Key: your-api-key
```

**响应示例：**

```json
{
  "message": "文件删除成功"
}
```

#### 获取存储统计

```http
GET /api/v1/stats
X-API-Key: your-api-key
```

**响应示例：**

```json
{
  "total_size": 107374182400,
  "used_size": 53687091200,
  "file_count": 156,
  "usage_percent": 50.0
}
```

### 错误响应

```json
{
  "error": "错误描述",
  "code": 400
}
```

| 错误码 | 说明 |
|--------|------|
| 400 | 请求参数错误 |
| 401 | 未授权（API Key 无效） |
| 404 | 文件不存在 |
| 413 | 文件过大 |
| 500 | 服务器内部错误 |

---

## 配置说明

### 配置文件 (`configs/cdn.yaml`)

```yaml
# 服务配置
port: 8080                    # 服务端口
host: "0.0.0.0"              # 监听地址

# 存储配置
storage_dir: "storage"        # 存储目录
max_file_size: 104857600      # 最大文件大小 (100MB)
allowed_extensions:           # 允许的文件扩展名
  - ".zip"
  - ".pck"
  - ".bytes"
  - ".json"

# 安全配置
admin_key: "your-secure-key"  # 管理员 API Key
enable_auth: true             # 启用认证

# 调试配置
debug: false                  # 调试模式

# 日志配置
log:
  level: "info"
  format: "console"
  output: "stdout"
```

### 环境变量覆盖

```bash
export CDN_PORT=8080
export CDN_ADMIN_KEY=your-secure-key
export CDN_STORAGE_DIR=/data/cdn
```

---

## 前端功能

### 管理员认证

- 支持 API Key 的保存和验证
- 本地存储认证信息
- 自动登录功能

### 文件管理

```
┌─────────────────────────────────────────────────────────────┐
│  📁 CDN 文件管理系统                              🌙 主题切换  │
├─────────────────────────────────────────────────────────────┤
│                                                              │
│  ┌─────────────────────────────────────────────────────┐    │
│  │                                                      │    │
│  │              📤 拖拽文件到这里上传                    │    │
│  │                  或点击选择文件                       │    │
│  │                                                      │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                              │
│  📊 存储统计                                                 │
│  ├── 总容量: 100 GB                                         │
│  ├── 已用: 50 GB (50%)                                      │
│  └── 文件数: 156                                            │
│                                                              │
│  📋 文件列表                                                 │
│  ┌─────────────────────────────────────────────────────┐    │
│  │ 📦 game_patch_1.0.1.zip        1 MB    ⬇️ 下载  🗑️ │    │
│  │ 📦 resources.pck               50 MB   ⬇️ 下载  🗑️ │    │
│  │ 📦 config.json                 2 KB    ⬇️ 下载  🗑️ │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                              │
└─────────────────────────────────────────────────────────────┘
```

### 功能特性

| 功能 | 说明 |
|------|------|
| 拖拽上传 | 支持文件拖拽到页面上传 |
| 多文件上传 | 支持同时选择多个文件 |
| 上传进度 | 显示上传进度条 |
| 文件预览 | 支持图片预览 |
| 文件搜索 | 快速搜索文件 |
| 排序功能 | 按名称、大小、时间排序 |
| 删除确认 | 删除前二次确认 |

### UI 特性

- **Glass UI 设计**：毛玻璃效果
- **响应式布局**：适配各种屏幕
- **流畅动画**：CSS3 过渡动画
- **Toast 提示**：操作反馈
- **加载状态**：骨架屏加载

---

## 安全特性

### API Key 认证

```go
// 中间件实现
func AdminAuth(apiKey string) gin.HandlerFunc {
    return func(c *gin.Context) {
        key := c.GetHeader("X-API-Key")
        if key != apiKey {
            c.JSON(401, gin.H{"error": "未授权"})
            c.Abort()
            return
        }
        c.Next()
    }
}
```

### 文件验证

- 文件扩展名白名单
- 文件大小限制
- 文件名合法性检查
- 防止目录遍历攻击

### CORS 配置

```go
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type, X-API-Key")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    }
}
```

---

## 部署说明

### Docker 部署

```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /build
COPY . .
RUN go build -o cdn ./services/cdn/cmd/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /build/cdn .
COPY --from=builder /build/services/cdn/cmd/static ./static
COPY --from=builder /build/services/cdn/configs ./configs
EXPOSE 8080
CMD ["./cdn"]
```

### Docker Compose

```yaml
services:
  cdn:
    build:
      context: .
      dockerfile: deployments/docker/cdn.Dockerfile
    ports:
      - "8080:8080"
    volumes:
      - ./services/cdn/configs/cdn.yaml:/app/configs/cdn.yaml
      - cdn_data:/app/storage
    environment:
      - GIN_MODE=release
    restart: unless-stopped

volumes:
  cdn_data:
```

### Nginx 反向代理

```nginx
server {
    listen 80;
    server_name cdn.example.com;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        
        # 大文件上传配置
        client_max_body_size 100M;
        proxy_read_timeout 300s;
    }
    
    # 静态资源缓存
    location /api/v1/download/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_cache_valid 200 1d;
        add_header Cache-Control "public, max-age=86400";
    }
}
```

### 生产环境检查清单

- [ ] 修改默认 API Key
- [ ] 配置 HTTPS
- [ ] 设置文件大小限制
- [ ] 配置存储空间告警
- [ ] 启用访问日志
- [ ] 配置备份策略

---

## 错误处理

### 常见错误

| 错误 | 原因 | 解决方案 |
|------|------|---------|
| 认证失败 | API Key 无效 | 检查请求头 X-API-Key |
| 文件不存在 | 路径错误或已删除 | 刷新文件列表 |
| 文件过大 | 超过大小限制 | 增加 max_file_size |
| 存储空间不足 | 磁盘已满 | 清理旧文件或扩容 |

### 日志排查

```bash
# 查看服务日志
docker-compose logs -f cdn

# 查看错误日志
grep "error" /var/log/cdn/app.log
```

---

## 性能优化

### 1. 静态资源优化

```nginx
# Gzip 压缩
gzip on;
gzip_types application/octet-stream;
gzip_min_length 1024;

# 缓存控制
add_header Cache-Control "public, max-age=604800";
```

### 2. 并发配置

```yaml
# Gin 配置
max_multipart_memory: 32 << 20  # 32MB
```

### 3. 存储优化

- 使用 SSD 存储
- 配置 CDN 加速
- 启用 HTTP/2

---

<p align="center">
  <sub>CDN Service - Lightweight Game Resource Distribution</sub>
</p>

