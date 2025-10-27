# Makefile for RAG Demo Project

.PHONY: help dev build test clean docker docker-dev docker-prod deploy

# 默认目标
.DEFAULT_GOAL := help

# 变量定义
APP_NAME := rag_demo
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GO_VERSION := $(shell go version | awk '{print $$3}')

# 颜色定义
BLUE := \033[0;34m
GREEN := \033[0;32m
RED := \033[0;31m
NC := \033[0m # No Color

## help: 显示帮助信息
help:
	@echo "$(BLUE)RAG Demo - Makefile 命令$(NC)"
	@echo ""
	@echo "$(GREEN)开发命令:$(NC)"
	@echo "  make dev          - 启动开发环境（后端+前端）"
	@echo "  make dev-backend  - 仅启动后端开发服务"
	@echo "  make dev-frontend - 仅启动前端开发服务"
	@echo ""
	@echo "$(GREEN)构建命令:$(NC)"
	@echo "  make build        - 构建后端二进制文件"
	@echo "  make build-frontend - 构建前端生产版本"
	@echo "  make build-all    - 构建后端和前端"
	@echo ""
	@echo "$(GREEN)测试命令:$(NC)"
	@echo "  make test         - 运行所有测试"
	@echo "  make test-cover   - 运行测试并生成覆盖率报告"
	@echo "  make lint         - 运行代码检查"
	@echo ""
	@echo "$(GREEN)Docker 命令:$(NC)"
	@echo "  make docker-dev   - 启动 Docker 开发环境"
	@echo "  make docker-prod  - 启动 Docker 生产环境"
	@echo "  make docker-build - 构建 Docker 镜像"
	@echo "  make docker-down  - 停止 Docker 服务"
	@echo ""
	@echo "$(GREEN)部署命令:$(NC)"
	@echo "  make deploy       - 部署到生产环境"
	@echo "  make clean        - 清理构建文件"
	@echo ""

## dev: 启动完整开发环境
dev:
	@echo "$(BLUE)启动开发环境...$(NC)"
	@make -j2 dev-backend dev-frontend

## dev-backend: 启动后端开发服务
dev-backend:
	@echo "$(BLUE)启动后端开发服务...$(NC)"
	@go run main.go

## dev-frontend: 启动前端开发服务
dev-frontend:
	@echo "$(BLUE)启动前端开发服务...$(NC)"
	@cd web && npm install && npm run dev

## build: 构建后端
build:
	@echo "$(BLUE)构建后端...$(NC)"
	@echo "版本: $(VERSION)"
	@echo "构建时间: $(BUILD_TIME)"
	@CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo \
		-ldflags="-s -w \
		-X 'main.Version=$(VERSION)' \
		-X 'main.BuildTime=$(BUILD_TIME)' \
		-X 'main.GoVersion=$(GO_VERSION)'" \
		-o bin/$(APP_NAME) main.go
	@echo "$(GREEN)✓ 构建完成: bin/$(APP_NAME)$(NC)"

## build-frontend: 构建前端
build-frontend:
	@echo "$(BLUE)构建前端...$(NC)"
	@cd web && npm install && npm run build
	@echo "$(GREEN)✓ 前端构建完成: web/dist$(NC)"

## build-all: 构建所有组件
build-all: build build-frontend
	@echo "$(GREEN)✓ 所有组件构建完成$(NC)"

## test: 运行测试
test:
	@echo "$(BLUE)运行测试...$(NC)"
	@go test -v -race ./...
	@echo "$(GREEN)✓ 测试完成$(NC)"

## test-cover: 运行测试并生成覆盖率
test-cover:
	@echo "$(BLUE)运行测试并生成覆盖率...$(NC)"
	@go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ 覆盖率报告已生成: coverage.html$(NC)"

## lint: 代码检查
lint:
	@echo "$(BLUE)运行代码检查...$(NC)"
	@which golangci-lint > /dev/null || (echo "$(RED)请先安装 golangci-lint$(NC)" && exit 1)
	@golangci-lint run ./...
	@echo "$(GREEN)✓ 代码检查完成$(NC)"

## fmt: 格式化代码
fmt:
	@echo "$(BLUE)格式化代码...$(NC)"
	@go fmt ./...
	@goimports -w .
	@echo "$(GREEN)✓ 代码格式化完成$(NC)"

## tidy: 整理依赖
tidy:
	@echo "$(BLUE)整理 Go 依赖...$(NC)"
	@go mod tidy
	@go mod verify
	@echo "$(GREEN)✓ 依赖整理完成$(NC)"

## docker-build: 构建 Docker 镜像
docker-build:
	@echo "$(BLUE)构建 Docker 镜像...$(NC)"
	@docker build -t $(APP_NAME):$(VERSION) .
	@docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest
	@echo "$(GREEN)✓ Docker 镜像构建完成$(NC)"

## docker-dev: 启动 Docker 开发环境
docker-dev:
	@echo "$(BLUE)启动 Docker 开发环境...$(NC)"
	@docker-compose --profile dev up -d
	@echo "$(GREEN)✓ 开发环境已启动$(NC)"
	@echo "$(BLUE)前端: http://localhost:5173$(NC)"
	@echo "$(BLUE)后端: http://localhost:8080$(NC)"

## docker-prod: 启动 Docker 生产环境
docker-prod:
	@echo "$(BLUE)启动 Docker 生产环境...$(NC)"
	@docker-compose --profile prod up -d --build
	@echo "$(GREEN)✓ 生产环境已启动$(NC)"

## docker-down: 停止 Docker 服务
docker-down:
	@echo "$(BLUE)停止 Docker 服务...$(NC)"
	@docker-compose down
	@echo "$(GREEN)✓ Docker 服务已停止$(NC)"

## docker-logs: 查看 Docker 日志
docker-logs:
	@docker-compose logs -f

## docker-clean: 清理 Docker 资源
docker-clean:
	@echo "$(BLUE)清理 Docker 资源...$(NC)"
	@docker-compose down -v
	@docker system prune -f
	@echo "$(GREEN)✓ Docker 资源清理完成$(NC)"

## clean: 清理构建文件
clean:
	@echo "$(BLUE)清理构建文件...$(NC)"
	@rm -rf bin/
	@rm -rf web/dist/
	@rm -f coverage.out coverage.html
	@echo "$(GREEN)✓ 清理完成$(NC)"

## install-tools: 安装开发工具
install-tools:
	@echo "$(BLUE)安装开发工具...$(NC)"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "$(GREEN)✓ 开发工具安装完成$(NC)"

## deps: 安装依赖
deps:
	@echo "$(BLUE)安装后端依赖...$(NC)"
	@go mod download
	@echo "$(BLUE)安装前端依赖...$(NC)"
	@cd web && npm install
	@echo "$(GREEN)✓ 依赖安装完成$(NC)"

## redis: 启动 Redis (Docker)
redis:
	@echo "$(BLUE)启动 Redis...$(NC)"
	@docker run -d --name rag_demo_redis \
		-p 6379:6379 \
		redis:7-alpine
	@echo "$(GREEN)✓ Redis 已启动$(NC)"

## redis-stop: 停止 Redis
redis-stop:
	@echo "$(BLUE)停止 Redis...$(NC)"
	@docker stop rag_demo_redis
	@docker rm rag_demo_redis
	@echo "$(GREEN)✓ Redis 已停止$(NC)"

## version: 显示版本信息
version:
	@echo "版本: $(VERSION)"
	@echo "构建时间: $(BUILD_TIME)"
	@echo "Go 版本: $(GO_VERSION)"

## deploy: 部署到生产环境（需要配置）
deploy: build build-frontend
	@echo "$(BLUE)开始部署...$(NC)"
	@echo "$(RED)请根据实际情况修改部署脚本$(NC)"
	# @./scripts/deploy.sh
	@echo "$(GREEN)✓ 部署完成$(NC)"

## backup: 备份 Redis 数据
backup:
	@echo "$(BLUE)备份 Redis 数据...$(NC)"
	@mkdir -p backups
	@docker exec rag_demo_redis redis-cli --rdb /tmp/dump.rdb
	@docker cp rag_demo_redis:/tmp/dump.rdb backups/dump_$(shell date +%Y%m%d_%H%M%S).rdb
	@echo "$(GREEN)✓ 备份完成$(NC)"

## health: 健康检查
health:
	@echo "$(BLUE)执行健康检查...$(NC)"
	@curl -f http://localhost:8080/api/health || (echo "$(RED)✗ 后端服务异常$(NC)" && exit 1)
	@echo "$(GREEN)✓ 后端服务正常$(NC)"

.PHONY: all
all: clean deps build build-frontend test
	@echo "$(GREEN)✓ 所有任务完成$(NC)"
