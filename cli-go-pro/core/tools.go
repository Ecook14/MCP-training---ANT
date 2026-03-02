package core

import (
	"context"
	"encoding/json"
	"fmt"

	"cli-go-pro/mcp_client"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/mark3labs/mcp-go/mcp"
)

type ToolManager struct{}

func (tm *ToolManager) GetAllTools(ctx context.Context, clients map[string]*mcpclient.MCPClient) ([]anthropic.ToolParam, error) {
	var tools []anthropic.ToolParam

	for _, client := range clients {
		mcpTools, err := client.ListTools(ctx)
		if err != nil {
			continue
		}

		for _, t := range mcpTools {
			tools = append(tools, anthropic.ToolParam{
				Name:        anthropic.F(t.Name),
				Description: anthropic.F(t.Description),
				InputSchema: anthropic.F[interface{}](t.InputSchema),
			})
		}
	}

	return tools, nil
}

func (tm *ToolManager) findClientWithTool(ctx context.Context, clients map[string]*mcpclient.MCPClient, toolName string) *mcpclient.MCPClient {
	for _, client := range clients {
		mcpTools, err := client.ListTools(ctx)
		if err != nil {
			continue
		}
		for _, t := range mcpTools {
			if t.Name == toolName {
				return client
			}
		}
	}
	return nil
}

func (tm *ToolManager) ExecuteToolRequests(ctx context.Context, clients map[string]*mcpclient.MCPClient, msg *anthropic.Message) ([]anthropic.ContentBlockParamUnion, error) {
	var results []anthropic.ContentBlockParamUnion

	for _, block := range msg.Content {
		if block.Type == anthropic.ContentBlockTypeToolUse {
			client := tm.findClientWithTool(ctx, clients, block.Name)

			var resultBlocks []anthropic.ToolResultBlockParamContentUnion

			if client == nil {
				// Tool not found error
				resultBlocks = append(resultBlocks, anthropic.NewTextBlock("Could not find that tool"))
				results = append(results, anthropic.ToolResultBlockParam{
					Type:      anthropic.F(anthropic.ToolResultBlockParamTypeToolResult),
					ToolUseID: anthropic.F(block.ID),
					IsError:   anthropic.F(true),
					Content:   anthropic.F(resultBlocks),
				})
				continue
			}

			// Call tool
			var inputArgs map[string]interface{}
			json.Unmarshal(block.Input, &inputArgs)

			toolRes, err := client.CallTool(ctx, block.Name, inputArgs)
			isError := false
			contentStr := ""

			if err != nil {
				isError = true
				contentStr = fmt.Sprintf("Error executing tool: %v", err)
			} else {
				if toolRes.IsError {
					isError = true
				}
				// Extract contents
				var texts []string
				for _, item := range toolRes.Content {
					if textContent, ok := item.(mcp.TextContent); ok {
						texts = append(texts, textContent.Text)
					}
				}
				bytes, _ := json.Marshal(texts)
				contentStr = string(bytes)
			}

			resultBlocks = append(resultBlocks, anthropic.NewTextBlock(contentStr))

			results = append(results, anthropic.ToolResultBlockParam{
				Type:      anthropic.F(anthropic.ToolResultBlockParamTypeToolResult),
				ToolUseID: anthropic.F(block.ID),
				IsError:   anthropic.F(isError),
				Content:   anthropic.F(resultBlocks),
			})
		}
	}

	return results, nil
}
