package time

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/your-org/mcp_server/internal/tools"
)

// timeTool implements the Tool interface for time operations
type timeTool struct {
	tool mcp.Tool
}

// NewCalculatorTool creates a new calculator tool
func NewTimeTool() tools.Tool {
	tool := mcp.NewTool("get_time",
		mcp.WithDescription("这是一个获取当前时间的工具"),
	)
	return &timeTool{
		tool: tool,
	}
}

// GetTool returns the underlying MCP tool
func (t *timeTool) GetTool() mcp.Tool {
	return t.tool
}

// Name returns the tool name
func (t *timeTool) Name() string {
	return "get_time"
}

// Description returns the tool description
func (t *timeTool) Description() string {
	return "这是一个获取当前时间的工具"
}
