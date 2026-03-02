package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"cli-go-pro/core"
	"cli-go-pro/mcp_client"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env variables
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Warning: Could not load .env file")
	}

	ctx := context.Background()

	// 🚨 PRE-FLIGHT CHECK: Let's explicitly compile the server so we can see any hidden errors
	buildCmd := exec.Command("go", "build", "-o", "mcp_server_bin", "./mcp_server")
	buildOut, buildErr := buildCmd.CombinedOutput()
	if buildErr != nil {
		panic(fmt.Sprintf("🚨 mcp_server failed to compile! Hidden error surfaced:\n\n%s\nError: %v", string(buildOut), buildErr))
	}
	os.Remove("mcp_server_bin") // cleanup

	// Spin up mcp_server using standard `go run`
	docClient := mcpclient.NewMCPClient("go", []string{"run", "mcp_server/main.go"}, nil)
	if err := docClient.Connect(ctx); err != nil {
		panic(fmt.Sprintf("Failed to connect to mcp_server: %v", err))
	}
	defer docClient.Cleanup()

	clients := map[string]*mcpclient.MCPClient{"doc_client": docClient}

	// Add additional clients via args
	for i, script := range os.Args[1:] {
		c := mcpclient.NewMCPClient("go", []string{"run", script}, nil)
		if err := c.Connect(ctx); err != nil {
			fmt.Printf("Failed to connect to additional server %s: %v\n", script, err)
			continue
		}
		clients[fmt.Sprintf("client_%d", i)] = c
		defer c.Cleanup()
	}

	claudeModel := os.Getenv("CLAUDE_MODEL")
	if claudeModel == "" {
		fmt.Println("Error: CLAUDE_MODEL cannot be empty. Update .env")
		return
	}

	anthropicAPIKey := os.Getenv("ANTHROPIC_API_KEY")
	if anthropicAPIKey == "" {
		fmt.Println("Error: ANTHROPIC_API_KEY cannot be empty. Update .env")
		return
	}

	claudeService := core.NewClaude(claudeModel)
	chat := core.NewCliChat(docClient, clients, claudeService)
	app := core.NewCliApp(chat)

	if err := app.Initialize(ctx); err != nil {
		fmt.Printf("Error initializing CLI app: %v\n", err)
		panic(err)
	}

	app.Run(ctx)
}
