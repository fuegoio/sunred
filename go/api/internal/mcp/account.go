package mcp

import (
	"context"
	"strings"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

type updateMeArgs struct {
	DisplayName string `json:"display_name" jsonschema:"Your display name."`
	Bio         string `json:"bio,omitempty" jsonschema:"Your bio."`
}

type updateHandleArgs struct {
	Handle string `json:"handle" jsonschema:"Your ATProto handle, e.g. alice.bsky.social."`
	Bio    string `json:"bio,omitempty" jsonschema:"Your bio."`
}

type createTokenArgs struct {
	Label string `json:"label" jsonschema:"Label for the new token, e.g. \"claude-code\"."`
}

type tokenIDArgs struct {
	TokenID int64 `json:"token_id" jsonschema:"The token ID, as returned by list_tokens."`
}

type importOPMLArgs struct {
	OPML string `json:"opml" jsonschema:"OPML XML document to import (subscriptions are created from its outlines)."`
}

func registerAccount(s *mcpsdk.Server, c *sunred.ClientWithResponses) {
	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "health",
		Description: "Check that the Sunred API is reachable and healthy.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.HealthWithResponse(ctx)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "get_me",
		Description: "Get your own profile: handle, display name, bio, DID, onboarding and PDS sync status.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.GetMeWithResponse(ctx)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "update_me",
		Description: "Update your profile display name and bio.",
		Annotations: &mcpsdk.ToolAnnotations{IdempotentHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in updateMeArgs) (*mcpsdk.CallToolResult, any, error) {
		body := sunred.UpdateMeJSONRequestBody{DisplayName: in.DisplayName}
		if in.Bio != "" {
			body.Bio = &in.Bio
		}
		resp, err := c.UpdateMeWithResponse(ctx, body)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "update_handle",
		Description: "Set or change your ATProto handle (linked to your connected PDS identity).",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in updateHandleArgs) (*mcpsdk.CallToolResult, any, error) {
		body := sunred.UpdateHandleJSONRequestBody{Handle: in.Handle}
		if in.Bio != "" {
			body.Bio = &in.Bio
		}
		resp, err := c.UpdateHandleWithResponse(ctx, body)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "atproto_status",
		Description: "Check whether your account is connected to an ATProto PDS (federation status, DID, handle).",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.AtprotoStatusWithResponse(ctx)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "list_tokens",
		Description: "List your API tokens (labels, creation and last-use times). Token values are never shown.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ListTokensWithResponse(ctx)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "create_token",
		Description: "Create a new API token. The token value is returned once, in this response only.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in createTokenArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.CreateTokenWithResponse(ctx, sunred.CreateTokenJSONRequestBody{
			Label: in.Label,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "delete_token",
		Description: "Revoke an API token by ID. Clients using it stop working immediately.",
		Annotations: &mcpsdk.ToolAnnotations{DestructiveHint: boolPtr(true)},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in tokenIDArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.DeleteTokenWithResponse(ctx, in.TokenID)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"token_id": in.TokenID}), nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "export_opml",
		Description: "Export all feed subscriptions and folders as an OPML XML document.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ExportOpmlWithResponse(ctx)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, map[string]any{"opml": string(*resp.JSON200)}, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "import_opml",
		Description: "Import feed subscriptions from an OPML XML document. Existing subscriptions are skipped; per-outline failures are reported in the result.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in importOPMLArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ImportOpmlWithBodyWithResponse(ctx, "application/octet-stream", strings.NewReader(in.OPML))
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})
}
