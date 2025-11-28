# 贡献指南

感谢你对 MHXY Game Server 项目的关注！我们欢迎各种形式的贡献。

## 📋 目录

- [行为准则](#行为准则)
- [如何贡献](#如何贡献)
- [开发流程](#开发流程)
- [提交规范](#提交规范)
- [代码规范](#代码规范)
- [问题反馈](#问题反馈)

---

## 行为准则

请在参与项目时保持友善和尊重。我们致力于为所有人提供一个无骚扰的开源体验。

---

## 如何贡献

### 🐛 报告 Bug

1. 在 [Issues](https://github.com/qq381990860/server/issues) 中搜索是否已存在相同问题
2. 如果没有，创建新 Issue 并包含：
   - 清晰的问题描述
   - 复现步骤
   - 预期行为 vs 实际行为
   - 环境信息（Go 版本、操作系统等）
   - 相关日志或截图

### 💡 提出新功能

1. 在 [Issues](https://github.com/qq381990860/server/issues) 中创建 Feature Request
2. 描述功能的使用场景和价值
3. 如果可能，提供实现思路

### 🔧 提交代码

1. Fork 本仓库
2. 创建功能分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'feat: add amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

---

## 开发流程

### 环境准备

```bash
# 1. 克隆仓库
git clone https://github.com/qq381990860/server.git
cd server

# 2. 安装依赖
go mod download

# 3. 生成 protobuf 代码
make proto

# 4. 运行测试
go test ./...

# 5. 启动服务
cd services/game && go run cmd/main.go
```

### 分支命名

- `main` - 主分支，稳定版本
- `develop` - 开发分支
- `feature/*` - 新功能分支
- `bugfix/*` - Bug 修复分支
- `hotfix/*` - 紧急修复分支

---

## 提交规范

我们使用 [Conventional Commits](https://www.conventionalcommits.org/) 规范：

```
<type>(<scope>): <description>

[optional body]

[optional footer]
```

### Type 类型

| 类型 | 说明 |
|------|------|
| `feat` | 新功能 |
| `fix` | Bug 修复 |
| `docs` | 文档更新 |
| `style` | 代码格式（不影响功能） |
| `refactor` | 重构（非新功能、非修复） |
| `perf` | 性能优化 |
| `test` | 测试相关 |
| `chore` | 构建/工具链相关 |

### 示例

```bash
feat(player): add skill system
fix(network): resolve connection timeout issue
docs(readme): update installation guide
refactor(codec): optimize message encoding
perf(hashmap): improve read performance
```

---

## 代码规范

### Go 代码规范

1. **格式化**：使用 `gofmt` 或 `goimports`
2. **命名**：遵循 Go 命名规范
   - 包名：小写单词
   - 导出变量/函数：首字母大写
   - 私有变量/函数：首字母小写
3. **注释**：导出的函数/类型必须有注释
4. **错误处理**：不要忽略错误

```go
// ✅ Good
func ProcessMessage(msg *Message) error {
    if msg == nil {
        return errors.New("message is nil")
    }
    // ...
    return nil
}

// ❌ Bad
func ProcessMessage(msg *Message) {
    // 忽略 nil 检查
    // 没有错误返回
}
```

### 项目结构

```
modules/
└── {module_name}/
    ├── config/         # 模块配置
    ├── handler/        # 消息处理器
    ├── service/        # 业务逻辑
    └── model/          # 数据模型
```

### 测试要求

- 新功能需要添加单元测试
- Bug 修复需要添加回归测试
- 测试覆盖率不低于 60%

```bash
# 运行测试
go test ./...

# 查看覆盖率
go test -cover ./...
```

---

## 问题反馈

- **Bug 报告**：[Issues](https://github.com/qq381990860/server/issues)
- **功能建议**：[Discussions](https://github.com/qq381990860/server/discussions)
- **安全问题**：请发送邮件至 381990860@qq.com
- **QQ 交流**：381990860
- **QQ 群**：519637402 (欢迎加入交流讨论)

---

## 🙏 致谢

感谢所有贡献者的付出！

---

<p align="center">
  <sub>Happy Coding! 🎮</sub>
</p>

