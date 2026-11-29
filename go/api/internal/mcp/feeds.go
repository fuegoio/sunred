package mcp

import (
	"context"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

type feedIDArgs struct {
	FeedID int64 `json:"feed_id" jsonschema:"The feed ID, as returned by list_feeds."`
}

type createFeedArgs struct {
	FeedURL  string `json:"feed_url" jsonschema:"RSS/Atom/JSON feed URL to subscribe to."`
	FolderID *int64 `json:"folder_id,omitempty" jsonschema:"Put the new subscription in this folder."`
}

type updateFeedArgs struct {
	FeedID   int64  `json:"feed_id" jsonschema:"The feed ID, as returned by list_feeds."`
	Title    string `json:"title,omitempty" jsonschema:"New title for the feed (local override)."`
	FolderID *int64 `json:"folder_id,omitempty" jsonschema:"Move the feed to this folder."`
}

type previewFeedArgs struct {
	FeedURL string `json:"feed_url" jsonschema:"Feed URL to inspect before subscribing."`
}

func registerFeeds(s *mcpsdk.Server, c *sunred.ClientWithResponses) {
	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "list_feeds",
		Description: "List all feed subscriptions, including title, feed URL, site URL, folder, and parsing errors.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ListFeedsWithResponse(ctx)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "get_feed",
		Description: "Get a single feed subscription by ID.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in feedIDArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.GetFeedWithResponse(ctx, in.FeedID)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "create_feed",
		Description: "Subscribe to a new feed by URL, optionally placing it in a folder.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in createFeedArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.CreateFeedWithResponse(ctx, sunred.CreateFeedJSONRequestBody{
			FeedUrl:  in.FeedURL,
			FolderId: in.FolderID,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "update_feed",
		Description: "Rename a feed or move it to a different folder.",
		Annotations: &mcpsdk.ToolAnnotations{IdempotentHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in updateFeedArgs) (*mcpsdk.CallToolResult, any, error) {
		body := sunred.UpdateFeedJSONRequestBody{FolderId: in.FolderID}
		if in.Title != "" {
			body.Title = &in.Title
		}
		resp, err := c.UpdateFeedWithResponse(ctx, in.FeedID, body)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "delete_feed",
		Description: "Unsubscribe from a feed. This deletes the subscription and its locally cached read state; the feed's entries may remain shared globally.",
		Annotations: &mcpsdk.ToolAnnotations{DestructiveHint: boolPtr(true)},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in feedIDArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.DeleteFeedWithResponse(ctx, in.FeedID)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"feed_id": in.FeedID}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "preview_feed",
		Description: "Fetch and preview a feed URL before subscribing: title, description, site URL, subscriber counts, and the latest items.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in previewFeedArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.PreviewFeedWithResponse(ctx, sunred.PreviewFeedJSONRequestBody{
			FeedUrl: in.FeedURL,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "refresh_feed",
		Description: "Trigger an immediate re-fetch of a feed (instead of waiting for the next scheduled poll).",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in feedIDArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.RefreshFeedWithResponse(ctx, in.FeedID)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "mark_feed_read",
		Description: "Mark all entries in a feed as read.",
		Annotations: &mcpsdk.ToolAnnotations{IdempotentHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in feedIDArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.MarkFeedReadWithResponse(ctx, in.FeedID)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"feed_id": in.FeedID}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "feed_subscribers",
		Description: "List the subscribers of a feed on this instance, plus local and global subscriber counts.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in feedIDArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.FeedSubscribersWithResponse(ctx, in.FeedID)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})
}

func boolPtr(b bool) *bool { return &b }
