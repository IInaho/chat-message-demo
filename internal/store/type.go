package store

import (
	"encoding/json"
	"time"

	"github.com/cloudwego/eino/schema"
)

var (
	// 消息过期时间（7天）
	MessageExpiration = 7 * 24 * 60 * 60 * time.Second
	// 会话过期时间（30天）
	ConversationExpiration = 30 * 24 * 60 * 60 * time.Second
)

// 对话会话元信息（存储于关系型数据库或Redis Hash）
type Conversation struct {
	UserID     string         `json:"user_id"`     // 用户ID
	ID         string         `json:"id"`          // 会话唯一标识（如"conv_usr123_20250926"）
	Title      string         `json:"title"`       // 会话标题
	CreateTime time.Time      `json:"create_time"` // 创建时间
	UpdateTime time.Time      `json:"update_time"` // 最后更新时间
	Metadata   map[string]any `json:"metadata"`    // 扩展信息（设备类型、会话标签等）
}

// ConversationMessage 存储消息结构
type ConversationMessage struct {
	Message        *schema.Message `json:"message"`
	ID             string          `json:"id"`               // 消息唯一标识（如"msg_usr123_20250926_123456"）
	ConversationID string          `json:"conversation_id"`  // 所属会话ID
	UserID         string          `json:"user_id"`          // 用户ID
	Timestamp      time.Time       `json:"timestamp"`        // 发送时间
	Vector         []float32       `json:"vector,omitempty"` // 内容向量（由Arc模型生成）
}

// MarshalJSON 自定义JSON序列化，处理schema.RoleType
func (cm *ConversationMessage) MarshalJSON() ([]byte, error) {
	// 创建可序列化的辅助结构
	type Alias ConversationMessage
	return json.Marshal(&struct {
		*Alias
		MessageContent string `json:"message_content"`
		MessageRole    string `json:"message_role"`
	}{
		Alias:          (*Alias)(cm),
		MessageContent: cm.Message.Content,
		MessageRole:    string(cm.Message.Role),
	})
}

// UnmarshalJSON 自定义JSON反序列化，处理schema.RoleType
func (cm *ConversationMessage) UnmarshalJSON(data []byte) error {
	// 创建辅助结构来接收数据
	type Alias ConversationMessage
	aux := &struct {
		*Alias
		MessageContent string `json:"message_content"`
		MessageRole    string `json:"message_role"`
	}{
		Alias: (*Alias)(cm),
	}

	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}

	// 重建schema.Message
	cm.Message = &schema.Message{
		Content: aux.MessageContent,
		Role:    schema.RoleType(aux.MessageRole),
	}

	return nil
}
