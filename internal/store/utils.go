package store

import "github.com/cloudwego/eino/schema"

// 按更新时间倒序排序会话
func SortConversationsByTime(conversations []*Conversation) {
	for i := 0; i < len(conversations)-1; i++ {
		for j := i + 1; j < len(conversations); j++ {
			if conversations[i].UpdateTime.Before(conversations[j].UpdateTime) {
				conversations[i], conversations[j] = conversations[j], conversations[i]
			}
		}
	}
}

// 将ConversationMessage结构转换为Eino框架的schema.Message
func ToEinoMessages(messages []*ConversationMessage) []*schema.Message {
	var result []*schema.Message
	for _, msg := range messages {
		result = append(result, msg.Message)
	}
	return result
}

// 按时间戳排序消息
func SortMessagesByTime(messages []*ConversationMessage) []*ConversationMessage {
	for i := 0; i < len(messages)-1; i++ {
		for j := i + 1; j < len(messages); j++ {
			if messages[i].Timestamp.After(messages[j].Timestamp) {
				messages[i], messages[j] = messages[j], messages[i]
			}
		}
	}
	return messages
}
