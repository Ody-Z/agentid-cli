package main

import (
	"context"
	"os"

	"github.com/agent-id/agentid-cli/internal/cli"
)

func main() {
	app := cli.New(os.Stdin, os.Stdout, os.Stderr, os.Getenv, nil)
	os.Exit(app.Run(context.Background(), os.Args[1:]))
}

