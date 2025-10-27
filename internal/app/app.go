package app

import (
	"context"
	"fmt"
	"log"

	llm "rag_demo/internal/agent"
	"rag_demo/internal/config"
	"rag_demo/internal/store"
	"rag_demo/router"

	"github.com/gin-gonic/gin"
)

// Application 应用程序结构体
type Application struct {
	config *config.Config
	router *gin.Engine
	Agent  *llm.Agent
	Store  *store.ConversationStore
}

// NewApplication 创建新的应用程序
func NewApplication(cfg *config.Config) (*Application, error) {
	app := &Application{
		config: cfg,
	}
	// 初始化依赖
	if err := app.initDependencies(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to initialize dependencies: %w", err)
	}
	// 初始化路由
	app.router = router.SetupRoutes(app.Agent, app.Store)
	return app, nil
}

// initDependencies 初始化依赖
func (app *Application) initDependencies(ctx context.Context) error {
	// 初始化LLM客户端
	Agent, llmErr := llm.NewAgent(ctx, app.config)
	if llmErr != nil {
		return fmt.Errorf("failed to initialize LLM service: %w", llmErr)
	}
	app.Agent = Agent

	// 初始化会话存储
	store, storeErr := store.NewConversationStore(
		ctx,
		fmt.Sprintf("%s:%d", app.config.Redis.Host, app.config.Redis.Port),
		app.config.Redis.Password,
		app.config.Redis.KeyPrefix,
	)
	if storeErr != nil {
		return fmt.Errorf("failed to initialize conversation store: %w", storeErr)
	}
	app.Store = store

	return nil
}

// Run 运行应用程序
func (app *Application) Run() error {
	addr := fmt.Sprintf("%s:%d", "0.0.0.0", app.config.Server.Port)
	log.Printf("Starting server on %s", addr)
	return app.router.Run(addr)
}
