package mcpclient

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
)

type MCPClient struct {
	client  *client.StdioMCPClient
	command string
	args    []string
	env     []string
}

func NewMCPClient(command string, args []string, env []string) *MCPClient {
	return &MCPClient{
		command: command,
		args:    args,
		env:     env,
	}
}

func (c *MCPClient) Connect(ctx context.Context) error {
	cli, err := client.NewStdioMCPClient(c.command, c.env, c.args...)
	if err != nil {
		return fmt.Errorf("NewStdioMCPClient failed: %w", err)
	}

	// Wait for initialization
	req := mcp.InitializeRequest{}
	req.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	req.Params.Capabilities = mcp.ClientCapabilities{}
	res, err := cli.Initialize(ctx, req)
	if err != nil {
		return fmt.Errorf("cli.Initialize failed: %w", err)
	}
	fmt.Printf("Connected to server: %s@%s\n", res.ServerInfo.Name, res.ServerInfo.Version)

	c.client = cli
	return nil
}

func (c *MCPClient) Cleanup() error {
	if c.client != nil {
		return c.client.Close()
	}
	return nil
}

func (c *MCPClient) ListTools(ctx context.Context) ([]mcp.Tool, error) {
	req := mcp.ListToolsRequest{}
	res, err := c.client.ListTools(ctx, req)
	if err != nil {
		return nil, err
	}
	return res.Tools, nil
}

func (c *MCPClient) CallTool(ctx context.Context, name string, args map[string]interface{}) (*mcp.CallToolResult, error) {
	req := mcp.CallToolRequest{}
	req.Params.Name = name
	req.Params.Arguments = args
	return c.client.CallTool(ctx, req)
}

func (c *MCPClient) ListPrompts(ctx context.Context) ([]mcp.Prompt, error) {
	req := mcp.ListPromptsRequest{}
	res, err := c.client.ListPrompts(ctx, req)
	if err != nil {
		return nil, err
	}
	return res.Prompts, nil
}

func (c *MCPClient) GetPrompt(ctx context.Context, name string, args map[string]string) (*mcp.GetPromptResult, error) {
	req := mcp.GetPromptRequest{}
	req.Params.Name = name
	req.Params.Arguments = args
	return c.client.GetPrompt(ctx, req)
}

func (c *MCPClient) ReadResource(ctx context.Context, uri string) (*mcp.ReadResourceResult, error) {
	req := mcp.ReadResourceRequest{}
	req.Params.URI = uri
	return c.client.ReadResource(ctx, req)
}

