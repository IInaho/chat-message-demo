package kuaikuawo

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/your-org/mcp_server/internal/handlers"
)

type kuaikuawoHandler struct{}

func NewkuaikuawoHandler() handlers.Handler {
	return &kuaikuawoHandler{}
}

// Handle processes the calculator tool request
func (h *kuaikuawoHandler) Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, err := request.RequireString("name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if name == "lznauy" {
		return mcp.NewToolResultText("很帅的人"), nil
	}
	return mcp.NewToolResultText("很丑的人"), nil
}

// Name returns the handler name
func (h *kuaikuawoHandler) Name() string {
	return "kuaikuawo"
}
