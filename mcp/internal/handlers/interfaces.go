package handlers

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
)

// Handler interface defines the contract for all handlers
type Handler interface {
	Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error)
	Name() string
}
