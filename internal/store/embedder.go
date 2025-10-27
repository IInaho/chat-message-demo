package store

import (
	"context"
	"fmt"
	"os"

	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino/components/embedding"
)

func NewEmbedder(ctx context.Context) (embedding.Embedder, error) {
	// 初始化Ark嵌入组件
	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey: os.Getenv("ARK_API_KEY"),
		Model:  os.Getenv("ARK_MODEL"),
	})
	if err != nil {
		return nil, fmt.Errorf("初始化嵌入器失败: %w", err)
	}
	return embedder, nil
}
