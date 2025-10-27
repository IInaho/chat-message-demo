# 贡献指南

感谢您对 RAG Demo 项目的关注！我们欢迎任何形式的贡献。

## 🤝 如何贡献

### 报告问题

如果您发现了 bug 或有功能建议，请：

1. 先在 [Issues](https://github.com/your-repo/issues) 中搜索是否已有相关问题
2. 如果没有，创建新 Issue 并提供以下信息：
   - 清晰的标题和描述
   - 复现步骤（针对 bug）
   - 期望行为
   - 实际行为
   - 相关截图或日志
   - 环境信息（OS、Go 版本等）

### 提交代码

1. **Fork 仓库**
   ```bash
   # 点击右上角 Fork 按钮
   ```

2. **克隆到本地**
   ```bash
   git clone https://github.com/your-username/rag_demo.git
   cd rag_demo
   ```

3. **创建分支**
   ```bash
   git checkout -b feature/your-feature-name
   # 或
   git checkout -b fix/bug-description
   ```

4. **进行修改**
   - 遵循项目代码规范
   - 添加必要的测试
   - 更新相关文档

5. **提交更改**
   ```bash
   git add .
   git commit -m "feat: add some feature"
   # 或
   git commit -m "fix: fix some bug"
   ```

6. **推送到 GitHub**
   ```bash
   git push origin feature/your-feature-name
   ```

7. **创建 Pull Request**
   - 在 GitHub 上创建 PR
   - 填写 PR 模板
   - 等待代码审查

## 📝 代码规范

### Go 代码规范

1. **格式化**
   ```bash
   # 使用 gofmt
   gofmt -w .
   
   # 或使用 goimports
   goimports -w .
   ```

2. **代码检查**
   ```bash
   # 使用 golangci-lint
   golangci-lint run
   
   # 或使用 go vet
   go vet ./...
   ```

3. **命名规范**
   - 包名：小写，简短，无下划线
   - 文件名：小写，下划线分隔
   - 接口：单方法接口以 -er 结尾
   - 常量：驼峰命名或全大写
   - 私有成员：小写开头
   - 公共成员：大写开头

4. **注释规范**
   ```go
   // Package example provides...
   package example
   
   // User 表示系统用户
   type User struct {
       // Name 用户名称
       Name string
   }
   
   // GetUser 根据 ID 获取用户信息
   // 参数：
   //   - id: 用户 ID
   // 返回：
   //   - *User: 用户对象
   //   - error: 错误信息
   func GetUser(id string) (*User, error) {
       // 实现...
   }
   ```

5. **错误处理**
   ```go
   // 好的做法
   if err != nil {
       return fmt.Errorf("failed to get user: %w", err)
   }
   
   // 避免忽略错误
   // 不好的做法
   user, _ := GetUser(id)
   ```

### TypeScript 代码规范

1. **格式化**
   ```bash
   cd web
   npm run format  # 如果配置了
   ```

2. **类型定义**
   ```typescript
   // 优先使用 interface
   interface User {
     id: string;
     name: string;
   }
   
   // 复杂类型使用 type
   type Status = 'pending' | 'success' | 'error';
   ```

3. **组件规范**
   ```typescript
   // 使用函数组件
   export const MyComponent: React.FC<Props> = ({ prop1, prop2 }) => {
     // 实现
   };
   ```

### Git Commit 规范

遵循 [Conventional Commits](https://www.conventionalcommits.org/) 规范：

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Type 类型：**
- `feat`: 新功能
- `fix`: 修复 bug
- `docs`: 文档更新
- `style`: 代码格式调整（不影响功能）
- `refactor`: 重构
- `perf`: 性能优化
- `test`: 测试相关
- `chore`: 构建/工具链相关

**示例：**
```bash
feat(agent): add new MCP tool for weather query

- Implement weather tool handler
- Add tool registration in MCP server
- Update tool documentation

Closes #123
```

## 🧪 测试要求

### 单元测试

1. **编写测试**
   ```go
   // handler_test.go
   package handler
   
   import (
       "testing"
       "github.com/stretchr/testify/assert"
   )
   
   func TestGetUser(t *testing.T) {
       // Arrange
       userID := "123"
       
       // Act
       user, err := GetUser(userID)
       
       // Assert
       assert.NoError(t, err)
       assert.NotNil(t, user)
       assert.Equal(t, userID, user.ID)
   }
   ```

2. **运行测试**
   ```bash
   # 运行所有测试
   go test ./...
   
   # 运行特定包
   go test ./internal/handler
   
   # 查看覆盖率
   go test -cover ./...
   
   # 生成覆盖率报告
   go test -coverprofile=coverage.out ./...
   go tool cover -html=coverage.out
   ```

3. **测试覆盖率要求**
   - 新功能代码覆盖率应 ≥ 80%
   - 核心业务逻辑覆盖率应 ≥ 90%

### 集成测试

```go
// integration_test.go
// +build integration

package test

import (
    "testing"
)

func TestAPIIntegration(t *testing.T) {
    // 测试完整的 API 流程
}
```

运行集成测试：
```bash
go test -tags=integration ./...
```

## 📚 文档要求

### 代码文档

1. 所有导出的类型、函数、方法必须有文档注释
2. 复杂逻辑需要内联注释说明
3. 示例代码使用 Example 测试

```go
// ExampleGetUser 演示如何使用 GetUser
func ExampleGetUser() {
    user, err := GetUser("123")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(user.Name)
    // Output: John Doe
}
```

### README 更新

如果您的改动涉及：
- 新功能
- API 变更
- 配置变更
- 依赖更新

请同步更新 README.md 和相关文档。

## 🔍 代码审查

### 审查清单

**功能性：**
- [ ] 代码实现符合需求
- [ ] 边界情况已处理
- [ ] 错误处理完善
- [ ] 性能考虑合理

**代码质量：**
- [ ] 遵循项目代码规范
- [ ] 命名清晰易懂
- [ ] 无重复代码
- [ ] 注释完整准确

**测试：**
- [ ] 包含单元测试
- [ ] 测试覆盖率达标
- [ ] 测试用例充分

**文档：**
- [ ] 代码注释完整
- [ ] README 已更新（如需要）
- [ ] CHANGELOG 已更新（如需要）

### 审查流程

1. 自动检查通过（CI/CD）
2. 至少一个维护者审查
3. 解决所有评论
4. 维护者合并

## 🎯 开发流程

### 添加新的 MCP 工具

1. **定义工具**
   
   在 `mcp/internal/tools/your_tool/` 创建 `tool.go`：
   ```go
   package yourtool
   
   import "github.com/mark3labs/mcp-go/mcp"
   
   func GetTool() mcp.Tool {
       return mcp.Tool{
           Name:        "your_tool_name",
           Description: "工具描述",
           InputSchema: mcp.ToolInputSchema{
               Type: "object",
               Properties: map[string]interface{}{
                   "param1": map[string]interface{}{
                       "type":        "string",
                       "description": "参数描述",
                   },
               },
               Required: []string{"param1"},
           },
       }
   }
   ```

2. **实现处理器**
   
   在 `mcp/internal/handlers/your_tool/` 创建 `handler.go`：
   ```go
   package yourtool
   
   import (
       "context"
       "github.com/mark3labs/mcp-go/mcp"
   )
   
   type Handler struct{}
   
   func (h *Handler) Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
       // 实现逻辑
       return &mcp.CallToolResult{
           Content: []interface{}{
               mcp.TextContent{
                   Type: "text",
                   Text: "result",
               },
           },
       }, nil
   }
   ```

3. **注册工具**
   
   在 `mcp/server.go` 中注册：
   ```go
   import yourtool "rag_demo/mcp/internal/tools/your_tool"
   
   // 在 NewMCPServer 函数中
   tools = append(tools, yourtool.GetTool())
   ```

4. **添加测试**
   
   创建 `handler_test.go`：
   ```go
   package yourtool
   
   import (
       "context"
       "testing"
   )
   
   func TestHandler_Handle(t *testing.T) {
       // 测试实现
   }
   ```

5. **更新文档**
   
   在 `mcp/docs/api.md` 中添加工具说明。

### 添加新的 API 端点

1. **定义路由**（`router/routes.go`）
2. **实现 Handler**（`internal/handler/`）
3. **实现 Service**（`internal/service/`）
4. **添加测试**
5. **更新 API 文档**

## 🏗 项目结构

```
chat_message/
├── internal/              # 内部包（不对外暴露）
│   ├── agent/            # AI Agent 逻辑
│   ├── handler/          # HTTP 处理器
│   ├── service/          # 业务服务层
│   ├── store/            # 数据存储层
│   ├── config/           # 配置管理
│   └── models/           # 数据模型
├── mcp/                  # MCP Server 实现
│   ├── internal/         # MCP 内部实现
│   │   ├── handlers/     # 工具处理器
│   │   └── tools/        # 工具定义
│   └── server.go         # MCP 服务入口
├── router/               # 路由定义
├── web/                  # 前端代码
│   └── src/
│       ├── api/          # API 调用
│       ├── components/   # React 组件
│       ├── hooks/        # 自定义 Hooks
│       └── types/        # TypeScript 类型
├── .env.example          # 环境变量示例
├── go.mod                # Go 依赖
├── main.go               # 程序入口
└── README.md             # 项目文档
```

## 📞 获取帮助

- 查看 [README.md](README.md)
- 查看 [DEPLOYMENT.md](DEPLOYMENT.md)
- 查看现有 Issues
- 加入讨论区

## ✅ 发布流程

版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)：

- 主版本号：不兼容的 API 修改
- 次版本号：向下兼容的功能性新增
- 修订号：向下兼容的问题修正

发布步骤：
1. 更新 CHANGELOG.md
2. 更新版本号
3. 创建 Git tag
4. 构建发布版本
5. 发布到 GitHub Releases

---

再次感谢您的贡献！🎉
