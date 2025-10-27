# 更新日志

本文档记录项目的所有重要变更。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)，
版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。

## [未发布]

### 计划中
- [ ] 支持更多 LLM 提供商
- [ ] 添加用户认证功能
- [ ] 实现会话管理和持久化
- [ ] 优化向量检索性能
- [ ] 添加更多 MCP 工具

## [1.0.0] - 2025-10-27

### 新增
- ✨ 实现基础的智能对话功能
- ✨ 支持流式和非流式对话模式
- ✨ 集成 MCP (Model Control Protocol) 工具调用
- ✨ 实现 RAG 知识检索增强生成
- ✨ 支持多种 LLM 提供商（OpenAI、DeepSeek、豆包等）
- ✨ React + TypeScript 前端界面
- ✨ 基于 Redis 的向量存储
- ✨ 对话历史管理
- ✨ 实时消息流式展示

### MCP 工具
- ✅ 计算器工具（calculator）
- ✅ 时间查询工具（time）
- ✅ 快快窝工具（kuaikuawo）

### API 端点
- `POST /api/chat` - 非流式对话
- `POST /api/chat/stream` - 流式对话
- `POST /api/knowledge/add` - 添加知识
- `POST /api/knowledge/search` - 搜索知识
- `DELETE /api/knowledge/:id` - 删除知识
- `GET /api/health` - 健康检查

### 文档
- 📝 完整的 README 文档
- 📝 详细的部署教程（DEPLOYMENT.md）
- 📝 贡献指南（CONTRIBUTING.md）
- 📝 环境变量配置示例（.env.example）
- 📝 MCP 工具文档

### 技术栈
- **后端**: Go 1.24, Gin, CloudWeGo Eino
- **前端**: React 18, TypeScript 5, Vite 4
- **存储**: Redis 6+
- **协议**: MCP, HTTP, SSE

### 部署支持
- ✅ 传统部署方式
- ✅ Docker 容器化部署
- ✅ Docker Compose 编排
- ✅ Kubernetes 部署配置
- ✅ Nginx 反向代理配置

## [0.9.0] - 2025-10-20 (Beta)

### 新增
- 🔨 实现基础的 Agent 框架
- 🔨 集成 OpenAI API
- 🔨 实现简单的提示词模板
- 🔨 基础的 HTTP 服务器

### 修复
- 🐛 修复配置加载问题
- 🐛 修复 Redis 连接超时

## [0.5.0] - 2025-10-10 (Alpha)

### 新增
- 🎯 项目初始化
- 🎯 基础项目结构
- 🎯 Go Modules 配置
- 🎯 基础的配置管理

---

## 版本说明

### 版本类型

- **主版本号（Major）**: 不兼容的 API 修改
- **次版本号（Minor）**: 向下兼容的功能性新增
- **修订号（Patch）**: 向下兼容的问题修正

### 变更类型

- `新增` - 新功能
- `修改` - 已有功能的变更
- `弃用` - 即将移除的功能
- `移除` - 已移除的功能
- `修复` - bug 修复
- `安全` - 安全相关的修复

---

## 迁移指南

### 从 0.9.x 升级到 1.0.0

#### 配置变更

1. **环境变量重命名**
   ```bash
   # 旧版本
   API_KEY=xxx
   
   # 新版本
   OPENAI_API_KEY=xxx
   ```

2. **新增必需配置**
   ```bash
   # 需要添加以下配置
   MCP_SERVER_PATH=/path/to/mcp/server
   MCP_ENABLED=true
   ```

#### API 变更

1. **对话接口**
   ```javascript
   // 旧版本
   POST /chat
   {
     "message": "hello"
   }
   
   // 新版本
   POST /api/chat
   {
     "question": "hello",
     "conversation_id": "optional-uuid"
   }
   ```

2. **响应格式**
   ```javascript
   // 旧版本
   {
     "response": "hello"
   }
   
   // 新版本
   {
     "code": 0,
     "message": "success",
     "data": {
       "answer": "hello",
       "conversation_id": "uuid"
     }
   }
   ```

#### 数据库迁移

如果您使用了旧版本的数据存储：

1. **备份现有数据**
   ```bash
   redis-cli --rdb backup.rdb
   ```

2. **更新键前缀**
   ```bash
   # 旧键前缀: chat:*
   # 新键前缀: rag_demo:*
   ```

3. **运行迁移脚本**（如果提供）
   ```bash
   go run scripts/migrate.go
   ```

---

## 已知问题

### v1.0.0

1. **性能相关**
   - 大量并发请求时可能出现延迟（计划在 v1.1.0 优化）
   - 向量检索在大数据集上性能待优化

2. **功能限制**
   - 暂不支持多用户会话隔离
   - 对话历史默认保留 24 小时

3. **兼容性**
   - 部分旧版本 Redis (< 6.0) 可能不支持向量操作
   - Node.js 14 及以下版本未测试

### 解决方案

1. **性能问题**
   - 建议配置 Redis 集群
   - 使用负载均衡分散请求

2. **功能限制**
   - v1.1.0 将添加用户认证
   - 可通过配置调整保留时间

---

## 路线图

### v1.1.0 (计划 2025-11)

- [ ] 用户认证和授权
- [ ] 会话持久化
- [ ] 性能优化
- [ ] 更多 MCP 工具
- [ ] 管理后台界面

### v1.2.0 (计划 2025-12)

- [ ] 多租户支持
- [ ] 高级 RAG 功能
- [ ] 自定义工具开发框架
- [ ] Prometheus 监控集成

### v2.0.0 (计划 2026-Q1)

- [ ] 分布式部署支持
- [ ] 插件系统
- [ ] GraphQL API
- [ ] WebSocket 实时通信

---

## 贡献者

感谢所有为项目做出贡献的开发者！

- [@your-name](https://github.com/your-name) - 项目创建者
- [所有贡献者](https://github.com/your-repo/graphs/contributors)

---

## 支持

- 📧 邮箱: support@example.com
- 💬 讨论区: https://github.com/your-repo/discussions
- 🐛 问题反馈: https://github.com/your-repo/issues

---

[未发布]: https://github.com/your-repo/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/your-repo/releases/tag/v1.0.0
[0.9.0]: https://github.com/your-repo/releases/tag/v0.9.0
[0.5.0]: https://github.com/your-repo/releases/tag/v0.5.0
