# 故障排查指南

本文档提供常见问题的诊断和解决方案。

## 📋 目录

- [快速诊断](#快速诊断)
- [启动问题](#启动问题)
- [连接问题](#连接问题)
- [功能问题](#功能问题)
- [性能问题](#性能问题)
- [日志分析](#日志分析)

## 🔍 快速诊断

### 诊断清单

运行以下命令快速检查系统状态：

```bash
# 1. 检查后端服务
curl http://localhost:8080/api/health

# 2. 检查 Redis 连接
redis-cli ping

# 3. 检查端口占用
netstat -tuln | grep -E ':(8080|6379|5173)'

# 4. 检查进程
ps aux | grep -E '(rag_demo|redis|node)'

# 5. 查看最近日志
tail -n 50 /var/log/syslog | grep rag_demo
```

### 系统状态检查脚本

创建 `scripts/check-health.sh`：

```bash
#!/bin/bash

echo "=== RAG Demo 健康检查 ==="
echo ""

# 检查 Redis
echo "1. 检查 Redis..."
if redis-cli ping > /dev/null 2>&1; then
    echo "   ✓ Redis 运行正常"
else
    echo "   ✗ Redis 未运行或无法连接"
fi

# 检查后端
echo "2. 检查后端服务..."
if curl -f http://localhost:8080/api/health > /dev/null 2>&1; then
    echo "   ✓ 后端服务正常"
else
    echo "   ✗ 后端服务异常"
fi

# 检查前端
echo "3. 检查前端服务..."
if curl -f http://localhost:5173 > /dev/null 2>&1; then
    echo "   ✓ 前端服务正常"
else
    echo "   ✗ 前端服务异常"
fi

echo ""
echo "=== 检查完成 ==="
```

## 🚫 启动问题

### 问题 1: Redis 连接失败

**症状：**
```
ERROR Failed to connect to Redis: dial tcp 127.0.0.1:6379: connect: connection refused
```

**诊断步骤：**

1. **检查 Redis 是否运行**
   ```bash
   # 方法 1: 直接 ping
   redis-cli ping
   
   # 方法 2: 检查进程
   ps aux | grep redis
   
   # 方法 3: 检查端口
   netstat -tuln | grep 6379
   ```

2. **检查 Redis 配置**
   ```bash
   # 查看 Redis 配置
   redis-cli CONFIG GET bind
   redis-cli CONFIG GET port
   ```

**解决方案：**

```bash
# 方案 1: 启动 Redis (Docker)
docker run -d --name redis -p 6379:6379 redis:latest

# 方案 2: 启动 Redis (系统服务)
sudo systemctl start redis
sudo systemctl enable redis

# 方案 3: 检查防火墙
sudo ufw allow 6379/tcp

# 方案 4: 修改 Redis 绑定地址
# 编辑 /etc/redis/redis.conf
# 将 bind 127.0.0.1 改为 bind 0.0.0.0
sudo systemctl restart redis
```

### 问题 2: 端口被占用

**症状：**
```
bind: address already in use
```

**诊断步骤：**

```bash
# 查找占用端口的进程
lsof -i :8080
# 或
netstat -tuln | grep 8080
```

**解决方案：**

```bash
# 方案 1: 杀死占用端口的进程
kill -9 <PID>

# 方案 2: 修改服务端口
# 编辑 .env 文件
SERVER_PORT=8081

# 方案 3: 使用其他端口启动
SERVER_PORT=8081 go run main.go
```

### 问题 3: Go 依赖下载失败

**症状：**
```
go: module lookup disabled by GOPROXY=off
```

**解决方案：**

```bash
# 设置 Go 代理
go env -w GOPROXY=https://goproxy.cn,direct

# 设置私有仓库（如果需要）
go env -w GOPRIVATE=github.com/your-org/*

# 清理缓存并重新下载
go clean -modcache
go mod download
```

### 问题 4: 环境变量未加载

**症状：**
```
Warning: Error loading .env file
```

**诊断步骤：**

```bash
# 检查 .env 文件是否存在
ls -la .env

# 检查文件权限
ls -l .env

# 检查文件内容
cat .env
```

**解决方案：**

```bash
# 创建 .env 文件
cp .env.example .env

# 设置正确权限
chmod 644 .env

# 验证格式（不应有多余空格）
# 正确: KEY=value
# 错误: KEY = value
```

## 🔌 连接问题

### 问题 5: 前端无法连接后端

**症状：**
- 前端显示网络错误
- API 请求失败

**诊断步骤：**

1. **检查后端是否运行**
   ```bash
   curl http://localhost:8080/api/health
   ```

2. **检查 CORS 配置**
   ```bash
   curl -H "Origin: http://localhost:5173" \
        -H "Access-Control-Request-Method: POST" \
        -X OPTIONS http://localhost:8080/api/chat
   ```

3. **检查前端 API 配置**
   ```typescript
   // web/src/api/config.ts
   console.log('API Base URL:', API_BASE_URL);
   ```

**解决方案：**

```typescript
// 1. 检查并更新前端 API 配置
// web/src/api/config.ts
export const API_BASE_URL = process.env.VITE_API_BASE_URL || 'http://localhost:8080';

// 2. 确保后端 CORS 配置正确
// internal/app/app.go
router.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"http://localhost:5173"},
    AllowMethods:     []string{"GET", "POST", "DELETE", "OPTIONS"},
    AllowHeaders:     []string{"Origin", "Content-Type"},
    AllowCredentials: true,
}))
```

### 问题 6: SSE 流式响应中断

**症状：**
- 流式响应突然停止
- 只收到部分消息

**诊断步骤：**

```bash
# 测试 SSE 连接
curl -N -H "Accept: text/event-stream" \
  -X POST http://localhost:8080/api/chat/stream \
  -H "Content-Type: application/json" \
  -d '{"question":"测试","stream":true}'
```

**解决方案：**

1. **检查 Nginx 配置**（如果使用）
   ```nginx
   location /api/chat/stream {
       proxy_pass http://localhost:8080;
       proxy_buffering off;
       proxy_cache off;
       proxy_read_timeout 3600s;
   }
   ```

2. **增加超时时间**
   ```bash
   # .env
   LLM_TIMEOUT=60
   ```

## ⚙️ 功能问题

### 问题 7: LLM 调用失败

**症状：**
```
ERROR Failed to call LLM: invalid API key
```

**诊断步骤：**

```bash
# 1. 检查 API Key
echo $OPENAI_API_KEY

# 2. 测试 API Key
curl https://api.openai.com/v1/models \
  -H "Authorization: Bearer $OPENAI_API_KEY"

# 3. 检查余额（OpenAI）
# 访问 https://platform.openai.com/account/usage
```

**解决方案：**

```bash
# 1. 更新 API Key
# 编辑 .env 文件
OPENAI_API_KEY=sk-your-new-api-key

# 2. 切换到其他提供商
# DeepSeek
OPENAI_API_KEY=sk-your-deepseek-key
OPENAI_BASE_URL=https://api.deepseek.com
OPENAI_MODEL=deepseek-chat

# 3. 重启服务
systemctl restart rag_demo
```

### 问题 8: MCP 工具调用失败

**症状：**
```
ERROR Failed to call MCP tool: tool not found
```

**诊断步骤：**

```bash
# 1. 检查 MCP 配置
cat .env | grep MCP

# 2. 检查 MCP Server 路径
ls -la $MCP_SERVER_PATH

# 3. 检查 MCP Server 权限
file $MCP_SERVER_PATH
```

**解决方案：**

```bash
# 1. 确认 MCP 已启用
# .env
MCP_ENABLED=true

# 2. 设置正确路径
MCP_SERVER_PATH=/absolute/path/to/mcp/server

# 3. 赋予执行权限
chmod +x $MCP_SERVER_PATH

# 4. 测试 MCP Server
$MCP_SERVER_PATH --help
```

### 问题 9: 知识检索结果不准确

**症状：**
- 搜索不到相关知识
- 返回结果不相关

**诊断步骤：**

```bash
# 1. 检查知识库数据
redis-cli KEYS "rag_demo:knowledge:*"

# 2. 查看具体数据
redis-cli HGETALL "rag_demo:knowledge:some-id"

# 3. 检查向量维度
redis-cli HGET "rag_demo:knowledge:some-id" embedding | wc -c
```

**解决方案：**

1. **调整检索参数**
   ```go
   // 增加 top_k
   topK := 10  // 原来可能是 5
   ```

2. **优化文档分块**
   ```go
   // 减小块大小
   chunkSize := 500  // 原来可能是 1000
   ```

3. **重建索引**
   ```bash
   # 清空现有数据
   redis-cli FLUSHDB
   
   # 重新导入
   curl -X POST http://localhost:8080/api/knowledge/rebuild
   ```

## 📈 性能问题

### 问题 10: 响应速度慢

**症状：**
- API 响应时间 > 3s
- 页面加载缓慢

**诊断步骤：**

```bash
# 1. 测量响应时间
time curl http://localhost:8080/api/chat \
  -X POST -H "Content-Type: application/json" \
  -d '{"question":"hello"}'

# 2. 检查系统资源
top
htop

# 3. 检查 Redis 性能
redis-cli --latency
redis-cli --stat
```

**解决方案：**

1. **优化 Redis**
   ```bash
   # redis.conf
   maxmemory 2gb
   maxmemory-policy allkeys-lru
   ```

2. **启用缓存**
   ```go
   // 缓存对话历史
   cache.Set(conversationID, messages, 1*time.Hour)
   ```

3. **增加资源**
   - 升级服务器配置
   - 使用 Redis 集群

### 问题 11: 内存占用过高

**症状：**
```
OOM killer: out of memory
```

**诊断步骤：**

```bash
# 1. 检查内存使用
free -h

# 2. 检查进程内存
ps aux --sort=-%mem | head

# 3. Go 性能分析
go tool pprof http://localhost:8080/debug/pprof/heap
```

**解决方案：**

1. **限制 Goroutine 数量**
   ```go
   semaphore := make(chan struct{}, 100)
   ```

2. **清理过期数据**
   ```bash
   # 定期清理 Redis
   redis-cli --scan --pattern "rag_demo:*" | xargs redis-cli DEL
   ```

3. **启用垃圾回收**
   ```bash
   # 设置 GOGC
   export GOGC=50
   ```

## 📝 日志分析

### 查看日志

```bash
# systemd 服务日志
journalctl -u rag_demo -f

# 按时间过滤
journalctl -u rag_demo --since "1 hour ago"

# 按级别过滤
journalctl -u rag_demo -p err

# Docker 日志
docker logs -f rag_demo_backend

# 文件日志
tail -f /var/log/rag_demo/app.log
```

### 常见错误日志

#### 1. Panic 错误

```
panic: runtime error: invalid memory address
```

**处理方法：**
- 检查空指针
- 查看堆栈跟踪
- 添加防御性代码

#### 2. 超时错误

```
context deadline exceeded
```

**处理方法：**
- 增加超时时间
- 优化处理逻辑
- 异步处理长任务

#### 3. 连接池耗尽

```
connection pool exhausted
```

**处理方法：**
- 增加连接池大小
- 检查连接泄漏
- 优化连接使用

## 🛠 调试技巧

### 1. 启用调试模式

```bash
# .env
GIN_MODE=debug
LOG_LEVEL=debug

# 或临时启用
GIN_MODE=debug go run main.go
```

### 2. 使用 pprof

```bash
# 启动 pprof
import _ "net/http/pprof"

# 访问性能分析
go tool pprof http://localhost:8080/debug/pprof/profile
```

### 3. 添加跟踪日志

```go
log.Printf("[DEBUG] Processing request: %+v", request)
```

## 📞 获取帮助

如果以上方法都无法解决问题：

1. **收集信息**
   - 错误日志
   - 系统环境
   - 复现步骤

2. **提交 Issue**
   - 访问 GitHub Issues
   - 使用 Issue 模板
   - 提供详细信息

3. **社区支持**
   - 讨论区
   - Stack Overflow
   - Discord/Slack

## 📋 检查清单模板

```markdown
### 环境信息
- OS: 
- Go 版本:
- Node 版本:
- Redis 版本:

### 问题描述


### 复现步骤
1.
2.
3.

### 期望行为


### 实际行为


### 日志输出


### 已尝试的解决方法

```

---

持续更新中，欢迎贡献新的故障排查案例！
