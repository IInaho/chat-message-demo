# 快速开始指南

本指南帮助您在 5 分钟内启动并运行 RAG Demo 项目。

## 🎯 前置要求

确保您的系统已安装：

- ✅ Go 1.24+（[下载地址](https://golang.org/dl/)）
- ✅ Node.js 16+（[下载地址](https://nodejs.org/)）
- ✅ Redis 6+
- ✅ Git

检查安装：
```bash
go version    # 应输出 go version go1.24.x
node -v       # 应输出 v16.x.x 或更高
redis-cli -v  # 应输出 redis-cli 6.x.x 或更高
```

## 🚀 5 分钟快速启动

### 第 1 步：克隆项目

```bash
git clone <repository-url>
cd chat_message
```

### 第 2 步：配置环境变量

```bash
# 复制环境变量示例文件
cp .env.example .env

# 编辑 .env 文件，至少配置以下项：
# OPENAI_API_KEY=你的API密钥
# REDIS_PASSWORD=你的Redis密码（如果有）
```

**最小配置示例：**
```bash
# OpenAI 配置
OPENAI_API_KEY=sk-your-api-key-here
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_MODEL=gpt-3.5-turbo

# MCP 配置（如果不使用可设为 false）
MCP_ENABLED=false

# 服务器配置
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Redis 配置
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
```

### 第 3 步：启动 Redis

**选项 A：使用 Docker（推荐）**
```bash
docker run -d --name redis -p 6379:6379 redis:latest
```

**选项 B：使用系统服务**
```bash
# Ubuntu/Debian
sudo systemctl start redis

# macOS
brew services start redis
```

验证 Redis 运行：
```bash
redis-cli ping
# 应输出: PONG
```

### 第 4 步：启动后端

```bash
# 安装 Go 依赖
go mod download

# 运行后端服务
go run main.go
```

看到以下输出表示成功：
```
Starting RAG Demo System...
Server running on http://localhost:8080
```

### 第 5 步：启动前端

**打开新终端窗口：**

```bash
# 进入前端目录
cd web

# 安装 npm 依赖
npm install

# 启动开发服务器
npm run dev
```

看到以下输出表示成功：
```
  VITE v4.4.5  ready in 500 ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: use --host to expose
```

### 第 6 步：访问应用

在浏览器中打开：**http://localhost:5173**

🎉 恭喜！您已成功启动应用！

## 💬 第一次对话

1. 在浏览器中打开 http://localhost:5173
2. 在输入框中输入：`你好，介绍一下你自己`
3. 点击发送或按回车
4. 等待 AI 响应

## 🧪 测试 API

### 健康检查

```bash
curl http://localhost:8080/api/health
```

期望输出：
```json
{
  "status": "ok",
  "timestamp": "2025-10-27T10:00:00Z"
}
```

### 发送对话请求

```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d '{
    "question": "什么是 MCP？",
    "stream": false
  }'
```

### 测试流式响应

```bash
curl -X POST http://localhost:8080/api/chat/stream \
  -H "Content-Type: application/json" \
  -d '{
    "question": "请详细介绍一下 Go 语言的特点",
    "stream": true
  }'
```

## 🔧 常见启动问题

### 问题 1：Redis 连接失败

**错误信息：**
```
Failed to connect to Redis: dial tcp 127.0.0.1:6379: connect: connection refused
```

**解决方案：**
```bash
# 检查 Redis 是否运行
redis-cli ping

# 如果没有运行，启动 Redis
docker start redis  # 如果使用 Docker
# 或
sudo systemctl start redis  # 如果使用系统服务
```

### 问题 2：端口被占用

**错误信息：**
```
bind: address already in use
```

**解决方案：**
```bash
# 查找占用端口的进程
lsof -i :8080  # 后端端口
lsof -i :5173  # 前端端口

# 杀死占用端口的进程
kill -9 <PID>

# 或者修改 .env 文件中的端口配置
SERVER_PORT=8081
```

### 问题 3：API Key 无效

**错误信息：**
```
Invalid API key provided
```

**解决方案：**
1. 检查 `.env` 文件中的 `OPENAI_API_KEY` 是否正确
2. 确认 API Key 有效且有足够余额
3. 检查 `OPENAI_BASE_URL` 是否与 API Key 匹配

### 问题 4：前端无法连接后端

**症状：** 前端显示网络错误

**解决方案：**
```bash
# 1. 检查后端是否运行
curl http://localhost:8080/api/health

# 2. 检查前端 API 配置
# 编辑 web/src/api/config.ts，确保 baseURL 正确：
export const API_BASE_URL = 'http://localhost:8080';

# 3. 重启前端开发服务器
cd web
npm run dev
```

### 问题 5：Go 依赖下载失败

**错误信息：**
```
go: module lookup disabled by GOPROXY=off
```

**解决方案：**
```bash
# 设置 Go 代理（国内用户）
go env -w GOPROXY=https://goproxy.cn,direct

# 清理缓存并重新下载
go clean -modcache
go mod download
```

## 📋 快速验证清单

启动完成后，请验证以下内容：

- [ ] 后端服务运行在 http://localhost:8080
- [ ] 前端服务运行在 http://localhost:5173
- [ ] Redis 服务正常运行
- [ ] 健康检查接口返回正常
- [ ] 可以在浏览器中访问前端界面
- [ ] 可以成功发送对话并收到响应

## 🎓 下一步

现在您已经成功运行了项目，可以：

1. **了解更多功能**
   - 阅读 [README.md](README.md) 了解完整功能
   - 查看 [API 文档](mcp/docs/api.md)

2. **启用 MCP 工具**
   - 编辑 `.env`，设置 `MCP_ENABLED=true`
   - 配置 `MCP_SERVER_PATH`
   - 重启后端服务

3. **测试知识库功能**
   ```bash
   # 添加知识
   curl -X POST http://localhost:8080/api/knowledge/add \
     -H "Content-Type: application/json" \
     -d '{
       "content": "RAG 是检索增强生成技术",
       "metadata": {"source": "test"}
     }'
   
   # 搜索知识
   curl -X POST http://localhost:8080/api/knowledge/search \
     -H "Content-Type: application/json" \
     -d '{
       "query": "什么是 RAG",
       "top_k": 5
     }'
   ```

4. **部署到生产环境**
   - 阅读 [DEPLOYMENT.md](DEPLOYMENT.md)
   - 配置生产环境变量
   - 使用 Docker 或 K8s 部署

5. **参与贡献**
   - 阅读 [CONTRIBUTING.md](CONTRIBUTING.md)
   - 提交 Issue 或 Pull Request

## 🆘 获取帮助

如果遇到问题：

1. 查看 [常见问题](README.md#常见问题)
2. 搜索 [已有 Issues](https://github.com/your-repo/issues)
3. 创建新 Issue
4. 加入讨论区

## 📚 相关资源

- [完整 README](README.md)
- [部署教程](DEPLOYMENT.md)
- [贡献指南](CONTRIBUTING.md)
- [更新日志](CHANGELOG.md)
- [MCP 文档](mcp/docs/)

---

祝您使用愉快！🚀
