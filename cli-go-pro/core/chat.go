package core

import (
	"context"
	"fmt"
	"cli-go-pro/mcp_client"

	"github.com/anthropics/anthropic-sdk-go"
)

type Chat struct {
	claudeService *Claude
	clients       map[string]*mcpclient.MCPClient
	messages      []anthropic.MessageParam
}

func NewChat(claudeService *Claude, clients map[string]*mcpclient.MCPClient) *Chat {
	return &Chat{
		claudeService: claudeService,
		clients:       clients,
		messages:      []anthropic.MessageParam{},
	}
}

func (c *Chat) ProcessQuery(query string) {
	c.messages = c.claudeService.AddUserMessage(c.messages, query)
}

func (c *Chat) Run(ctx context.Context, query string) (string, error) {
	tm := &ToolManager{}
	allTools, err := tm.GetAllTools(ctx, c.clients)
	if err != nil {
		fmt.Printf("Warning: failed to get tools: %v\n", err)
	}

	for {
		response, err := c.claudeService.Chat(ctx, c.messages, allTools)
		if err != nil {
			return "", err
		}

		c.messages = c.claudeService.AddAssistantMessage(c.messages, response)

		if response.StopReason == "tool_use" {
			// Print intermediate text if there is any before the tool use
			text := c.claudeService.TextFromMessage(response)
			if text != "" {
				fmt.Println(text)
			}

			toolResultBlocks, err := tm.ExecuteToolRequests(ctx, c.clients, response)
			if err != nil {
				return "", err
			}

			c.messages = c.claudeService.AddUserMessageBlocks(c.messages, toolResultBlocks)
		} else {
			return c.claudeService.TextFromMessage(response), nil
		}
	}
}
