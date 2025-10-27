package models

// AskQuestionRequest 问答请求模型
type AskQuestionRequest struct {
	Question string `json:"question" binding:"required"`
	Stream   bool   `json:"stream"` // 是否使用流式响应
}

// AskQuestionResponse 问答响应模型
type AskQuestionResponse struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// CreateConversationRequest 创建会话请求模型
type CreateConversationRequest struct {
	Title string `json:"title" binding:"required"`
}
