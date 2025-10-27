package handler

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"

	llm "rag_demo/internal/agent"
	"rag_demo/internal/models"
	"rag_demo/internal/service"
	"rag_demo/internal/store"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
)

// KnowledgeHandler 知识处理器
type KnowledgeHandler struct {
	BaseHandler
	KnowledgeService *service.KnowledgeService
}

// NewKnowledgeHandler 创建新的知识处理器
func NewKnowledgeHandler(Agent *llm.Agent, store *store.ConversationStore) *KnowledgeHandler {
	return &KnowledgeHandler{
		KnowledgeService: service.NewKnowledgeService(context.Background(), Agent, store),
	}
}

// AskQuestion 问答接口
func (h *KnowledgeHandler) AskQuestion(c *gin.Context) {
	var req models.AskQuestionRequest
	if err := h.BindAndValidate(c, &req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	// 从请求头或参数中获取用户ID和会话ID
	userID := c.GetHeader("X-User-ID")
	conversationID := c.GetHeader("X-Conversation-ID")

	answer, err := h.KnowledgeService.AskQuestion(c.Request.Context(), userID, conversationID, req.Question)
	if err != nil {
		log.Printf("Failed to process question: %v", err)
		h.Error(c, http.StatusInternalServerError, "Failed to process question", err.Error())
		return
	}

	resp := models.AskQuestionResponse{
		Question: req.Question,
		Answer:   answer,
	}

	h.Success(c, resp)
}

// AskQuestionStream 专门的流式问答接口
func (h *KnowledgeHandler) AskQuestionStream(c *gin.Context) {
	var req models.AskQuestionRequest
	if err := h.BindAndValidate(c, &req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	// 从请求头或参数中获取用户ID和会话ID
	userID := c.GetHeader("X-User-ID")
	conversationID := c.GetHeader("X-Conversation-ID")

	// 设置流式响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Content-Type, Cache-Control")
	c.Header("Access-Control-Allow-Methods", "POST, OPTIONS")
	c.Header("X-Accel-Buffering", "no")

	// 创建流式响应通道
	streamChan := make(chan models.StreamResponse)
	doneChan := make(chan bool)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Stream goroutine panic: %v", r)
			}
			close(streamChan)
			close(doneChan)
		}()

		// 处理知识服务流式响应
		err := h.KnowledgeService.AskQuestionStream(c.Request.Context(), userID, conversationID, req.Question, func(content string) error {
			select {
			case <-c.Request.Context().Done():
				return c.Request.Context().Err()
			case streamChan <- models.CreateContentResponse(content):
				return nil
			}
		})

		if err != nil {
			select {
			case <-c.Request.Context().Done():
			case streamChan <- models.CreateErrorResponse(err):
			}
		}

		// 对话完成后，生成标题并通过SSE发送
		if conversationID != "" && userID != "" {
			title, err := h.KnowledgeService.UpdateConversationTitle(c.Request.Context(), userID, conversationID)
			if err != nil {
				log.Printf("Failed to update conversation title: %v", err)
			} else {
				select {
				case <-c.Request.Context().Done():
				case streamChan <- models.CreateTitleResponse(title):
				}
			}
		}

		select {
		case <-c.Request.Context().Done():
		case streamChan <- models.CreateDoneResponse():
		}
	}()

	// 流式发送响应
	c.Stream(func(w io.Writer) bool {
		select {
		case resp, ok := <-streamChan:
			if !ok {
				return false
			}

			// 验证响应数据的有效性
			if !resp.IsValid() {
				log.Printf("Invalid stream response: type=%s, hasContent=%v, hasError=%v, hasTitle=%v",
					resp.Type, resp.Content != "", resp.Error != "", resp.Title != "")
				return false
			}

			// 序列化响应数据
			data, err := json.Marshal(resp)
			if err != nil {
				log.Printf("Failed to marshal stream response: %v", err)
				return false
			}

			// 使用SSE格式发送数据
			c.SSEvent("message", data)
			return true

		case <-doneChan:
			return false

		case <-c.Request.Context().Done():
			return false
		}
	})
}

// CreateConversation 创建会话
func (h *KnowledgeHandler) CreateConversation(c *gin.Context) {
	var req models.CreateConversationRequest
	if err := h.BindAndValidate(c, &req); err != nil {
		h.Error(c, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		h.Error(c, http.StatusBadRequest, "User ID required", "X-User-ID header is required")
		return
	}

	conversation, err := h.KnowledgeService.CreateConversation(c.Request.Context(), userID, req.Title)
	if err != nil {
		log.Printf("Failed to create conversation: %v", err)
		h.Error(c, http.StatusInternalServerError, "Failed to create conversation", err.Error())
		return
	}

	h.Success(c, conversation)
}

// DeleteConversation 删除会话
func (h *KnowledgeHandler) DeleteConversation(c *gin.Context) {
	conversationID := c.Param("id")
	if conversationID == "" {
		h.Error(c, http.StatusBadRequest, "Invalid conversation ID", "Conversation ID is required")
		return
	}

	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		h.Error(c, http.StatusBadRequest, "User ID required", "X-User-ID header is required")
		return
	}

	err := h.KnowledgeService.DeleteConversation(c.Request.Context(), userID, conversationID)
	if err != nil {
		log.Printf("Failed to delete conversation: %v", err)
		h.Error(c, http.StatusInternalServerError, "Failed to delete conversation", err.Error())
		return
	}

	h.Success(c, gin.H{"message": "Conversation deleted successfully"})
}

// GetUserConversations 获取用户会话列表
func (h *KnowledgeHandler) GetUserConversations(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		h.Error(c, http.StatusBadRequest, "User ID required", "X-User-ID header is required")
		return
	}

	conversations, err := h.KnowledgeService.GetUserConversations(c.Request.Context(), userID)
	if err != nil {
		log.Printf("Failed to get user conversations: %v", err)
		h.Error(c, http.StatusInternalServerError, "Failed to get conversations", err.Error())
		return
	}

	if len(conversations) == 0 {
		conversations = []*store.Conversation{}
	}
	h.Success(c, conversations)
}

// GetConversationMessages 获取会话消息列表
func (h *KnowledgeHandler) GetConversationMessages(c *gin.Context) {
	conversationID := c.Param("id")
	if conversationID == "" {
		h.Error(c, http.StatusBadRequest, "Invalid conversation ID", "Conversation ID is required")
		return
	}

	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		h.Error(c, http.StatusBadRequest, "User ID required", "X-User-ID header is required")
		return
	}

	messages, err := h.KnowledgeService.GetConversationMessages(c.Request.Context(), userID, conversationID)
	if err != nil {
		log.Printf("Failed to get conversation messages: %v", err)
		h.Error(c, http.StatusInternalServerError, "Failed to get messages", err.Error())
		return
	}

	if len(messages) == 0 {
		messages = []*schema.Message{}
	}
	h.Success(c, messages)
}
