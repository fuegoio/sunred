package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

type listHistoryArgs struct {
	Limit  *int64 `json:"limit,omitempty" jsonschema:"Maximum entries to return (default 50, max 200)"`
	Offset *int64 `json:"offset,omitempty" jsonschema:"Entries to skip for pagination"`
}

func registerHistory(s *mcp.Server, c *sunred.ClientWithResponses) {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "list_history",
		Description: "List your read history: entries you opened or marked read, most recent first.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, in listHistoryArgs) (*mcp.CallToolResult, any, error) {
		resp, err := c.ListHistoryWithResponse(ctx, &sunred.ListHistoryParams{
			Limit:  in.Limit,
			Offset: in.Offset,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})
}
