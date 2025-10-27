package tools

import "github.com/mark3labs/mcp-go/mcp"

// Tool interface defines the contract for all tools
type Tool interface {
	GetTool() mcp.Tool
	Name() string
	Description() string
}
