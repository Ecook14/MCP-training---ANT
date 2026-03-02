package core

import (
	"context"
	"fmt"
	"strings"

	"github.com/c-bata/go-prompt"
	"github.com/mark3labs/mcp-go/mcp"
)

type CliApp struct {
	agent     *CliChat
	resources []string
	prompts   []mcp.Prompt
}

func NewCliApp(agent *CliChat) *CliApp {
	return &CliApp{
		agent: agent,
	}
}

func (app *CliApp) Initialize(ctx context.Context) error {
	prompts, err := app.agent.ListPrompts(ctx)
	if err == nil {
		app.prompts = prompts
	}

	docs, err := app.agent.ListDocsIDs(ctx)
	if err == nil {
		app.resources = docs
	}

	return nil
}

func (app *CliApp) completer(d prompt.Document) []prompt.Suggest {
	text := d.TextBeforeCursor()
	var suggestions []prompt.Suggest

	if strings.HasSuffix(text, "@") || strings.Contains(text[strings.LastIndex(text, " ")+1:], "@") {
		lastAtPos := strings.LastIndex(text, "@")
		prefix := text[lastAtPos+1:]
		for _, res := range app.resources {
			if strings.HasPrefix(res, prefix) {
				suggestions = append(suggestions, prompt.Suggest{Text: res, Description: "Resource"})
			}
		}
		return suggestions
	}

	if strings.HasPrefix(text, "/") {
		parts := strings.Fields(text[1:])
		if len(parts) <= 1 && !strings.HasSuffix(text, " ") {
			cmdPrefix := ""
			if len(parts) > 0 {
				cmdPrefix = parts[0]
			}
			for _, p := range app.prompts {
				if strings.HasPrefix(p.Name, cmdPrefix) {
					suggestions = append(suggestions, prompt.Suggest{Text: p.Name, Description: p.Description})
				}
			}
			return suggestions
		}

		if len(parts) == 1 && strings.HasSuffix(text, " ") {
			for _, res := range app.resources {
				suggestions = append(suggestions, prompt.Suggest{Text: res})
			}
			return suggestions
		}
	}

	return suggestions
}

func (app *CliApp) Run(ctx context.Context) {
	fmt.Println("MCP Chat CLI")
	fmt.Println("Type your message or use /commands, @documents. Press Ctrl+C or type 'exit' to quit.")

	p := prompt.New(
		func(in string) {
			in = strings.TrimSpace(in)
			if in == "" {
				return
			}
			if in == "exit" || in == "quit" {
				return
			}

			res, err := app.agent.Run(ctx, in)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("\nResponse:\n%s\n", res)
			}
		},
		app.completer,
		prompt.OptionPrefix("> "),
		prompt.OptionTitle("MCP Chat"),
	)
	p.Run()
}
