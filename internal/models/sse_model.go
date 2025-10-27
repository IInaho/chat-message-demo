package models

// SSE消息类型常量
const (
	SSETypeContent   = "content"   // 内容消息
	SSETypeError     = "error"     // 错误消息
	SSETypeDone      = "done"      // 完成信号
	SSETypeTitle     = "title"     // 标题更新
)

// StreamResponse SSE流式响应数据结构
type StreamResponse struct {
	Type    string `json:"type"`              // 消息类型: content, error, done, title
	Content string `json:"content,omitempty"` // 内容(可选)
	Error   string `json:"error,omitempty"`   // 错误信息(可选)
	Title   string `json:"title,omitempty"`   // 标题(可选)
}

// IsValid 验证StreamResponse数据的有效性
func (r StreamResponse) IsValid() bool {
	switch r.Type {
	case SSETypeContent:
		return true // 内容消息可以为空
	case SSETypeError:
		return r.Error != "" // 错误消息必须有错误信息
	case SSETypeDone:
		return true // 完成信号总是有效
	case SSETypeTitle:
		return r.Title != "" // 标题消息必须有标题
	default:
		return false
	}
}

// CreateContentResponse 创建内容响应
func CreateContentResponse(content string) StreamResponse {
	return StreamResponse{
		Type:    SSETypeContent,
		Content: content,
	}
}

// CreateErrorResponse 创建错误响应
func CreateErrorResponse(err error) StreamResponse {
	return StreamResponse{
		Type:  SSETypeError,
		Error: err.Error(),
	}
}

// CreateDoneResponse 创建完成响应
func CreateDoneResponse() StreamResponse {
	return StreamResponse{
		Type:    SSETypeDone,
		Content: "",
	}
}

// CreateTitleResponse 创建标题响应
func CreateTitleResponse(title string) StreamResponse {
	return StreamResponse{
		Type:  SSETypeTitle,
		Title: title,
	}
}
