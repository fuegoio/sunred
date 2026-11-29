package mcp

import (
	"context"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

type createFolderArgs struct {
	Title    string `json:"title" jsonschema:"Folder name."`
	ParentID *int64 `json:"parent_id,omitempty" jsonschema:"Create the folder inside this parent folder (nested folders)."`
}

type folderIDArgs struct {
	FolderID int64 `json:"folder_id" jsonschema:"The folder ID, as returned by list_folders."`
}

type updateFolderArgs struct {
	FolderID int64  `json:"folder_id" jsonschema:"The folder ID, as returned by list_folders."`
	Title    string `json:"title" jsonschema:"New folder name."`
	ParentID *int64 `json:"parent_id,omitempty" jsonschema:"Move the folder inside this parent folder."`
}

func registerFolders(s *mcpsdk.Server, c *sunred.ClientWithResponses) {
	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "list_folders",
		Description: "List all folders used to organize feed subscriptions.",
		Annotations: &mcpsdk.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.ListFoldersWithResponse(ctx)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "create_folder",
		Description: "Create a folder to organize feeds, optionally nested inside a parent folder.",
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in createFolderArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.CreateFolderWithResponse(ctx, sunred.CreateFolderJSONRequestBody{
			Title:    in.Title,
			ParentId: in.ParentID,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "update_folder",
		Description: "Rename a folder or move it inside a different parent folder.",
		Annotations: &mcpsdk.ToolAnnotations{IdempotentHint: true},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in updateFolderArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.UpdateFolderWithResponse(ctx, in.FolderID, sunred.UpdateFolderJSONRequestBody{
			Title:    in.Title,
			ParentId: in.ParentID,
		})
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, *resp.JSON200, nil
	})

	mcpsdk.AddTool(s, &mcpsdk.Tool{
		Name:        "delete_folder",
		Description: "Delete a folder. Feeds in it are not unsubscribed; they move to the root.",
		Annotations: &mcpsdk.ToolAnnotations{DestructiveHint: boolPtr(true)},
	}, func(ctx context.Context, _ *mcpsdk.CallToolRequest, in folderIDArgs) (*mcpsdk.CallToolResult, any, error) {
		resp, err := c.DeleteFolderWithResponse(ctx, in.FolderID)
		if err := checkErr(err, resp, resp.ApplicationproblemJSONDefault); err != nil {
			return nil, nil, err
		}
		return nil, okResult(map[string]any{"folder_id": in.FolderID}), nil
	})
}
