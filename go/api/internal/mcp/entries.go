package mcp

import (
	"context"
	"fmt"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

func listEntriesStatus(s string) (sunred.ListEntriesParamsStatus, error) {
	switch sunred.ListEntriesParamsStatus(s) {
	case sunred.ListEntriesParamsStatusUnread,
		sunred.ListEntriesParamsStatusRead,
		sunred.ListEntriesParamsStatusRemoved:
		return sunred.ListEntriesParamsStatus(s), nil
	}
	return "", fmt.Errorf("invalid status %q (want unread, read, or removed)", s)
}

func updateStatus(s string) (sunred.UpdateEntriesRequestStatus, error) {
	switch sunred.UpdateEntriesRequestStatus(s) {
	case sunred.UpdateEntriesRequestStatusUnread,
		sunred.UpdateEntriesRequestStatusRead,
		sunred.UpdateEntriesRequestStatusRemoved:
		return sunred.UpdateEntriesRequestStatus(s), nil
	}
	return "", fmt.Errorf("invalid status %q (want unread, read, or removed)", s)
}

func statusByURL(s string) (sunred.UpdateEntryStatusByUrlRequestStatus, error) {
	switch sunred.UpdateEntryStatusByUrlRequestStatus(s) {
	case sunred.UpdateEntryStatusByUrlRequestStatusUnread,
		sunred.UpdateEntryStatusByUrlRequestStatusRead,
		sunred.UpdateEntryStatusByUrlRequestStatusRemoved:
		return sunred.UpdateEntryStatusByUrlRequestStatus(s), nil
	}
	return "", fmt.Errorf("invalid status %q (want unread, read, or removed)", s)
}

// parsePublishedAt parses an optional RFC 3339 timestamp.
func parsePublishedAt(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, fmt.Errorf("invalid published_at %q (want RFC 3339, e.g. 2025-01-02T15:04:05Z)", s)
	}
	return &t, nil
}

type listEntriesArgs struct {
	Status    string `json:"status,omitempty" jsonschema:"Read status filter: unread, read, or removed. Omit for all entries"`
	Starred   *bool  `json:"starred,omitempty" jsonschema:"If set, only return starred (true) or non-starred (false) entries."`
	ReadLater *bool  `json:"read_later,omitempty" jsonschema:"If set, only return entries flagged read-later (true) or not (false). Combine with status=unread for the read-later view."`
	FeedID    *int64 `json:"feed_id,omitempty" jsonschema:"Only entries from this feed ID."`
	FolderID  *int64 `json:"folder_id,omitempty" jsonschema:"Only entries from feeds in this folder ID."`
	Search    string `json:"search,omitempty" jsonschema:"Full-text search over entry titles and content."`
	Source    string `json:"source,omitempty" jsonschema:"Where entries come from: feeds (your subscriptions) or follows (articles shared by people you follow)"`
	Limit     *int64 `json:"limit,omitempty" jsonschema:"Maximum entries to return (default 50, max 200)"`
	Offset    *int64 `json:"offset,omitempty" jsonschema:"Entries to skip for pagination"`
}

type getEntryArgs struct {
	EntryID int64 `json:"entry_id" jsonschema:"The entry ID, as returned by list_entries."`
}

type updateEntriesArgs struct {
	EntryIDs []int64 `json:"entry_ids" jsonschema:"IDs of the entries to update"`
	Status   string  `json:"status" jsonschema:"New read status for the entries: unread, read, or removed"`
	Explicit *bool   `json:"explicit,omitempty" jsonschema:"False (default) records the change in read history; true marks it as a manual action that stays out of history."`
}

type updateEntryStatusByURLArgs struct {
	ArticleURL string `json:"article_url" jsonschema:"URL of the article whose status to change."`
	Status     string `json:"status" jsonschema:"New read status: unread, read, or removed"`
	Explicit   *bool  `json:"explicit,omitempty" jsonschema:"False (default) records the change in read history; true marks it as a manual action that stays out of history."`
}

type toggleEntryStarredArgs struct {
	EntryID int64 `json:"entry_id" jsonschema:"The entry ID, as returned by list_entries."`
	Starred bool  `json:"starred" jsonschema:"True to star, false to unstar."`
}

type toggleEntryReadLaterArgs struct {
	EntryID   int64 `json:"entry_id" jsonschema:"The entry ID, as returned by list_entries."`
	ReadLater bool  `json:"read_later" jsonschema:"True to save for later, false to remove the read-later flag."`
}

type toggleEntryStarredByURLArgs struct {
	ArticleURL  string `json:"article_url" jsonschema:"URL of the article to star or unstar."`
	Starred     bool   `json:"starred" jsonschema:"True to star, false to unstar."`
	Title       string `json:"title,omitempty" jsonschema:"Article title, required when starring an article that is not in any of your feeds."`
	Author      string `json:"author,omitempty" jsonschema:"Article author."`
	Description string `json:"description,omitempty" jsonschema:"Article description or summary."`
	FeedURL     string `json:"feed_url,omitempty" jsonschema:"URL of the feed the article came from."`
	FeedSiteURL string `json:"feed_site_url,omitempty" jsonschema:"Homepage URL of the feed's site."`
	FeedTitle   string `json:"feed_title,omitempty" jsonschema:"Title of the feed the article came from."`
	PublishedAt string `json:"published_at,omitempty" jsonschema:"Article publication time, RFC 3339 (e.g. 2025-01-02T15:04:05Z)."`
}

func registerEntries(s *mcpsdk.Server, c *sunred.ClientWithResponses) {
	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "list_entries",
		Description: "List entries (articles) from your feeds, filterable by read status (unread/read/removed), starred, read-later, feed, folder, source (your feeds vs. articles shared by people you follow), and full-text search. Use status=unread for your inbox, or read_later=true with status=unread for your read-later list.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in listEntriesArgs) (*mcpsdk.CallToolResult, any, error) {
		params := &sunred.ListEntriesParams{
			FeedId:    in.FeedID,
			FolderId:  in.FolderID,
			Starred:   in.Starred,
			ReadLater: in.ReadLater,
			Limit:     in.Limit,
			Offset:    in.Offset,
		}
		if in.Status != "" {
			st, err := listEntriesStatus(in.Status)
			if err != nil {
				return nil, nil, err
			}
			params.Status = &st
		}
		if in.Search != "" {
			params.Search = &in.Search
		}
		if in.Source != "" {
			switch sunred.ListEntriesParamsSource(in.Source) {
			case sunred.Feeds, sunred.Follows:
				src := sunred.ListEntriesParamsSource(in.Source)
				params.Source = &src
			default:
				return nil, nil, fmt.Errorf("invalid source %q (want feeds or follows)", in.Source)
			}
		}
		resp, err := c.ListEntriesWithResponse(ctx, params)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "get_entry",
		Description: "Get a single entry by ID, including its full description/content.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in getEntryArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.GetEntryWithResponse(ctx, in.EntryID)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "update_entries",
		Description: "Set the read status of one or more entries by ID, e.g. mark them read, unread, or removed.",
		Annotations: &mcpsdk.ToolAnnotations{IdempotentHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in updateEntriesArgs) (*mcpsdk.CallToolResult, any, error) {
		st, err := updateStatus(in.Status)
		if err != nil {
			return nil, nil, err
		}
		if len(in.EntryIDs) == 0 {
			return nil, nil, fmt.Errorf("entry_ids must not be empty")
		}
		ids := in.EntryIDs
		resp, err := c.UpdateEntriesWithResponse(ctx, sunred.UpdateEntriesRequest{
			EntryIds: &ids,
			Status:   st,
			Explicit: in.Explicit,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"entry_ids": in.EntryIDs, "status": in.Status}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "update_entry_status_by_url",
		Description: "Set the read status of an article by its URL (works for articles from followed users too, not just your feeds).",
		Annotations: &mcpsdk.ToolAnnotations{IdempotentHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in updateEntryStatusByURLArgs) (*mcpsdk.CallToolResult, any, error) {
		st, err := statusByURL(in.Status)
		if err != nil {
			return nil, nil, err
		}
		resp, err := c.UpdateEntryStatusByUrlWithResponse(ctx, sunred.UpdateEntryStatusByUrlRequest{
			ArticleUrl: in.ArticleURL,
			Status:     st,
			Explicit:   in.Explicit,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"article_url": in.ArticleURL, "status": in.Status}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "toggle_entry_starred",
		Description: "Star or unstar an entry by ID (bookmark it).",
		Annotations: &mcpsdk.ToolAnnotations{IdempotentHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in toggleEntryStarredArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ToggleEntryStarredWithResponse(ctx, in.EntryID, sunred.ToggleEntryStarredRequest{
			Starred: in.Starred,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"entry_id": in.EntryID, "starred": in.Starred}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "toggle_entry_read_later",
		Description: "Save an entry for later or remove the read-later flag, by entry ID. Read-later is local to your account (not federated). Combine list_entries with read_later=true to see saved entries.",
		Annotations: &mcpsdk.ToolAnnotations{IdempotentHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in toggleEntryReadLaterArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ToggleEntryReadLaterWithResponse(ctx, in.EntryID, sunred.ToggleEntryReadLaterRequest{
			ReadLater: in.ReadLater,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"entry_id": in.EntryID, "read_later": in.ReadLater}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "toggle_entry_starred_by_url",
		Description: "Star or unstar an article by its URL. For articles not in your feeds, also pass title (and optionally author, description, feed info, published_at) so the star can be materialized on other instances.",
		Annotations: &mcpsdk.ToolAnnotations{IdempotentHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in toggleEntryStarredByURLArgs) (*mcpsdk.CallToolResult, any, error) {
		publishedAt, err := parsePublishedAt(in.PublishedAt)
		if err != nil {
			return nil, nil, err
		}
		body := sunred.ToggleEntryStarredByUrlRequest{
			ArticleUrl:  in.ArticleURL,
			Starred:     in.Starred,
			Title:       in.Title,
			PublishedAt: publishedAt,
		}
		if in.Author != "" {
			body.Author = &in.Author
		}
		if in.Description != "" {
			body.Description = &in.Description
		}
		if in.FeedURL != "" {
			body.FeedUrl = &in.FeedURL
		}
		if in.FeedSiteURL != "" {
			body.FeedSiteUrl = &in.FeedSiteURL
		}
		if in.FeedTitle != "" {
			body.FeedTitle = &in.FeedTitle
		}
		resp, err := c.ToggleEntryStarredByUrlWithResponse(ctx, body)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"article_url": in.ArticleURL, "starred": in.Starred}), nil
	})
}
