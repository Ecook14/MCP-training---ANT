package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"cli-go-pro/mcp_client"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/mark3labs/mcp-go/mcp"
)

type CliChat struct {
	*Chat
	docClient *mcpclient.MCPClient
}

func NewCliChat(docClient *mcpclient.MCPClient, clients map[string]*mcpclient.MCPClient, claudeService *Claude) *CliChat {
	chat := NewChat(claudeService, clients)
	return &CliChat{
		Chat:      chat,
		docClient: docClient,
	}
}

func (c *CliChat) ListPrompts(ctx context.Context) ([]mcp.Prompt, error) {
	return c.docClient.ListPrompts(ctx)
}

func (c *CliChat) ListDocsIDs(ctx context.Context) ([]string, error) {
	res, err := c.docClient.ReadResource(ctx, "docs://documents")
	if err != nil {
		return nil, err
	}
	var docIDs []string
	if len(res.Contents) > 0 {
		if textRes, ok := res.Contents[0].(mcp.TextResourceContents); ok {
			json.Unmarshal([]byte(textRes.Text), &docIDs)
		}
	}
	return docIDs, nil
}

func (c *CliChat) GetDocContent(ctx context.Context, docID string) (string, error) {
	res, err := c.docClient.ReadResource(ctx, fmt.Sprintf("docs://documents/%s", docID))
	if err != nil {
		return "", err
	}
	if len(res.Contents) > 0 {
		if textRes, ok := res.Contents[0].(mcp.TextResourceContents); ok {
			return textRes.Text, nil
		}
	}
	return "", fmt.Errorf("could not read content format")
}

func (c *CliChat) GetPrompt(ctx context.Context, command string, docID string) (*mcp.GetPromptResult, error) {
	args := map[string]string{"doc_id": docID}
	return c.docClient.GetPrompt(ctx, command, args)
}

func (c *CliChat) extractResources(ctx context.Context, query string) (string, error) {
	words := strings.Fields(query)
	var mentions []string
	for _, word := range words {
		if strings.HasPrefix(word, "@") {
			mentions = append(mentions, word[1:])
		}
	}

	docIDs, err := c.ListDocsIDs(ctx)
	if err != nil {
		return "", err
	}

	docMap := make(map[string]bool)
	for _, id := range docIDs {
		docMap[id] = true
	}

	var addedResources strings.Builder
	for _, mention := range mentions {
		if docMap[mention] {
			content, err := c.GetDocContent(ctx, mention)
			if err == nil {
				addedResources.WriteString(fmt.Sprintf("\n<document id=\"%s\">\n%s\n</document>\n", mention, content))
			}
		}
	}

	return addedResources.String(), nil
}

func (c *CliChat) processCommand(ctx context.Context, query string) (bool, error) {
	if !strings.HasPrefix(query, "/") {
		return false, nil
	}

	words := strings.Fields(query)
	if len(words) < 2 {
		// Just a slash without sufficient args
		return false, nil
	}

	command := strings.TrimPrefix(words[0], "/")
	docID := words[1]

	promptRes, err := c.GetPrompt(ctx, command, docID)
	if err != nil {
		return false, err
	}

	// Convert prompt messages to anthropic message params
	var blocks []anthropic.ContentBlockParamUnion
	for _, msg := range promptRes.Messages {
		if textContent, ok := msg.Content.(mcp.TextContent); ok {
			blocks = append(blocks, anthropic.NewTextBlock(textContent.Text))
		}
	}

	if len(blocks) > 0 {
		c.messages = c.claudeService.AddUserMessageBlocks(c.messages, blocks)
		return true, nil
	}
	return false, nil
}

func (c *CliChat) ProcessQuery(ctx context.Context, query string) error {
	handled, err := c.processCommand(ctx, query)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}

	addedResources, err := c.extractResources(ctx, query)
	if err != nil {
		fmt.Printf("Warning tracking resources: %v\n", err)
	}

	prompt := fmt.Sprintf(`
The user has a question:
<query>
%s
</query>

The following context may be useful in answering their question:
<context>
%s
</context>

Note the user's query might contain references to documents like "@report.docx". The "@" is only
included as a way of mentioning the doc. The actual name of the document would be "report.docx".
If the document content is included in this prompt, you don't need to use an additional tool to read the document.
Answer the user's question directly and concisely. Start with the exact information they need. 
Don't refer to or mention the provided context in any way - just use it to inform your answer.
`, query, addedResources)

	c.messages = c.claudeService.AddUserMessage(c.messages, prompt)
	return nil
}

// Override Run
func (c *CliChat) Run(ctx context.Context, query string) (string, error) {
	c.ProcessQuery(ctx, query)
	return c.Chat.Run(ctx, query)
}
