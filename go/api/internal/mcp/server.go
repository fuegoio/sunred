// Package mcp implements the Sunred MCP server: it exposes the Sunred REST
// API as MCP tools, served over the streamable HTTP transport by the API
// server itself.
package mcp

import (
	"fmt"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

// version is reported to MCP clients in the server implementation info.
const version = "v0.1.0"

// New creates the MCP server that exposes the Sunred API reachable through c.
func New(c *sunred.ClientWithResponses) *mcpsdk.Server {
	s := mcpsdk.NewServer(&mcpsdk.Implementation{
		Name:        "sunred-mcp",
		Title:       "Sunred",
		Version:     version,
		Description: "Sunred RSS reader: list feeds, entries (unread/read/starred), read history, mark entries read, star entries, manage feeds and folders, and use the social timeline.",
	}, nil)

	registerAccount(s, c)
	registerEntries(s, c)
	registerFeeds(s, c)
	registerFolders(s, c)
	registerHistory(s, c)
	registerSocial(s, c)
	return s
}

// statusCoder is implemented by every generated *WithResponse type.
type statusCoder interface {
	StatusCode() int
}

// checkErr converts an SDK call outcome into a tool error. err is the call
// error; resp/em carry the HTTP status and problem detail when the call
// reached the server.
func checkErr(err error, resp statusCoder, em *sunred.ErrorModel) error {
	if err != nil {
		return err
	}
	if resp.StatusCode() >= 200 && resp.StatusCode() < 300 {
		return nil
	}
	if em != nil && em.Detail != nil {
		return fmt.Errorf("API error (%d): %s", resp.StatusCode(), *em.Detail)
	}
	if em != nil && em.Title != nil {
		return fmt.Errorf("API error (%d): %s", resp.StatusCode(), *em.Title)
	}
	return fmt.Errorf("API error (%d)", resp.StatusCode())
}

// okResult is the structured output for endpoints that return 204 No
// Content on success.
func okResult(fields map[string]any) any {
	fields["ok"] = true
	return fields
}
