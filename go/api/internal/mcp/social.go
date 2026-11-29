package mcp

import (
	"context"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

type handleArgs struct {
	Handle string `json:"handle" jsonschema:"User handle, e.g. alice.bsky.social."`
}

type searchUsersArgs struct {
	Q     string `json:"q" jsonschema:"Search query: handle or display name substring."`
	Limit *int64 `json:"limit,omitempty" jsonschema:"Maximum results to return (default 20, max 100)"`
}

type paginationArgs struct {
	Limit  *int64 `json:"limit,omitempty" jsonschema:"Maximum items to return (default 50, max 100)"`
	Offset *int64 `json:"offset,omitempty" jsonschema:"Items to skip for pagination"`
}

type shareArticleArgs struct {
	ArticleURL  string `json:"article_url" jsonschema:"URL of the article to share."`
	Title       string `json:"title" jsonschema:"Article title."`
	Author      string `json:"author,omitempty" jsonschema:"Article author."`
	Description string `json:"description,omitempty" jsonschema:"Article description or summary."`
	FeedURL     string `json:"feed_url,omitempty" jsonschema:"URL of the feed the article came from."`
	FeedSiteURL string `json:"feed_site_url,omitempty" jsonschema:"Homepage URL of the feed's site."`
	FeedTitle   string `json:"feed_title,omitempty" jsonschema:"Title of the feed the article came from."`
	PublishedAt string `json:"published_at,omitempty" jsonschema:"Article publication time, RFC 3339 (e.g. 2025-01-02T15:04:05Z)."`
}

type shareIDArgs struct {
	ShareID int64 `json:"share_id" jsonschema:"The share ID, as returned by my_shared_articles."`
}

type articleURLArgs struct {
	ArticleURL string `json:"article_url" jsonschema:"URL of the article."`
}

func registerSocial(s *mcpsdk.Server, c *sunred.ClientWithResponses) {
	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "list_following",
		Description: "List the users you follow.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ListFollowingWithResponse(ctx)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "search_users",
		Description: "Search Sunred users by handle or display name.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in searchUsersArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.SearchUsersWithResponse(ctx, &sunred.SearchUsersParams{
			Q:     &in.Q,
			Limit: in.Limit,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "get_user_profile",
		Description: "Get a user's public profile by handle: follower/following counts, their feed subscriptions, and their shared articles.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in handleArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.GetUserProfileWithResponse(ctx, in.Handle)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "follow_user",
		Description: "Follow a user by handle; their shared articles then appear in your social timeline (list_entries with source=follows).",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in handleArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.FollowUserWithResponse(ctx, in.Handle)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"handle": in.Handle, "following": true}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "unfollow_user",
		Description: "Unfollow a user by handle.",
		Annotations: &mcpsdk.ToolAnnotations{DestructiveHint: boolPtr(true)},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in handleArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.UnfollowUserWithResponse(ctx, in.Handle)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"handle": in.Handle, "following": false}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "list_followers",
		Description: "List a user's followers.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in handleArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ListFollowersWithResponse(ctx, in.Handle)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "list_user_following",
		Description: "List the users a given user follows.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in handleArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ListUserFollowingWithResponse(ctx, in.Handle)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "social_timeline",
		Description: "List the social timeline: articles shared by the users you follow, most recent first.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in paginationArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.SocialTimelineWithResponse(ctx, &sunred.SocialTimelineParams{
			Limit:  in.Limit,
			Offset: in.Offset,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "my_shared_articles",
		Description: "List the articles you have shared to your social timeline.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.MySharedArticlesWithResponse(ctx)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "share_article",
		Description: "Share an article to your social timeline so your followers see it.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in shareArticleArgs) (*mcpsdk.CallToolResult, any, error) {
		publishedAt, err := parsePublishedAt(in.PublishedAt)
		if err != nil {
			return nil, nil, err
		}
		body := sunred.ShareArticleJSONRequestBody{
			ArticleUrl:  in.ArticleURL,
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
		resp, err := c.ShareArticleWithResponse(ctx, body)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "unshare_article",
		Description: "Remove one of your shared articles from your social timeline.",
		Annotations: &mcpsdk.ToolAnnotations{DestructiveHint: boolPtr(true)},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in shareIDArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.UnshareArticleWithResponse(ctx, in.ShareID)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"share_id": in.ShareID}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "article_share_count",
		Description: "Count how many users have shared an article on this instance.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in articleURLArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ArticleShareCountWithResponse(ctx, &sunred.ArticleShareCountParams{
			ArticleUrl: in.ArticleURL,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "article_star_count",
		Description: "Count how many users have starred an article on this instance.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in articleURLArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ArticleStarCountWithResponse(ctx, &sunred.ArticleStarCountParams{
			ArticleUrl: in.ArticleURL,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})
}
