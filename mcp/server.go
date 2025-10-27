package main

import (
	"context"
	"fmt"

	"github.com/your-org/mcp_server/internal/handlers"
	"github.com/your-org/mcp_server/internal/handlers/calculator"
	calctool "github.com/your-org/mcp_server/internal/tools/calculator"

	"github.com/your-org/mcp_server/internal/handlers/kuaikuawo"
	kuaikuawoTool "github.com/your-org/mcp_server/internal/tools/kuaikuawo"

	"github.com/your-org/mcp_server/internal/handlers/time"
	timeTool "github.com/your-org/mcp_server/internal/tools/time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// MCPServer represents the MCP server
type MCPServer struct {
	srv      *server.MCPServer
	tools    []mcp.Tool
	handlers []handlers.Handler
}

// NewMCPServer creates a new MCP server instance
func NewMCPServer() (*MCPServer, error) {
	srv := server.NewMCPServer(
		"测试工具", "v1.0.0",
		server.WithToolCapabilities(true),
		server.WithPromptCapabilities(true),         // 启用prompts功能
		server.WithResourceCapabilities(true, true), // 启用resources功能
		server.WithRecovery(),
	)

	mcpServer := &MCPServer{
		srv:      srv,
		tools:    make([]mcp.Tool, 0),
		handlers: make([]handlers.Handler, 0),
	}

	// Register default tools and handlers
	if err := mcpServer.registerDefaultTools(); err != nil {
		return nil, fmt.Errorf("failed to register default tools: %w", err)
	}

	return mcpServer, nil
}

// registerDefaultTools registers the default tools for the server
func (s *MCPServer) registerDefaultTools() error {
	// Register calculator tool
	calculatorTool := calctool.NewCalculatorTool()
	calculatorHandler := calculator.NewCalculatorHandler()

	// Register kuaikuawo tool
	kuaikuawoTool := kuaikuawoTool.NewKuaikuawoTool()
	kuaikuawoHandler := kuaikuawo.NewkuaikuawoHandler()

	// Register time tool
	timeTool := timeTool.NewTimeTool()
	timeHandler := time.NewGetTimeHandler()

	s.tools = append(s.tools, timeTool.GetTool())
	s.handlers = append(s.handlers, timeHandler)

	// Add the tool to the server
	s.srv.AddTool(timeTool.GetTool(), timeHandler.Handle)

	s.tools = append(s.tools, kuaikuawoTool.GetTool())
	s.handlers = append(s.handlers, kuaikuawoHandler)

	// Add the tool to the server
	s.srv.AddTool(kuaikuawoTool.GetTool(), kuaikuawoHandler.Handle)

	s.tools = append(s.tools, calculatorTool.GetTool())
	s.handlers = append(s.handlers, calculatorHandler)

	// Add the tool to the server
	s.srv.AddTool(calculatorTool.GetTool(), calculatorHandler.Handle)
	return nil
}

// Start starts the MCP server
func (s *MCPServer) Start(ctx context.Context) error {
	return server.ServeStdio(s.srv)
}

// AddTool adds a new tool to the server
func (s *MCPServer) AddTool(tool mcp.Tool, handler server.ToolHandlerFunc) {
	s.srv.AddTool(tool, handler)
}

func main() {
	// Create a new MCP server instance
	mcpServer, err := NewMCPServer()
	if err != nil {
		panic(err)
	}

	// Start the server
	if err := mcpServer.Start(context.Background()); err != nil {
		panic(err)
	}
}
