# Changelog

所有重要的更改都会记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
版本号遵循 [Semantic Versioning](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### Added
- 初始项目结构
- Gale 高性能网关框架
- 游戏主服务 (Game Service)
- CDN 资源分发服务
- 完整的业务模块（账号、玩家、宠物、物品、社交、世界、交易、任务）
- Prometheus + Grafana 监控系统
- Docker Compose 部署方案

---

## [1.0.0] - 2025-11-28

### Added
- 🚀 **Gale 网关框架**
  - 基于 gnet 的高性能 TCP 网关
  - 支持 254 万+ 消息/秒吞吐量
  - GZIP 压缩 + AES-256 加密
  - 令牌桶限流 + DDoS 防护
  - 心跳检测 + 自动踢出

- 🎮 **游戏业务模块**
  - Account：账号注册、登录、会话管理
  - Player：角色属性、移动、技能、称谓
  - Pet：宠物获取、属性、技能
  - Item：背包管理、物品使用
  - Social：好友、聊天、帮派
  - World：地图、NPC、场景同步
  - Trade：玩家交易、摆摊
  - Task：主线、日常、活动任务

- 📦 **CDN 服务**
  - 静态资源分发
  - 热更新补丁下载
  - Web 管理界面

- 🛠️ **工具包**
  - hashmap：无锁线程安全哈希表
  - eventbus：事件发布订阅
  - bytebufferpool：字节缓冲池
  - queue：优先级队列、环形缓冲

- 📊 **监控系统**
  - Prometheus 指标收集
  - Grafana 可视化面板
  - 结构化日志系统

- 🐳 **部署方案**
  - Docker Compose 一键部署
  - 多服务配置模板
  - 生产环境优化指南

### Changed
- N/A

### Deprecated
- N/A

### Removed
- N/A

### Fixed
- N/A

### Security
- 添加 AES-256-CBC 消息加密
- 实现 API Key 认证机制
- 添加 DDoS 防护和 IP 限流

---

## 版本规范

- **MAJOR**: 不兼容的 API 变更
- **MINOR**: 向后兼容的功能新增
- **PATCH**: 向后兼容的 Bug 修复

---

[Unreleased]: https://github.com/qq381990860/server/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/qq381990860/server/releases/tag/v1.0.0

