package time

import (
	"context"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/your-org/mcp_server/internal/handlers"
)

type GetTime struct{}

func NewGetTimeHandler() handlers.Handler {
	return &GetTime{}
}

// Handle processes the calculator tool request
func (h *GetTime) Handle(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return mcp.NewToolResultText(time.Now().Format(time.RFC3339)), nil
}

// Name returns the handler name
func (h *GetTime) Name() string {
	return "get_time"
}
