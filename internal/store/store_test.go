package store

import (
	"context"
	"log"
	"testing"

	"github.com/cloudwego/eino/schema"
)

func TestStore(t *testing.T) {
	store, err := NewConversationStore(context.Background(), "localhost:6379", "default123456", "eino:conv:")
	if err != nil {
		t.Fatalf("NewConversationStore failed: %v", err)
	}

	// 新建会话
	if err = store.CreateConversation(context.Background(), &Conversation{
		ID:     "1234",
		UserID: "testuser",
	}); err != nil {
		t.Fatalf("CreateConversation failed: %v", err)
	}

	// 向会话保存一条信息
	store.SaveMessage(context.Background(), &ConversationMessage{
		ID:             "msg1234",
		ConversationID: "1234",
		UserID:         "testuser",
		Message:        &schema.Message{Role: "user", Content: "你好"},
	})

	store.SaveMessage(context.Background(), &ConversationMessage{
		ID:             "msg5678",
		ConversationID: "1234",
		UserID:         "testuser",
		Message:        &schema.Message{Role: "assistant", Content: "你好啊"},
	})

	// 获取会话的所有消息
	msg, err := store.GetConversationMessages(context.Background(), "1234")
	if err != nil {
		t.Fatalf("GetConversationMessages failed: %v", err)
	}
	log.Printf("GetConversationMessages: %v", msg)

	// 删除会话
	if err := store.DeleteConversation(context.Background(), "1234"); err != nil {
		t.Fatalf("DeleteConversation failed: %v", err)
	}
}
