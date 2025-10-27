package store

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"hash/fnv"
	"math"
	"strings"

	"github.com/cloudwego/eino/components/embedding"
)

// SimpleEmbedder 简易本地嵌入器，用于测试和开发环境
type SimpleEmbedder struct {
	dimension int
}

// NewSimpleEmbedder 创建简易嵌入器
func NewSimpleEmbedder(dimension int) embedding.Embedder {
	if dimension <= 0 {
		dimension = 384 // 默认维度，与all-MiniLM-L6-v2模型一致
	}
	return &SimpleEmbedder{dimension: dimension}
}

// EmbedStrings 实现嵌入接口
func (e *SimpleEmbedder) EmbedStrings(ctx context.Context, texts []string, opts ...embedding.Option) ([][]float64, error) {
	results := make([][]float64, len(texts))

	for i, text := range texts {
		vector := e.generateVector(text)
		results[i] = vector
	}

	return results, nil
}

// generateVector 生成文本向量（基于简单的哈希和数学变换）
func (e *SimpleEmbedder) generateVector(text string) []float64 {
	if text == "" {
		return make([]float64, e.dimension)
	}

	// 1. 文本预处理
	text = strings.ToLower(strings.TrimSpace(text))
	words := strings.Fields(text)

	// 2. 生成基础向量
	vector := make([]float64, e.dimension)

	// 使用多种哈希函数生成特征
	for i := 0; i < e.dimension; i++ {
		// FNV哈希
		hash1 := fnv.New32a()
		hash1.Write([]byte(text))
		hash1.Write([]byte{byte(i)})
		val1 := float64(hash1.Sum32())

		// SHA256哈希
		hash2 := sha256.Sum256([]byte(text + string(rune(i))))
		val2 := float64(binary.BigEndian.Uint64(hash2[:8]))

		// 词频加权
		wordWeight := e.calculateWordWeight(words, i)

		// 位置编码（类似Transformer的位置编码）
		posEncoding := e.positionalEncoding(i)

		// 组合特征
		vector[i] = (val1 + val2) / (2.0 * math.MaxUint32) * wordWeight * posEncoding

		// 归一化到[-1, 1]范围
		if vector[i] > 1.0 {
			vector[i] = 1.0
		} else if vector[i] < -1.0 {
			vector[i] = -1.0
		}
	}

	// 3. 向量归一化
	return e.normalizeVector(vector)
}

// calculateWordWeight 计算词频权重
func (e *SimpleEmbedder) calculateWordWeight(words []string, dimension int) float64 {
	if len(words) == 0 {
		return 1.0
	}

	// 简单的词频统计
	wordCount := make(map[string]int)
	for _, word := range words {
		wordCount[word]++
	}

	// 基于维度的权重计算
	if dimension < len(words) {
		word := words[dimension%len(words)]
		return 1.0 + float64(wordCount[word])/float64(len(words))
	}

	return 1.0
}

// positionalEncoding 位置编码
func (e *SimpleEmbedder) positionalEncoding(pos int) float64 {
	// 使用正弦位置编码
	divisor := math.Pow(10000, float64(pos)/float64(e.dimension))
	return math.Sin(float64(pos) / divisor)
}

// normalizeVector 向量归一化
func (e *SimpleEmbedder) normalizeVector(vector []float64) []float64 {
	// 计算L2范数
	var norm float64
	for _, val := range vector {
		norm += val * val
	}
	norm = math.Sqrt(norm)

	// 避免除零
	if norm < 1e-10 {
		norm = 1.0
	}

	// 归一化
	result := make([]float64, len(vector))
	for i, val := range vector {
		result[i] = val / norm
	}

	return result
}

// GetDimension 获取向量维度
func (e *SimpleEmbedder) GetDimension() int {
	return e.dimension
}
