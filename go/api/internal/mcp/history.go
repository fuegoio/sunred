package mcp

import (
	"context"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

type listHistoryArgs struct {
	Limit  *int64 `json:"limit,omitempty" jsonschema:"Maximum entries to return (default 50, max 200)"`
	Offset *int64 `json:"offset,omitempty" jsonschema:"Entries to skip for pagination"`
}

func registerHistory(s *mcpsdk.Server, c *sunred.ClientWithResponses) {
	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "list_history",
		Description: "List your read history: entries you opened or marked read, most recent first.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in listHistoryArgs) (*mcpsdk.CallToolResult, any, error) {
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
