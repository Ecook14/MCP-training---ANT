package main

import (
	"fmt"
	"reflect"

	"github.com/mark3labs/mcp-go/client"
)

func main() {
	c, _ := client.NewStdioMCPClient("echo", nil)
	fmt.Println(reflect.TypeOf(c))
}
