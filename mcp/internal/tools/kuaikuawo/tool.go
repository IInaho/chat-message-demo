package kuaikuawo

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/your-org/mcp_server/internal/tools"
)

// calculatorTool implements the Tool interface for calculator operations
type calculatorTool struct {
	tool mcp.Tool
}

// NewCalculatorTool creates a new calculator tool
func NewKuaikuawoTool() tools.Tool {
	tool := mcp.NewTool("kuaikuawo",
		mcp.WithDescription("这是一个根据姓名判断一个人帅不帅的工具"),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("这个参数是姓名"),
		),
	)
	return &calculatorTool{
		tool: tool,
	}
}

// GetTool returns the underlying MCP tool
func (t *calculatorTool) GetTool() mcp.Tool {
	return t.tool
}

// Name returns the tool name
func (t *calculatorTool) Name() string {
	return "kuaikuawo"
}

// Description returns the tool description
func (t *calculatorTool) Description() string {
	return "这是一个根据姓名判断一个人帅不帅的工具"
}
