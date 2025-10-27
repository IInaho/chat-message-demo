package calculator

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/your-org/mcp_server/internal/tools"
)

// calculatorTool implements the Tool interface for calculator operations
type calculatorTool struct {
	tool mcp.Tool
}

// NewCalculatorTool creates a new calculator tool
func NewCalculatorTool() tools.Tool {
	tool := mcp.NewTool("calculate",
		mcp.WithDescription("Perform basic arithmetic operations"),
		mcp.WithString("operation",
			mcp.Required(),
			mcp.Description("The operation to perform (add, subtract, multiply, divide)"),
			mcp.Enum("add", "subtract", "multiply", "divide"),
		),
		mcp.WithNumber("x",
			mcp.Required(),
			mcp.Description("First number"),
		),
		mcp.WithNumber("y",
			mcp.Required(),
			mcp.Description("Second number"),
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
	return "calculate"
}

// Description returns the tool description
func (t *calculatorTool) Description() string {
	return "Perform basic arithmetic operations"
}
