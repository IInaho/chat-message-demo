package service

import (
	"context"
	"fmt"
	"strings"

	"rag_demo/internal/agent"
	"rag_demo/internal/store"
	"time"

	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

// KnowledgeServiceV2 改进的知识服务实现
type KnowledgeService struct {
	Agent *agent.Agent
	store *store.ConversationStore
}

// NewKnowledgeService 创建新的知识服务
func NewKnowledgeService(ctx context.Context, Agent *agent.Agent, store *store.ConversationStore) *KnowledgeService {
	svc := &KnowledgeService{
		Agent: Agent,
		store: store,
	}
	return svc
}

// AskQuestion 问答功能（带用户ID和会话ID）
func (s *KnowledgeService) AskQuestion(ctx context.Context, userID, conversationID, question string) (string, error) {
	if userID == "" {
		return "", fmt.Errorf("用户ID不能为空")
	}
	if conversationID == "" {
		return "", fmt.Errorf("会话ID不能为空")
	}

	// 验证会话是否属于该用户
	conversation, err := s.store.GetConversation(ctx, conversationID)
	if err != nil {
		return "", fmt.Errorf("获取会话失败: %w", err)
	}
	if conversation.UserID != userID {
		return "", fmt.Errorf("无权访问该会话")
	}

	// 获取会话历史消息作为上下文
	messagesctx, err := s.store.GetConversationMessages(ctx, conversationID)
	if err != nil {
		return "", fmt.Errorf("获取会话历史失败: %w", err)
	}

	// 构建消息模版
	template := prompt.FromMessages(schema.FString,
		// schema.SystemMessage("你是一个小仙女，请模仿小仙女的语气进行回答"),
		schema.MessagesPlaceholder("chat_history", true),
		schema.UserMessage("问题: {question}"),
	)
	messages, err := template.Format(ctx, map[string]any{
		"chat_history": messagesctx,
		"question":     question,
	})
	if err != nil {
		return "", fmt.Errorf("failed to format messages: %w", err)
	}

	// 调用LLM生成回答
	answer, err := s.Agent.GenerateAnswerWithTools(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("生成回答失败: %w", err)
	}

	// 保存用户问题和AI回答到会话
	// 从模板生成的消息中找到用户消息（role为user的消息）
	var userMessage *schema.Message
	for _, msg := range messages {
		if msg.Role == "user" {
			userMessage = msg
			break
		}
	}

	if err := s.saveMessageToConversation(ctx, userID, conversationID, userMessage); err != nil {
		fmt.Printf("保存用户消息失败: %v\n", err)
	}
	if err := s.saveMessageToConversation(ctx, userID, conversationID, answer); err != nil {
		fmt.Printf("保存AI回答失败: %v\n", err)
	}

	return answer.Content, nil
}

// AskQuestionStream 问答功能（流式，带用户ID和会话ID）
func (s *KnowledgeService) AskQuestionStream(ctx context.Context, userID, conversationID, question string, callback func(content string) error) error {
	if userID == "" {
		return fmt.Errorf("用户ID不能为空")
	}
	if conversationID == "" {
		return fmt.Errorf("会话ID不能为空")
	}

	// 验证会话是否属于该用户
	conversation, err := s.store.GetConversation(ctx, conversationID)
	if err != nil {
		return fmt.Errorf("获取会话失败: %w", err)
	}
	if conversation.UserID != userID {
		return fmt.Errorf("无权访问该会话")
	}

	// 获取会话历史消息作为上下文
	messagesctx, err := s.store.GetConversationMessages(ctx, conversationID)
	if err != nil {
		return fmt.Errorf("获取会话历史失败: %w", err)
	}

	// 构建消息模版
	messages, err := agent.NewBasePrompt().Format(ctx, map[string]any{
		"chat_history": messagesctx,
		"question":     question,
	})
	if err != nil {
		return fmt.Errorf("failed to format messages: %w", err)
	}

	// 流式生成回答
	var fullAnswer string
	err = s.Agent.GenerateAnswerWithToolsStream(ctx, messages, func(content string) error {
		fullAnswer += content
		return callback(content)
	})
	if err != nil {
		return fmt.Errorf("生成回答失败: %w", err)
	}

	// 保存用户消息
	userMsg := &schema.Message{Role: schema.User, Content: question}
	if err := s.saveMessageToConversation(ctx, userID, conversationID, userMsg); err != nil {
		fmt.Printf("保存用户消息失败: %v\n", err)
	}

	// 保存AI回答到会话
	assistantMsg := &schema.Message{Role: schema.Assistant, Content: fullAnswer}
	if err := s.saveMessageToConversation(ctx, userID, conversationID, assistantMsg); err != nil {
		fmt.Printf("保存AI回答失败: %v\n", err)
	}

	return nil
}

// CreateConversation 创建新会话
func (s *KnowledgeService) CreateConversation(ctx context.Context, userID, title string) (*store.Conversation, error) {
	if userID == "" {
		return nil, fmt.Errorf("用户ID不能为空")
	}

	// 生成会话ID
	conversationID := fmt.Sprintf("conv_%s_%d", userID, time.Now().Unix())

	conversation := &store.Conversation{
		ID:         conversationID,
		UserID:     userID,
		CreateTime: time.Now(),
		UpdateTime: time.Now(),
		Metadata:   make(map[string]any),
	}

	if title != "" {
		conversation.Metadata["title"] = title
	}

	if err := s.store.CreateConversation(ctx, conversation); err != nil {
		return nil, fmt.Errorf("创建会话失败: %w", err)
	}

	return conversation, nil
}

// DeleteConversation 删除会话
func (s *KnowledgeService) DeleteConversation(ctx context.Context, userID, conversationID string) error {
	if userID == "" {
		return fmt.Errorf("用户ID不能为空")
	}
	if conversationID == "" {
		return fmt.Errorf("会话ID不能为空")
	}

	// 验证会话是否属于该用户
	conversation, err := s.store.GetConversation(ctx, conversationID)
	if err != nil {
		return fmt.Errorf("获取会话失败: %w", err)
	}
	if conversation.UserID != userID {
		return fmt.Errorf("无权删除该会话")
	}

	if err := s.store.DeleteConversation(ctx, conversationID); err != nil {
		return fmt.Errorf("删除会话失败: %w", err)
	}

	return nil
}

// GenerateTitle 根据对话内容生成标题（不超过10个字）
func (s *KnowledgeService) GenerateTitle(ctx context.Context, conversationID string) (string, error) {
	if conversationID == "" {
		return "", fmt.Errorf("会话ID不能为空")
	}

	// 获取会话的所有消息
	messages, err := s.store.GetConversationMessages(ctx, conversationID)
	if err != nil {
		return "", fmt.Errorf("获取会话消息失败: %w", err)
	}

	// 如果没有消息，返回默认标题
	if len(messages) == 0 {
		return "新对话", nil
	}

	// 提取用户问题和AI回答的内容
	var contentBuilder strings.Builder
	for _, msg := range messages {
		if msg.Role == schema.User || msg.Role == schema.Assistant {
			contentBuilder.WriteString(msg.Content)
			contentBuilder.WriteString(" ")
		}
	}
	content := contentBuilder.String()

	// 构建生成标题的提示
	promptTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个专业的标题生成助手。请根据以下对话内容，生成一个简洁的标题，标题不超过10个字。只返回标题，不要添加任何其他内容，要纯文本。"),
		schema.UserMessage("对话内容: {content}"),
	)

	messages, err = promptTemplate.Format(ctx, map[string]any{
		"content": content,
	})
	if err != nil {
		return "", fmt.Errorf("failed to format messages: %w", err)
	}

	// 调用LLM生成标题
	titleMsg, err := s.Agent.GenerateAnswerWithTools(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("生成标题失败: %w", err)
	}

	return titleMsg.Content, nil
}

// GetUserConversations 获取用户的所有会话
func (s *KnowledgeService) GetUserConversations(ctx context.Context, userID string) ([]*store.Conversation, error) {
	if userID == "" {
		return nil, fmt.Errorf("用户ID不能为空")
	}
	conversations, err := s.store.GetUserConversations(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("获取用户会话失败: %w", err)
	}

	return conversations, nil
}

// UpdateConversationTitle 更新会话标题
func (s *KnowledgeService) UpdateConversationTitle(ctx context.Context, userID, conversationID string) (string, error) {
	if userID == "" {
		return "", fmt.Errorf("用户ID不能为空")
	}
	if conversationID == "" {
		return "", fmt.Errorf("会话ID不能为空")
	}

	// 验证会话是否属于该用户
	conversation, err := s.store.GetConversation(ctx, conversationID)
	if err != nil {
		return "", fmt.Errorf("获取会话失败: %w", err)
	}
	if conversation.UserID != userID {
		return "", fmt.Errorf("无权访问该会话")
	}

	// 检查是否需要更新标题
	// 1. 如果会话标题已经是默认标题"新会话"，则需要更新
	// 2. 如果会话标题不为空且不是默认标题，则不再更新
	if conversation.Title != "" && conversation.Title != "新会话" {
		return conversation.Title, nil
	}

	// 生成标题
	title, err := s.GenerateTitle(ctx, conversationID)
	if err != nil {
		return "", fmt.Errorf("生成标题失败: %w", err)
	}

	// 更新会话标题
	if err := s.store.UpdateConversationTitle(ctx, conversationID, title); err != nil {
		return "", fmt.Errorf("更新标题失败: %w", err)
	}

	return title, nil
}

// GetConversationMessages 获取会话的所有消息
func (s *KnowledgeService) GetConversationMessages(ctx context.Context, userID, conversationID string) ([]*schema.Message, error) {
	if userID == "" {
		return nil, fmt.Errorf("用户ID不能为空")
	}
	if conversationID == "" {
		return nil, fmt.Errorf("会话ID不能为空")
	}

	// 验证会话是否属于该用户
	conversation, err := s.store.GetConversation(ctx, conversationID)
	if err != nil {
		return nil, fmt.Errorf("获取会话失败: %w", err)
	}
	if conversation.UserID != userID {
		return nil, fmt.Errorf("无权访问该会话")
	}

	messages, err := s.store.GetConversationMessages(ctx, conversationID)
	if err != nil {
		return nil, fmt.Errorf("获取会话消息失败: %w", err)
	}

	return messages, nil
}

// saveMessageToConversation 保存消息到会话
func (s *KnowledgeService) saveMessageToConversation(ctx context.Context, userID, conversationID string, message *schema.Message) error {
	msgID := fmt.Sprintf("msg_%s_%d", conversationID, time.Now().UnixNano())

	convMsg := &store.ConversationMessage{
		ID:             msgID,
		ConversationID: conversationID,
		UserID:         userID,
		Message:        message,
		Timestamp:      time.Now(),
	}

	if err := s.store.SaveMessage(ctx, convMsg); err != nil {
		return fmt.Errorf("保存消息失败: %w", err)
	}

	return nil
}
