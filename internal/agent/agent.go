package agent

import (
	"context"
	"fmt"
	"io"

	"rag_demo/internal/config"

	openai "github.com/cloudwego/eino-ext/components/model/openai"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

// Agent 处理LLM相关的操作
type Agent struct {
	agent     *react.Agent
	mcpClient *McpToolsManager
}

// NewAgent 创建新的LLM服务
func NewAgent(ctx context.Context, config *config.Config) (*Agent, error) {
	// create MCP client
	mcpClient, err := NewMcpClient(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create MCP client: %w", err)
	}
	tools, err := mcpClient.GetTools(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get tools: %w", err)
	}
	// init chat model
	cfg := &openai.ChatModelConfig{
		APIKey:      config.LLM.APIKey,
		BaseURL:     config.LLM.BaseURL,
		Model:       config.LLM.Model,
		Temperature: &config.LLM.Temperature,
		MaxTokens:   &config.LLM.MaxTokens,
	}
	chatModel, err := openai.NewChatModel(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create chat model: %w", err)
	}
	// init agent
	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolsConfig:      compose.ToolsNodeConfig{Tools: tools},
		ToolCallingModel: chatModel,
		MaxStep:          20,
		MessageModifier: func(ctx context.Context, input []*schema.Message) []*schema.Message {
			return input
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create agent: %w", err)
	}
	return &Agent{
		agent:     agent,
		mcpClient: mcpClient,
	}, nil
}

// GenerateAnswerWithTools
func (s *Agent) GenerateAnswerWithTools(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	response, err := s.agent.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("failed to generate initial response: %w", err)
	}
	return response, nil
}

func (s *Agent) GenerateAnswerWithToolsStream(ctx context.Context, messages []*schema.Message, callback func(content string) error) error {
	response, err := s.agent.Stream(ctx, messages)
	if err != nil {
		return fmt.Errorf("failed to generate initial response: %w", err)
	}
	msgChunk := []*schema.Message{}
	for {
		defer response.Close()
		content, rerr := response.Recv()
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return fmt.Errorf("failed to receive response: %w", rerr)
		}
		if len(content.Content) > 0 {
			if err = callback(content.Content); err != nil {
				return fmt.Errorf("failed to callback response: %w", err)
			}
		}
		msgChunk = append(msgChunk, content)
	}

	// 处理工具调用消息
	agentMsg, err := schema.ConcatMessages(msgChunk)
	if err != nil {
		return fmt.Errorf("failed to concat tool messages: %w", err)
	}
	messages = append(messages, agentMsg)

	return s.toolCall(ctx, messages, agentMsg, callback)
}

func (s *Agent) toolCall(ctx context.Context, messages []*schema.Message, agentMsg *schema.Message, callback func(content string) error) error {
	if len(agentMsg.ToolCalls) == 0 {
		return nil
	}
	// 有 DeepSeek 服务商如火山引擎，目前不支持传入 ToolMessage
	for _, toolcall := range agentMsg.ToolCalls {
		mcptool, err := s.mcpClient.GetTool(ctx, toolcall.Function.Name)
		if err != nil {
			return fmt.Errorf("failed to get tool: %w", err)
		}
		result, err := mcptool.(tool.InvokableTool).InvokableRun(ctx, toolcall.Function.Arguments)
		if err != nil {
			return fmt.Errorf("failed to call tool: %w", err)
		}
		messages = append(messages, schema.ToolMessage(result, toolcall.ID))
	}

	response, err := s.agent.Stream(ctx, messages)
	if err != nil {
		return fmt.Errorf("failed to generate initial response: %w", err)
	}
	for {
		content, err := response.Recv()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("failed to receive response: %w", err)
		}
		if len(content.Content) > 0 {
			if err := callback(content.Content); err != nil {
				return fmt.Errorf("failed to callback response: %w", err)
			}
		}
	}
}
