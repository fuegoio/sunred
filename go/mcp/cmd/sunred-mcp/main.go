// Package main is the sunred-mcp entry point: an MCP server that exposes a
// Sunred instance (feeds, entries, read state, stars, folders, history,
// social graph, account) to LLMs over stdio.
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/mcp/internal/config"
	"github.com/fuegoio/sunred/go/mcp/internal/server"
)

func main() {
	// The MCP protocol runs on stdout; logs must go to stderr.
	log.SetOutput(os.Stderr)

	var url, token string
	flag.StringVar(&url, "url", "", "Sunred API base URL (overrides SUNRED_BASE_URL and the config file)")
	flag.StringVar(&token, "token", "", "Sunred API token (overrides SUNRED_TOKEN and the config file)")
	flag.Parse()

	cfg, err := config.Load(config.Overrides{BaseURL: url, Token: token})
	if err != nil {
		log.Fatalf("error: load config: %v", err)
	}
	if cfg.Token == "" {
		log.Fatal("error: no API token configured; run `sunred login`, set SUNRED_TOKEN, or pass --token")
	}

	c, err := cfg.Client()
	if err != nil {
		log.Fatalf("error: create client: %v", err)
	}

	srv := server.New(c)
	log.Printf("sunred-mcp serving %s over stdio", cfg.BaseURL)
	if err := srv.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("error: server exited: %v", err)
	}
}
