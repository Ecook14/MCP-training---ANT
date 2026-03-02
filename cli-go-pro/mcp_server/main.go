package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var docs = map[string]string{
	"deposition.md":   "This deposition covers the testimony of Angela Smith, P.E.",
	"report.pdf":      "The report details the state of a 20m condenser tower.",
	"financials.docx": "These financials outline the project's budget and expenditures.",
	"outlook.pdf":     "This document presents the projected future performance of the system.",
	"plan.md":         "The plan outlines the steps for the project's implementation.",
	"spec.txt":        "These specifications define the technical requirements for the equipment.",
}

func main() {
	// Create MCP server
	s := server.NewMCPServer("DocumentMCP", "1.0.0")

	// Resource: List all document IDs
	s.AddResource(mcp.NewResource("docs://documents", "List of all document IDs"),
		func(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			keys := make([]string, 0, len(docs))
			for k := range docs {
				keys = append(keys, k)
			}
			data, _ := json.Marshal(keys)
			return []mcp.ResourceContents{
				mcp.TextResourceContents{
					URI:      request.Params.URI,
					MIMEType: "application/json",
					Text:     string(data),
				},
			}, nil
		},
	)

	// Resource: Get specific document content (using URI template)
	s.AddResourceTemplate(mcp.NewResourceTemplate("docs://documents/{id}", "Specific Document Content"),
		func(ctx context.Context, request mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
			uri := request.Params.URI
			parts := strings.Split(uri, "/")
			if len(parts) == 0 {
				return nil, fmt.Errorf("invalid uri")
			}
			docID := parts[len(parts)-1]

			content, ok := docs[docID]
			if !ok {
				return nil, fmt.Errorf("document sequence not found: %s", docID)
			}

			return []mcp.ResourceContents{
				mcp.TextResourceContents{
					URI:      uri,
					MIMEType: "text/plain",
					Text:     content,
				},
			}, nil
		},
	)

	// Prompt: Summarize a doc
	s.AddPrompt(mcp.Prompt{
		Name:        "summarize",
		Description: "Summarize a document",
		Arguments: []mcp.PromptArgument{
			{Name: "doc_id", Description: "The ID of the document to summarize", Required: true},
		},
	}, func(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		docID, ok := request.Params.Arguments["doc_id"]
		if !ok {
			return nil, fmt.Errorf("missing doc_id parameter")
		}

		content, ok := docs[docID]
		if !ok {
			return nil, fmt.Errorf("document not found: %s", docID)
		}

		return &mcp.GetPromptResult{
			Description: "Summarize a given document",
			Messages: []mcp.PromptMessage{
				{
					Role: "user",
					Content: mcp.TextContent{
						Type: "text",
						Text: fmt.Sprintf("Please provide a concise summary of the following document (%s):\n\n%s", docID, content),
					},
				},
			},
		}, nil
	})

	// Prompt: Rewrite a doc in markdown format
	s.AddPrompt(mcp.Prompt{
		Name:        "rewrite",
		Description: "Rewrite a doc in markdown format",
		Arguments: []mcp.PromptArgument{
			{Name: "doc_id", Description: "The ID of the document to rewrite", Required: true},
		},
	}, func(ctx context.Context, request mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		docID, ok := request.Params.Arguments["doc_id"]
		if !ok {
			return nil, fmt.Errorf("missing doc_id parameter")
		}

		content, ok := docs[docID]
		if !ok {
			return nil, fmt.Errorf("document not found: %s", docID)
		}

		return &mcp.GetPromptResult{
			Description: "Rewrite the given document in markdown",
			Messages: []mcp.PromptMessage{
				{
					Role: "user",
					Content: mcp.TextContent{
						Type: "text",
						Text: fmt.Sprintf("Please rewrite the following document into beautiful markdown:\n\n%s", content),
					},
				},
			},
		}, nil
	})

	// Serve over Standard Input/Output
	if err := server.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
