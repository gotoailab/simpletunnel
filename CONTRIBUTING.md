# 贡献指南

感谢您对 SimpleTunnel 项目的关注！我们欢迎任何形式的贡献。

## 如何贡献

### 报告问题

如果您发现了 bug 或有功能建议，请：

1. 检查 [Issues](../../issues) 确保问题尚未被报告
2. 创建新的 Issue，提供详细的描述：
   - Bug 报告：复现步骤、预期行为、实际行为、环境信息
   - 功能建议：清晰描述功能需求和使用场景

### 提交代码

1. **Fork 本项目**
   ```bash
   # 克隆您 fork 的仓库
   git clone https://github.com/YOUR_USERNAME/simpletunnel.git
   cd simpletunnel
   ```

2. **创建功能分支**
   ```bash
   git checkout -b feature/your-feature-name
   # 或
   git checkout -b fix/your-bug-fix
   ```

3. **编写代码**
   - 遵循 Go 语言编码规范
   - 添加必要的注释
   - 确保代码可以通过测试

4. **测试代码**
   ```bash
   # 格式化代码
   make fmt
   
   # 代码检查
   make lint
   
   # 运行测试
   make test
   
   # 编译验证
   make build
   ```

5. **提交更改**
   ```bash
   git add .
   git commit -m "feat: 添加新功能的描述"
   # 或
   git commit -m "fix: 修复某个问题的描述"
   ```

   提交信息格式建议：
   - `feat:` 新功能
   - `fix:` 修复 bug
   - `docs:` 文档更新
   - `style:` 代码格式调整
   - `refactor:` 重构
   - `test:` 测试相关
   - `chore:` 构建、依赖等

6. **推送到 GitHub**
   ```bash
   git push origin feature/your-feature-name
   ```

7. **创建 Pull Request**
   - 在 GitHub 上创建 PR
   - 清晰描述您的更改
   - 链接相关的 Issue

## 代码规范

### Go 代码风格

- 使用 `gofmt` 格式化代码
- 遵循 [Effective Go](https://golang.org/doc/effective_go) 指南
- 导出的函数和类型必须有注释
- 保持函数简洁，单一职责

### 提交信息

- 使用清晰、描述性的提交信息
- 第一行不超过 50 字符
- 如有必要，空一行后添加详细描述

## 开发环境

### 必需的工具

- Go 1.21 或更高版本
- Git
- Make

### 设置开发环境

```bash
# 克隆项目
git clone https://github.com/YOUR_USERNAME/simpletunnel.git
cd simpletunnel

# 安装依赖
go mod download

# 编译
make build

# 运行测试
make test
```

## 项目结构

```
simpletunnel/
├── cmd/
│   ├── server/          # 服务端入口
│   └── client/          # 客户端入口
├── pkg/
│   └── protocol/        # 协议定义
├── config/              # 配置文件示例
├── scripts/             # 辅助脚本
├── Makefile            # 构建脚本
├── go.mod              # Go 模块定义
└── README.md           # 项目文档
```

## 需要帮助？

如果您有任何问题，欢迎：

- 创建 [Issue](../../issues)
- 查看已有的 [Discussions](../../discussions)
- 阅读项目文档

再次感谢您的贡献！

