package agent

import (
	"context"
	"fmt"
	"rag_demo/internal/config"

	mcpp "github.com/cloudwego/eino-ext/components/tool/mcp"
	"github.com/cloudwego/eino/components/tool"
	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

type McpToolsManager struct {
	client *client.Client
}

func NewMcpClient(ctx context.Context, config *config.Config) (*McpToolsManager, error) {
	mcpClient, err := client.NewStdioMCPClient(
		config.MCP.ServerPath,
		config.MCP.ServerArgs,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create MCP client: %w", err)
	}

	initRequest := mcp.InitializeRequest{}
	initRequest.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initRequest.Params.ClientInfo = mcp.Implementation{
		Name:    "rag-demo-client",
		Version: "1.0.0",
	}
	_, err = mcpClient.Initialize(ctx, initRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize MCP client: %w", err)
	}
	return &McpToolsManager{client: mcpClient}, nil
}

func (m *McpToolsManager) GetTools(ctx context.Context) ([]tool.BaseTool, error) {
	tools, err := mcpp.GetTools(ctx, &mcpp.Config{Cli: m.client})
	if err != nil {
		return nil, fmt.Errorf("failed to get tools: %w", err)
	}
	return tools, nil
}

func (m *McpToolsManager) GetTool(ctx context.Context, name string) (tool.BaseTool, error) {
	tools, err := m.GetTools(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tools: %w", err)
	}
	for _, t := range tools {
		info, err := t.Info(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get tool info: %w", err)
		}
		if info.Name == name {
			return t, nil
		}
	}
	return nil, fmt.Errorf("tool %s not found", name)
}
