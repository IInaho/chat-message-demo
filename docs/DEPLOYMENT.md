# 部署教程

本文档提供了 RAG Demo 项目的详细部署指南，包括多种部署方式。

## 📋 目录

- [系统要求](#系统要求)
- [传统部署](#传统部署)
- [Docker 部署](#docker-部署)
- [Kubernetes 部署](#kubernetes-部署)
- [生产环境优化](#生产环境优化)
- [监控和日志](#监控和日志)
- [备份和恢复](#备份和恢复)

## 💻 系统要求

### 最低配置
- CPU: 2 核
- 内存: 4GB
- 硬盘: 20GB
- 操作系统: Linux (Ubuntu 20.04+, CentOS 7+)

### 推荐配置
- CPU: 4 核
- 内存: 8GB
- 硬盘: 50GB SSD
- 操作系统: Linux (Ubuntu 22.04, CentOS 8+)

### 软件依赖
- Go 1.24+
- Node.js 16+
- Redis 6+
- Nginx (可选，用于反向代理)

## 🔨 传统部署

### 1. 系统准备

#### 1.1 安装 Go

```bash
# 下载 Go 1.24
wget https://golang.org/dl/go1.24.linux-amd64.tar.gz

# 解压
sudo tar -C /usr/local -xzf go1.24.linux-amd64.tar.gz

# 设置环境变量
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
echo 'export GOPATH=$HOME/go' >> ~/.bashrc
source ~/.bashrc

# 验证安装
go version
```

#### 1.2 安装 Node.js

```bash
# 使用 NodeSource 仓库
curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
sudo apt-get install -y nodejs

# 验证安装
node --version
npm --version
```

#### 1.3 安装 Redis

```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install redis-server

# CentOS/RHEL
sudo yum install redis

# 启动 Redis
sudo systemctl start redis
sudo systemctl enable redis

# 设置密码
sudo redis-cli
> CONFIG SET requirepass "your-strong-password"
> AUTH your-strong-password
> CONFIG REWRITE
> exit
```

#### 1.4 安装 Nginx（可选）

```bash
# Ubuntu/Debian
sudo apt-get install nginx

# CentOS/RHEL
sudo yum install nginx

# 启动 Nginx
sudo systemctl start nginx
sudo systemctl enable nginx
```

### 2. 部署后端

#### 2.1 创建部署目录

```bash
sudo mkdir -p /opt/rag_demo
sudo chown -R $USER:$USER /opt/rag_demo
cd /opt/rag_demo
```

#### 2.2 克隆代码

```bash
git clone <repository-url> .
```

#### 2.3 配置环境变量

```bash
cp .env.example .env
nano .env
```

编辑 `.env` 文件，填入生产环境配置：

```bash
# OpenAI 配置
OPENAI_API_KEY=your-production-api-key
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_MODEL=gpt-4

# MCP 配置
MCP_SERVER_PATH=/opt/rag_demo/mcp/server
MCP_TIMEOUT=30
MCP_ENABLED=true

# 服务器配置
SERVER_PORT=8080
SERVER_HOST=127.0.0.1  # 仅监听本地，通过 Nginx 代理

# Redis 配置
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=your-strong-password
REDIS_DB=0
REDIS_KEY_PREFIX=rag_demo_prod
```

#### 2.4 编译后端

```bash
# 安装依赖
go mod download

# 编译（启用优化）
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo \
  -ldflags='-s -w -extldflags "-static"' \
  -o rag_demo main.go

# 赋予执行权限
chmod +x rag_demo
```

#### 2.5 创建 systemd 服务

```bash
sudo nano /etc/systemd/system/rag_demo.service
```

添加以下内容：

```ini
[Unit]
Description=RAG Demo Backend Service
Documentation=https://github.com/your-repo/rag_demo
After=network.target redis.service
Wants=redis.service

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory=/opt/rag_demo
ExecStart=/opt/rag_demo/rag_demo
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal
SyslogIdentifier=rag_demo

# 环境变量
Environment="GIN_MODE=release"
Environment="TZ=Asia/Shanghai"

# 安全设置
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/rag_demo

# 资源限制
LimitNOFILE=65535
LimitNPROC=4096

[Install]
WantedBy=multi-user.target
```

#### 2.6 启动服务

```bash
# 重载 systemd
sudo systemctl daemon-reload

# 启动服务
sudo systemctl start rag_demo

# 设置开机自启
sudo systemctl enable rag_demo

# 查看状态
sudo systemctl status rag_demo

# 查看日志
sudo journalctl -u rag_demo -f
```

### 3. 部署前端

#### 3.1 构建前端

```bash
cd /opt/rag_demo/web

# 安装依赖
npm ci --production=false

# 构建生产版本
npm run build
```

#### 3.2 部署到 Nginx

```bash
# 创建网站目录
sudo mkdir -p /var/www/rag_demo

# 复制构建产物
sudo cp -r dist/* /var/www/rag_demo/

# 设置权限
sudo chown -R www-data:www-data /var/www/rag_demo
```

#### 3.3 配置 Nginx

```bash
sudo nano /etc/nginx/sites-available/rag_demo
```

添加以下配置：

```nginx
# HTTP 服务器（重定向到 HTTPS）
server {
    listen 80;
    server_name your-domain.com;
    
    # Let's Encrypt 验证
    location /.well-known/acme-challenge/ {
        root /var/www/letsencrypt;
    }
    
    # 重定向到 HTTPS
    location / {
        return 301 https://$server_name$request_uri;
    }
}

# HTTPS 服务器
server {
    listen 443 ssl http2;
    server_name your-domain.com;
    
    # SSL 证书配置
    ssl_certificate /etc/letsencrypt/live/your-domain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/your-domain.com/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;
    
    # 前端静态文件
    location / {
        root /var/www/rag_demo;
        index index.html;
        try_files $uri $uri/ /index.html;
        
        # 缓存设置
        expires 1h;
        add_header Cache-Control "public, must-revalidate";
    }
    
    # API 代理
    location /api {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_cache_bypass $http_upgrade;
        
        # 超时设置
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
    }
    
    # SSE 流式接口
    location /api/chat/stream {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Connection '';
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        
        # SSE 必需配置
        proxy_buffering off;
        proxy_cache off;
        chunked_transfer_encoding off;
        proxy_read_timeout 3600s;
    }
    
    # 静态资源缓存
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
        root /var/www/rag_demo;
        expires 30d;
        add_header Cache-Control "public, immutable";
    }
    
    # 安全头
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    
    # Gzip 压缩
    gzip on;
    gzip_vary on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;
}
```

#### 3.4 启用站点

```bash
# 创建软链接
sudo ln -s /etc/nginx/sites-available/rag_demo /etc/nginx/sites-enabled/

# 测试配置
sudo nginx -t

# 重载 Nginx
sudo systemctl reload nginx
```

#### 3.5 配置 SSL 证书（使用 Let's Encrypt）

```bash
# 安装 Certbot
sudo apt-get install certbot python3-certbot-nginx

# 获取证书
sudo certbot --nginx -d your-domain.com

# 自动续期
sudo certbot renew --dry-run
```

## 🐳 Docker 部署

### 1. 创建 Dockerfile

在项目根目录创建 `Dockerfile`：

```dockerfile
# 第一阶段：构建后端
FROM golang:1.24-alpine AS backend-builder

WORKDIR /app

# 安装编译依赖
RUN apk add --no-cache git ca-certificates tzdata

# 复制依赖文件
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 编译
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo \
    -ldflags='-s -w -extldflags "-static"' \
    -o rag_demo main.go

# 第二阶段：运行环境
FROM alpine:latest

# 安装运行时依赖
RUN apk --no-cache add ca-certificates tzdata

# 设置时区
ENV TZ=Asia/Shanghai

WORKDIR /root/

# 从构建阶段复制文件
COPY --from=backend-builder /app/rag_demo .
COPY --from=backend-builder /app/mcp ./mcp

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/api/health || exit 1

# 启动命令
CMD ["./rag_demo"]
```

### 2. 创建前端 Dockerfile

在 `web` 目录创建 `Dockerfile`：

```dockerfile
# 构建阶段
FROM node:18-alpine AS builder

WORKDIR /app

COPY package*.json ./
RUN npm ci

COPY . .
RUN npm run build

# 生产阶段
FROM nginx:alpine

# 复制构建产物
COPY --from=builder /app/dist /usr/share/nginx/html

# 复制 Nginx 配置
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
```

创建 `web/nginx.conf`：

```nginx
server {
    listen 80;
    server_name localhost;
    
    root /usr/share/nginx/html;
    index index.html;
    
    location / {
        try_files $uri $uri/ /index.html;
    }
    
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
        expires 30d;
        add_header Cache-Control "public, immutable";
    }
    
    gzip on;
    gzip_types text/plain text/css application/json application/javascript text/xml application/xml;
}
```

### 3. 创建 docker-compose.yml

```yaml
version: '3.8'

services:
  redis:
    image: redis:7-alpine
    container_name: rag_demo_redis
    command: redis-server --requirepass ${REDIS_PASSWORD}
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    networks:
      - rag_network
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 3s
      retries: 5

  backend:
    build:
      context: .
      dockerfile: Dockerfile
    container_name: rag_demo_backend
    ports:
      - "8080:8080"
    environment:
      - OPENAI_API_KEY=${OPENAI_API_KEY}
      - OPENAI_BASE_URL=${OPENAI_BASE_URL}
      - OPENAI_MODEL=${OPENAI_MODEL}
      - REDIS_HOST=redis
      - REDIS_PORT=6379
      - REDIS_PASSWORD=${REDIS_PASSWORD}
      - SERVER_HOST=0.0.0.0
      - SERVER_PORT=8080
      - MCP_ENABLED=${MCP_ENABLED}
      - GIN_MODE=release
    depends_on:
      redis:
        condition: service_healthy
    networks:
      - rag_network
    restart: unless-stopped
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"

  frontend:
    build:
      context: ./web
      dockerfile: Dockerfile
    container_name: rag_demo_frontend
    ports:
      - "80:80"
    depends_on:
      - backend
    networks:
      - rag_network
    restart: unless-stopped

volumes:
  redis_data:
    driver: local

networks:
  rag_network:
    driver: bridge
```

### 4. 启动服务

```bash
# 构建并启动
docker-compose up -d --build

# 查看日志
docker-compose logs -f

# 查看服务状态
docker-compose ps

# 停止服务
docker-compose down

# 完全清理（包括数据卷）
docker-compose down -v
```

## ☸️ Kubernetes 部署

### 1. 创建命名空间

```yaml
# namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: rag-demo
```

### 2. 创建 ConfigMap

```yaml
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: rag-demo-config
  namespace: rag-demo
data:
  SERVER_HOST: "0.0.0.0"
  SERVER_PORT: "8080"
  REDIS_HOST: "redis-service"
  REDIS_PORT: "6379"
  REDIS_DB: "0"
  REDIS_KEY_PREFIX: "rag_demo"
  MCP_ENABLED: "true"
  OPENAI_BASE_URL: "https://api.openai.com/v1"
  OPENAI_MODEL: "gpt-4"
```

### 3. 创建 Secret

```yaml
# secret.yaml
apiVersion: v1
kind: Secret
metadata:
  name: rag-demo-secret
  namespace: rag-demo
type: Opaque
stringData:
  OPENAI_API_KEY: "your-api-key-here"
  REDIS_PASSWORD: "your-redis-password"
```

### 4. 部署 Redis

```yaml
# redis-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: redis
  namespace: rag-demo
spec:
  replicas: 1
  selector:
    matchLabels:
      app: redis
  template:
    metadata:
      labels:
        app: redis
    spec:
      containers:
      - name: redis
        image: redis:7-alpine
        ports:
        - containerPort: 6379
        args:
        - redis-server
        - --requirepass
        - $(REDIS_PASSWORD)
        env:
        - name: REDIS_PASSWORD
          valueFrom:
            secretKeyRef:
              name: rag-demo-secret
              key: REDIS_PASSWORD
        volumeMounts:
        - name: redis-data
          mountPath: /data
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
      volumes:
      - name: redis-data
        persistentVolumeClaim:
          claimName: redis-pvc
---
apiVersion: v1
kind: Service
metadata:
  name: redis-service
  namespace: rag-demo
spec:
  selector:
    app: redis
  ports:
  - protocol: TCP
    port: 6379
    targetPort: 6379
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: redis-pvc
  namespace: rag-demo
spec:
  accessModes:
  - ReadWriteOnce
  resources:
    requests:
      storage: 5Gi
```

### 5. 部署后端

```yaml
# backend-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rag-demo-backend
  namespace: rag-demo
spec:
  replicas: 3
  selector:
    matchLabels:
      app: rag-demo-backend
  template:
    metadata:
      labels:
        app: rag-demo-backend
    spec:
      containers:
      - name: backend
        image: your-registry/rag-demo-backend:latest
        ports:
        - containerPort: 8080
        envFrom:
        - configMapRef:
            name: rag-demo-config
        - secretRef:
            name: rag-demo-secret
        livenessProbe:
          httpGet:
            path: /api/health
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /api/health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
---
apiVersion: v1
kind: Service
metadata:
  name: rag-demo-backend-service
  namespace: rag-demo
spec:
  selector:
    app: rag-demo-backend
  ports:
  - protocol: TCP
    port: 80
    targetPort: 8080
  type: ClusterIP
```

### 6. 部署前端

```yaml
# frontend-deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: rag-demo-frontend
  namespace: rag-demo
spec:
  replicas: 2
  selector:
    matchLabels:
      app: rag-demo-frontend
  template:
    metadata:
      labels:
        app: rag-demo-frontend
    spec:
      containers:
      - name: frontend
        image: your-registry/rag-demo-frontend:latest
        ports:
        - containerPort: 80
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "200m"
---
apiVersion: v1
kind: Service
metadata:
  name: rag-demo-frontend-service
  namespace: rag-demo
spec:
  selector:
    app: rag-demo-frontend
  ports:
  - protocol: TCP
    port: 80
    targetPort: 80
  type: LoadBalancer
```

### 7. 创建 Ingress

```yaml
# ingress.yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: rag-demo-ingress
  namespace: rag-demo
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
spec:
  tls:
  - hosts:
    - your-domain.com
    secretName: rag-demo-tls
  rules:
  - host: your-domain.com
    http:
      paths:
      - path: /api
        pathType: Prefix
        backend:
          service:
            name: rag-demo-backend-service
            port:
              number: 80
      - path: /
        pathType: Prefix
        backend:
          service:
            name: rag-demo-frontend-service
            port:
              number: 80
```

### 8. 部署到 K8s

```bash
# 应用所有配置
kubectl apply -f namespace.yaml
kubectl apply -f configmap.yaml
kubectl apply -f secret.yaml
kubectl apply -f redis-deployment.yaml
kubectl apply -f backend-deployment.yaml
kubectl apply -f frontend-deployment.yaml
kubectl apply -f ingress.yaml

# 查看状态
kubectl get all -n rag-demo

# 查看日志
kubectl logs -f -n rag-demo deployment/rag-demo-backend

# 扩容
kubectl scale deployment rag-demo-backend --replicas=5 -n rag-demo
```

## 🚀 生产环境优化

### 1. 性能优化

#### 1.1 Go 程序优化

```bash
# 使用 PGO (Profile-Guided Optimization)
go build -pgo=auto -o rag_demo main.go

# 启用 race detector (开发环境)
go build -race -o rag_demo main.go
```

#### 1.2 Redis 优化

```bash
# 编辑 Redis 配置
sudo nano /etc/redis/redis.conf
```

添加/修改：

```conf
# 内存限制
maxmemory 2gb
maxmemory-policy allkeys-lru

# 持久化
save 900 1
save 300 10
save 60 10000

# AOF
appendonly yes
appendfsync everysec
```

### 2. 安全加固

#### 2.1 防火墙配置

```bash
# 仅允许必要端口
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw allow 22/tcp
sudo ufw enable
```

#### 2.2 系统加固

```bash
# 限制文件描述符
echo "* soft nofile 65535" | sudo tee -a /etc/security/limits.conf
echo "* hard nofile 65535" | sudo tee -a /etc/security/limits.conf

# 优化内核参数
sudo nano /etc/sysctl.conf
```

添加：

```conf
net.core.somaxconn = 65535
net.ipv4.tcp_max_syn_backlog = 8192
net.ipv4.ip_local_port_range = 1024 65535
```

应用：

```bash
sudo sysctl -p
```

## 📊 监控和日志

### 1. 日志管理

```bash
# 查看后端日志
sudo journalctl -u rag_demo -f

# 查看 Nginx 日志
sudo tail -f /var/log/nginx/access.log
sudo tail -f /var/log/nginx/error.log

# 日志轮转配置
sudo nano /etc/logrotate.d/rag_demo
```

添加：

```
/var/log/rag_demo/*.log {
    daily
    rotate 14
    compress
    delaycompress
    notifempty
    create 0640 www-data www-data
    sharedscripts
}
```

### 2. 性能监控

使用 Prometheus + Grafana 监控（可选）

## 💾 备份和恢复

### 1. 备份 Redis 数据

```bash
# 创建备份脚本
cat > /opt/backup-redis.sh << 'EOF'
#!/bin/bash
BACKUP_DIR="/opt/backups/redis"
DATE=$(date +%Y%m%d_%H%M%S)
mkdir -p $BACKUP_DIR
redis-cli -a your-password --rdb /tmp/dump.rdb
cp /tmp/dump.rdb $BACKUP_DIR/dump_$DATE.rdb
find $BACKUP_DIR -name "dump_*.rdb" -mtime +7 -delete
EOF

chmod +x /opt/backup-redis.sh

# 添加到 crontab
crontab -e
# 每天凌晨 2 点备份
0 2 * * * /opt/backup-redis.sh
```

### 2. 恢复数据

```bash
# 停止 Redis
sudo systemctl stop redis

# 恢复备份
sudo cp /opt/backups/redis/dump_YYYYMMDD_HHMMSS.rdb /var/lib/redis/dump.rdb
sudo chown redis:redis /var/lib/redis/dump.rdb

# 启动 Redis
sudo systemctl start redis
```

## 🔧 故障排查

### 常见问题

1. **服务无法启动**
   ```bash
   # 检查日志
   sudo journalctl -u rag_demo -n 50
   
   # 检查端口占用
   sudo netstat -tlnp | grep 8080
   ```

2. **Redis 连接失败**
   ```bash
   # 测试连接
   redis-cli -h localhost -p 6379 -a your-password ping
   ```

3. **Nginx 502 错误**
   ```bash
   # 检查后端服务
   sudo systemctl status rag_demo
   
   # 检查 Nginx 日志
   sudo tail -f /var/log/nginx/error.log
   ```

## 📝 检查清单

部署前检查：

- [ ] 服务器满足最低配置要求
- [ ] 已安装所有必要软件
- [ ] Redis 已启动并设置密码
- [ ] 已配置环境变量
- [ ] SSL 证书已配置（生产环境）
- [ ] 防火墙规则已设置
- [ ] 备份策略已配置
- [ ] 监控系统已部署（可选）

---

如有问题，请查看主文档或提交 Issue。
