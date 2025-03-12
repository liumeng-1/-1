# CDN 文件管理系统

## 1. 系统概述

CDN文件管理系统是一个基于Go语言开发的轻量级文件存储和管理服务。系统提供了文件上传、下载、删除等基本功能,并具有美观的Glass UI设计风格的Web管理界面。

### 1.1 主要特性

- 文件管理:支持文件上传、下载、删除和列表查看
- 安全认证:基于API Key的管理员认证机制
- 存储统计:实时显示存储空间使用情况
- 美观界面:采用Glass UI设计风格,支持深色/浅色主题
- 拖拽上传:支持文件拖拽和多文件批量上传
- 跨域支持:内置CORS跨域支持
- 错误处理:完善的错误处理和用户提示

## 2. 系统架构

### 2.1 目录结构

```
services/cdn/
├── cmd/
│   ├── main.go           # 程序入口
│   └── static/          # 静态资源文件
│       ├── index.html    # 前端页面
│       ├── index.css     # 样式文件
│       └── index.js      # 前端逻辑
├── configs/
│   └── cdn.yaml         # 配置文件
└── internal/
    ├── config/          # 配置管理
    ├── handler/         # 请求处理器
    ├── middleware/      # 中间件
    └── service/         # 核心服务
```

### 2.2 核心组件

- **CDNServer**: 核心服务器组件,负责路由注册和服务启动
- **FileHandler**: 文件处理器,实现文件相关的业务逻辑
- **AdminAuth**: 管理员认证中间件
- **CORS**: 跨域支持中间件

## 3. API接口

### 3.1 公开接口

- **GET /api/v1/files** - 获取文件列表
  ```
  Response: [
    {
      "name": "文件名",
      "size": 文件大小,
      "url": "下载地址"
    }
  ]
  ```

- **GET /api/v1/download/:filename** - 下载文件
  ```
  直接返回文件内容
  ```

### 3.2 需要认证的接口

所有需要认证的接口都需要在请求头中携带 X-API-Key

- **POST /api/v1/upload** - 上传文件
  ```
  Request: multipart/form-data
  - file: 文件内容
  
  Response:
  {
    "message": "上传成功",
    "file": {
      "name": "文件名",
      "size": 文件大小,
      "url": "下载地址"
    }
  }
  ```

- **DELETE /api/v1/delete/:filename** - 删除文件
  ```
  Response:
  {
    "message": "文件删除成功"
  }
  ```

## 4. 配置说明

配置文件位于 `configs/cdn.yaml`:

```yaml
port: 8080            # 服务端口
host: "0.0.0.0"      # 服务地址
storage_dir: "storage" # 存储目录
admin_key: "密钥"     # 管理员密钥
debug: true          # 调试模式
```

## 5. 部署说明

### 5.1 环境要求

- Go 1.23.6+
- 支持现代浏览器

### 5.2 启动步骤

1. 编译程序:
```bash
cd services/cdn
go build -o cdn cmd/main.go
```

2. 准备配置文件:
```bash
mkdir -p configs
# 编辑 configs/cdn.yaml
```

3. 启动服务:
```bash
./cdn
```

服务启动后可通过以下地址访问:
- 管理页面: http://localhost:8080/static/index.html
- API接口: http://localhost:8080/api/v1/

## 6. 前端功能

### 6.1 管理员认证
- 支持API Key的保存和验证
- 本地存储认证信息

### 6.2 文件管理
- 拖拽上传支持
- 多文件批量上传
- 文件预览
- 文件删除确认
- 文件大小格式化显示

### 6.3 数据统计
- 存储空间使用率
- 总容量显示
- 已用空间统计
- 文件数量统计

### 6.4 UI特性
- Glass UI 设计风格
- 响应式布局
- 动画效果
- Toast 消息提示
- 加载状态展示

## 7. 安全特性

- API Key 认证
- 文件操作权限控制
- 上传文件验证
- 错误信息处理
- CORS 安全配置

## 8. 错误处理

系统实现了完善的错误处理机制:

- 文件不存在
- 权限不足
- 认证失败
- 存储空间不足
- 文件已存在
- API调用错误

## 9. 性能优化

- 并发上传支持
- 静态资源优化
- 防抖处理
- 异步加载
- 缓存机制 