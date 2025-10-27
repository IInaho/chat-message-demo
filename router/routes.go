package router

import (
	llm "rag_demo/internal/agent"
	"rag_demo/internal/handler"
	"rag_demo/internal/store"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(Agent *llm.Agent, store *store.ConversationStore) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	systemHandler := handler.NewSystemHandler()
	knowledgeHandler := handler.NewKnowledgeHandler(Agent, store)

	// 首页
	router.GET("/", systemHandler.Index)

	// 问答
	apiV1 := router.Group("/api/v1")
	{
		apiV1.POST("/ask", knowledgeHandler.AskQuestion)
		apiV1.POST("/ask/stream", knowledgeHandler.AskQuestionStream)

		// 会话管理
		apiV1.POST("/conversations", knowledgeHandler.CreateConversation)
		apiV1.DELETE("/conversations/:id", knowledgeHandler.DeleteConversation)
		apiV1.GET("/conversations", knowledgeHandler.GetUserConversations)
		apiV1.GET("/conversations/:id/messages", knowledgeHandler.GetConversationMessages)
	}

	return router
}
