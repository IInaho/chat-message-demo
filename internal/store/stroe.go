package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	rindexer "github.com/cloudwego/eino-ext/components/indexer/redis" // Redis存储适配器
	redisret "github.com/cloudwego/eino-ext/components/retriever/redis"
	"github.com/cloudwego/eino/components/embedding"
	"github.com/cloudwego/eino/components/indexer"
	"github.com/cloudwego/eino/components/retriever"
	"github.com/cloudwego/eino/schema"
	jsoniter "github.com/json-iterator/go"
	"github.com/redis/go-redis/v9"
)

// 对话存储管理器
type ConversationStore struct {
	redisClient *redis.Client       // Redis客户端（用于向量存储）
	indexer     indexer.Indexer     // Eino索引器（存储向量）
	retriever   retriever.Retriever // Eino检索器（查询向量）
	embedder    embedding.Embedder  // Eino嵌入器（文本向量化）
	keyPrefix   string              // Redis键前缀（如"eino:conv:"）
}

func NewConversationStore(ctx context.Context, redisAddr string, password string, prefix string) (*ConversationStore, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Protocol: 2, // 强制使用Redis协议2
		Password: password,
	})

	// 测试Redis连接
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis连接失败: %v", err.Error())
	}

	// 初始化Ark嵌入组件
	embedder := NewSimpleEmbedder(1536)

	idx, err := rindexer.NewIndexer(ctx, &rindexer.IndexerConfig{
		Client:    client,
		KeyPrefix: prefix + ":messages",
		Embedding: embedder,
	})
	if err != nil {
		return nil, fmt.Errorf("初始化索引器失败: %w", err)
	}

	// 创建检索器
	ret, err := redisret.NewRetriever(ctx, &redisret.RetrieverConfig{
		Client:       client,
		Index:        prefix + ":messages",
		VectorField:  "vector",
		TopK:         10,
		ReturnFields: []string{"content", "conversation_id", "role", "user_id", "timestamp"},
		Embedding:    embedder,
		DocumentConverter: func(ctx context.Context, doc redis.Document) (*schema.Document, error) {
			return &schema.Document{
				ID:      doc.ID,
				Content: doc.Fields["content"],
				MetaData: map[string]any{
					"conversation_id": doc.Fields["conversation_id"],
					"role":            string(doc.Fields["role"]),
					"user_id":         doc.Fields["user_id"],
					"timestamp":       doc.Fields["timestamp"],
				},
			}, nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("初始化检索器失败: %w", err)
	}

	return &ConversationStore{
		redisClient: client,
		indexer:     idx,
		retriever:   ret,
		embedder:    embedder,
		keyPrefix:   prefix,
	}, nil
}

// 创建会话
func (s *ConversationStore) CreateConversation(ctx context.Context, conv *Conversation) error {
	if conv.ID == "" {
		return fmt.Errorf("会话ID不能为空")
	}
	if conv.UserID == "" {
		return fmt.Errorf("用户ID不能为空")
	}

	convKey := fmt.Sprintf("%s:conv:%s", s.keyPrefix, conv.ID)

	// 序列化 Conversation
	data, err := json.Marshal(conv)
	if err != nil {
		return fmt.Errorf("序列化元数据失败: %w", err)
	}

	// 使用管道操作，保证原子性
	pipe := s.redisClient.Pipeline()
	pipe.HSet(ctx, convKey, "data", data)
	pipe.Expire(ctx, convKey, ConversationExpiration)

	// 将会话添加到用户的会话列表
	userConvKey := fmt.Sprintf("%s:user:%s:conversations", s.keyPrefix, conv.UserID)
	pipe.SAdd(ctx, userConvKey, conv.ID)
	pipe.Expire(ctx, userConvKey, ConversationExpiration)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("创建会话失败: %w", err)
	}
	return nil
}

// 获取会话
func (s *ConversationStore) GetConversation(ctx context.Context, convID string) (*Conversation, error) {
	if convID == "" {
		return nil, fmt.Errorf("会话ID不能为空")
	}

	convKey := fmt.Sprintf("%s:conv:%s", s.keyPrefix, convID)
	data, err := s.redisClient.HGet(ctx, convKey, "data").Result()
	if err != nil {
		return nil, fmt.Errorf("获取会话失败: %w", err)
	}

	// 解析 Conversation
	var conv Conversation
	if err := json.Unmarshal([]byte(data), &conv); err != nil {
		return nil, fmt.Errorf("反序列化会话失败: %w", err)
	}
	return &conv, nil
}

// 删除会话
func (s *ConversationStore) DeleteConversation(ctx context.Context, convID string) error {
	if convID == "" {
		return fmt.Errorf("会话ID不能为空")
	}

	// 先获取会话信息以删除用户会话列表中的记录
	conv, err := s.GetConversation(ctx, convID)
	if err != nil {
		return fmt.Errorf("获取会话信息失败: %w", err)
	}
	if conv == nil {
		return fmt.Errorf("会话不存在: %s", convID)
	}

	// 获取会话的所有消息ID
	msgIDs, err := s.getConversationMessageIDs(ctx, convID)
	if err != nil {
		return fmt.Errorf("获取会话消息ID失败: %w", err)
	}

	// 使用管道操作，保证原子性
	pipe := s.redisClient.Pipeline()

	// 删除会话本身
	convKey := fmt.Sprintf("%s:conv:%s", s.keyPrefix, convID)
	pipe.Del(ctx, convKey)

	// 从用户会话列表中移除
	userConvKey := fmt.Sprintf("%s:user:%s:conversations", s.keyPrefix, conv.UserID)
	pipe.SRem(ctx, userConvKey, convID)

	// 删除会话消息索引
	convMsgKey := fmt.Sprintf("%s:conv:%s:messages", s.keyPrefix, convID)
	pipe.Del(ctx, convMsgKey)

	// 删除所有消息数据
	for _, msgID := range msgIDs {
		msgKey := fmt.Sprintf("%s:msg:%s", s.keyPrefix, msgID)
		pipe.Del(ctx, msgKey)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("删除会话失败: %w", err)
	}

	// 注意：向量索引中的文档无法直接删除，会在Redis过期后自动清理
	// 如果需要完全清理向量数据，可能需要额外的清理机制

	return nil
}

// 获取用户的所有会话
func (s *ConversationStore) GetUserConversations(ctx context.Context, userID string) ([]*Conversation, error) {
	if userID == "" {
		return nil, fmt.Errorf("用户ID不能为空")
	}

	userConvKey := fmt.Sprintf("%s:user:%s:conversations", s.keyPrefix, userID)
	convIDs, err := s.redisClient.SMembers(ctx, userConvKey).Result()
	if err != nil {
		return nil, fmt.Errorf("获取用户会话列表失败: %w", err)
	}

	var conversations []*Conversation
	for _, convID := range convIDs {
		conv, err := s.GetConversation(ctx, convID)
		if err != nil {
			continue // 跳过获取失败的会话
		}
		if conv != nil {
			conversations = append(conversations, conv)
		}
	}

	// 按更新时间倒序排列
	SortConversationsByTime(conversations)

	return conversations, nil
}

// 获取会话的所有消息
func (s *ConversationStore) GetConversationMessages(ctx context.Context, convID string) ([]*schema.Message, error) {
	if convID == "" {
		return nil, fmt.Errorf("会话ID不能为空")
	}

	// 获取会话的所有消息ID
	msgIDs, err := s.getConversationMessageIDs(ctx, convID)
	if err != nil {
		return nil, fmt.Errorf("获取会话消息ID失败: %w", err)
	}

	var messages []*ConversationMessage
	for _, msgID := range msgIDs {
		msg, err := s.getMessageByID(ctx, msgID)
		if err != nil {
			continue // 跳过获取失败的消息
		}
		messages = append(messages, msg)
	}

	return ToEinoMessages(SortMessagesByTime(messages)), nil
}

// 获取会话的所有消息ID
func (s *ConversationStore) getConversationMessageIDs(ctx context.Context, convID string) ([]string, error) {
	if convID == "" {
		return nil, fmt.Errorf("会话ID不能为空")
	}
	// 使用会话消息索引键
	convMsgKey := fmt.Sprintf("%s:conv:%s:messages", s.keyPrefix, convID)

	// 获取所有消息ID（使用Redis的SMEMBERS命令）
	msgIDs, err := s.redisClient.SMembers(ctx, convMsgKey).Result()
	if err != nil {
		return nil, fmt.Errorf("获取会话消息ID失败: %w", err)
	}

	return msgIDs, nil
}

// 获取单条消息
func (s *ConversationStore) getMessageByID(ctx context.Context, msgID string) (*ConversationMessage, error) {
	if msgID == "" {
		return nil, fmt.Errorf("消息ID不能为空")
	}

	msgKey := fmt.Sprintf("%s:msg:%s", s.keyPrefix, msgID)
	data, err := s.redisClient.HGet(ctx, msgKey, "data").Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("消息不存在: %s", msgID)
		}
		return nil, fmt.Errorf("获取消息失败: %w", err)
	}

	msg := &ConversationMessage{}
	if err := jsoniter.Unmarshal([]byte(data), &msg); err != nil {
		return nil, fmt.Errorf("解析消息失败: %w", err)
	}

	return msg, nil
}

// 保存单条消息
func (s *ConversationStore) SaveMessage(ctx context.Context, msg *ConversationMessage) error {
	if msg.ID == "" {
		return fmt.Errorf("消息ID不能为空")
	}
	if msg.ConversationID == "" {
		return fmt.Errorf("会话ID不能为空")
	}
	msg.Timestamp = time.Now()

	// 存储原始消息到Redis Hash
	msgKey := fmt.Sprintf("%s:msg:%s", s.keyPrefix, msg.ID)
	var msgValue []byte
	msgValue, err := jsoniter.Marshal(&msg)
	if err != nil {
		return fmt.Errorf("消息序列化失败: %w", err)
	}

	// 存储消息并设置过期时间
	pipe := s.redisClient.Pipeline()
	pipe.HSet(ctx, msgKey, "data", msgValue)
	pipe.Expire(ctx, msgKey, MessageExpiration)

	// 将会话消息ID添加到索引（用于后续获取会话的所有消息）
	convMsgKey := fmt.Sprintf("%s:conv:%s:messages", s.keyPrefix, msg.ConversationID)
	pipe.SAdd(ctx, convMsgKey, msg.ID)
	pipe.Expire(ctx, convMsgKey, MessageExpiration)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("存储消息失败: %w", err)
	}

	// 3. 将会话ID添加到用户会话列表
	userConvKey := fmt.Sprintf("%s:user:%s:conversations", s.keyPrefix, msg.UserID)
	if err := s.redisClient.SAdd(ctx, userConvKey, msg.ConversationID).Err(); err != nil {
		return fmt.Errorf("更新用户会话列表失败: %w", err)
	}

	// 4. 存储向量到索引器（用于语义搜索）
	doc := &schema.Document{
		ID:      msg.ID,
		Content: msg.Message.Content,
		MetaData: map[string]any{
			"conversation_id": msg.ConversationID,
			"role":            string(msg.Message.Role), // 将RoleType转换为字符串
			"user_id":         msg.UserID,
			"timestamp":       msg.Timestamp.Unix(),
		},
	}
	if _, err := s.indexer.Store(ctx, []*schema.Document{doc}); err != nil {
		return fmt.Errorf("存储向量失败: %w", err)
	}

	// 5. 更新会话最后活跃时间
	return s.UpdateConversationTime(ctx, msg.ConversationID)
}

// 删除单条消息
func (s *ConversationStore) DeleteMessage(ctx context.Context, msgID string) error {
	if msgID == "" {
		return fmt.Errorf("消息ID不能为空")
	}
	msgKey := fmt.Sprintf("%s:msg:%s", s.keyPrefix, msgID)
	msg, err := s.getMessageByID(ctx, msgID)
	if err != nil {
		return fmt.Errorf("获取消息失败，无法确定会话ID: %w", err)
	}
	convMsgKey := fmt.Sprintf("%sconv:%s:messages", s.keyPrefix, msg.ConversationID)

	// 从会话消息索引中移除
	if err := s.redisClient.SRem(ctx, convMsgKey, msgID).Err(); err != nil {
		return fmt.Errorf("从会话消息索引中移除失败: %w", err)
	}

	// 删除消息数据
	if err := s.redisClient.Del(ctx, msgKey).Err(); err != nil {
		return fmt.Errorf("删除消息数据失败: %w", err)
	}

	return nil
}

// 更新会话最后活跃时间
func (s *ConversationStore) UpdateConversationTime(ctx context.Context, convID string) error {
	if convID == "" {
		return fmt.Errorf("会话ID不能为空")
	}

	convKey := fmt.Sprintf("%s:conv:%s", s.keyPrefix, convID)

	// 检查会话是否存在
	exists, err := s.redisClient.Exists(ctx, convKey).Result()
	if err != nil {
		return fmt.Errorf("检查会话存在性失败: %w", err)
	}
	if exists == 0 {
		return fmt.Errorf("会话不存在: %s", convID)
	}

	// 更新最后活跃时间
	if err := s.redisClient.HSet(ctx, convKey, "update_time", time.Now().Unix()).Err(); err != nil {
		return fmt.Errorf("更新会话时间失败: %w", err)
	}
	return nil
}

// 更新会话标题
func (s *ConversationStore) UpdateConversationTitle(ctx context.Context, convID, title string) error {
	if convID == "" {
		return fmt.Errorf("会话ID不能为空")
	}
	if title == "" {
		return fmt.Errorf("标题不能为空")
	}

	convKey := fmt.Sprintf("%s:conv:%s", s.keyPrefix, convID)

	// 检查会话是否存在
	exists, err := s.redisClient.Exists(ctx, convKey).Result()
	if err != nil {
		return fmt.Errorf("检查会话存在性失败: %w", err)
	}
	if exists == 0 {
		return fmt.Errorf("会话不存在: %s", convID)
	}

	// 获取会话数据
	data, err := s.redisClient.HGet(ctx, convKey, "data").Result()
	if err != nil {
		return fmt.Errorf("获取会话数据失败: %w", err)
	}

	// 解析会话数据
	var conv Conversation
	if err = jsoniter.Unmarshal([]byte(data), &conv); err != nil {
		return fmt.Errorf("解析会话数据失败: %w", err)
	}

	// 更新标题
	conv.Title = title
	conv.UpdateTime = time.Now()

	// 序列化更新后的会话数据
	updatedData, err := jsoniter.Marshal(&conv)
	if err != nil {
		return fmt.Errorf("序列化会话数据失败: %w", err)
	}

	// 保存更新后的会话数据
	if err := s.redisClient.HSet(ctx, convKey, "data", updatedData).Err(); err != nil {
		return fmt.Errorf("更新会话标题失败: %w", err)
	}

	return nil
}

// 生成文本向量 (暂时不使用)
func (s *ConversationStore) GenerateVector(ctx context.Context, text string) ([]float32, error) {
	// 使用Ark嵌入组件生成向量
	embeddings, err := s.embedder.EmbedStrings(ctx, []string{text})
	if err != nil {
		return nil, fmt.Errorf("嵌入生成失败: %w", err)
	}

	if len(embeddings) == 0 || len(embeddings[0]) == 0 {
		return nil, fmt.Errorf("生成的向量为空")
	}

	// 转换float64到float32
	float64Vec := embeddings[0]
	float32Vec := make([]float32, len(float64Vec))
	for i, val := range float64Vec {
		float32Vec[i] = float32(val)
	}

	return float32Vec, nil
}
