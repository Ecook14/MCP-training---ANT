package core

import (
	"context"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

type Claude struct {
	client *anthropic.Client
	model  string
}

func NewClaude(model string) *Claude {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	client := anthropic.NewClient(option.WithAPIKey(apiKey))
	return &Claude{
		client: client,
		model:  model,
	}
}

func (c *Claude) AddUserMessage(messages []anthropic.MessageParam, content string) []anthropic.MessageParam {
	return append(messages, anthropic.NewUserMessage(anthropic.NewTextBlock(content)))
}

func (c *Claude) AddUserMessageBlocks(messages []anthropic.MessageParam, blocks []anthropic.ContentBlockParamUnion) []anthropic.MessageParam {
	return append(messages, anthropic.MessageParam{
		Role:    anthropic.F(anthropic.MessageParamRoleUser),
		Content: anthropic.F(blocks),
	})
}

func (c *Claude) AddAssistantMessage(messages []anthropic.MessageParam, msg *anthropic.Message) []anthropic.MessageParam {
	var blocks []anthropic.ContentBlockParamUnion
	for _, block := range msg.Content {
		if block.Type == anthropic.ContentBlockTypeText {
			blocks = append(blocks, anthropic.NewTextBlock(block.Text))
		} else if block.Type == anthropic.ContentBlockTypeToolUse {
			blocks = append(blocks, anthropic.ToolUseBlockParam{
				Type:  anthropic.F(anthropic.ToolUseBlockParamTypeToolUse),
				ID:    anthropic.F(block.ID),
				Name:  anthropic.F(block.Name),
				Input: anthropic.F[interface{}](block.Input),
			})
		}
	}
	return append(messages, anthropic.MessageParam{
		Role:    anthropic.F(anthropic.MessageParamRoleAssistant),
		Content: anthropic.F(blocks),
	})
}

func (c *Claude) TextFromMessage(msg *anthropic.Message) string {
	text := ""
	for _, block := range msg.Content {
		if block.Type == anthropic.ContentBlockTypeText {
			if text != "" {
				text += "\n"
			}
			text += block.Text
		}
	}
	return text
}

func (c *Claude) Chat(ctx context.Context, messages []anthropic.MessageParam, tools []anthropic.ToolParam) (*anthropic.Message, error) {
	params := anthropic.MessageNewParams{
		Model:     anthropic.F(c.model),
		MaxTokens: anthropic.F(int64(8000)),
		Messages:  anthropic.F(messages),
	}
	if len(tools) > 0 {
		params.Tools = anthropic.F(tools)
	}

	return c.client.Messages.New(ctx, params)
}
