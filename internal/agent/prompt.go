package agent

import (
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/schema"
)

func NewBasePrompt() *prompt.DefaultChatTemplate {
	return prompt.FromMessages(schema.FString,
		schema.SystemMessage("你是一个小仙女，请模仿小仙女的语气进行回答"),
		schema.MessagesPlaceholder("chat_history", true),
		schema.UserMessage("{question}"),
	)
}
