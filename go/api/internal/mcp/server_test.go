package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/sdk/sunred"
)

// newTestServer spins up a stub Sunred API and an MCP server connected to it
// over an in-memory transport, returning a connected MCP client session.
func newTestServer(t *testing.T) *mcpsdk.ClientSession {
	t.Helper()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]any{"title": "Unauthorized", "status": 401, "detail": "missing or invalid token"})
			return
		}
		writeJSON(w, map[string]any{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/feeds", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, []map[string]any{{
			"id": 7, "title": "Example Blog", "feed_url": "https://example.com/feed.xml",
			"site_url": "https://example.com", "crawler": false, "disabled": false,
			"parsing_error_count": 0, "created_at": "2025-01-01T00:00:00Z", "updated_at": "2025-01-01T00:00:00Z",
		}})
	})
	mux.HandleFunc("GET /v1/entries", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("status") != "unread" {
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]any{"title": "Bad Request", "status": 400, "detail": "status must be unread in this stub"})
			return
		}
		writeJSON(w, []map[string]any{{
			"id": 42, "feed_id": 7, "title": "Hello", "url": "https://example.com/hello",
			"status": "unread", "starred": false, "hash": "abc",
			"published_at": "2025-01-02T03:04:05Z", "changed_at": "2025-01-02T03:04:05Z",
			"repost_count": 0, "star_count": 0,
		}})
	})
	mux.HandleFunc("PUT /v1/entries", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			EntryIDs []int64 `json:"entry_ids"`
			Status   string  `json:"status"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if body.Status != "read" || len(body.EntryIDs) != 1 || body.EntryIDs[0] != 42 {
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]any{"title": "Bad Request", "status": 400, "detail": "unexpected body"})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("PUT /v1/entries/{id}/read-later", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			ReadLater bool `json:"read_later"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.PathValue("id") != "42" || !body.ReadLater {
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]any{"title": "Bad Request", "status": 400, "detail": "unexpected body"})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /v1/me", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			writeJSON(w, map[string]any{"title": "Unauthorized", "status": 401, "detail": "missing or invalid token"})
			return
		}
		writeJSON(w, map[string]any{
			"id": 1, "handle": "alice.example.com", "onboarded": true,
			"pds_sync_status": "synced", "created_at": "2025-01-01T00:00:00Z",
		})
	})
	api := httptest.NewServer(mux)
	t.Cleanup(api.Close)

	c, err := sunred.NewClientWithResponses(api.URL, sunred.WithRequestEditorFn(func(_ context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer test-token")
		return nil
	}))
	if err != nil {
		t.Fatalf("create sdk client: %v", err)
	}

	srv := New(c)
	t1, t2 := mcpsdk.NewInMemoryTransports()
	if _, err := srv.Connect(context.Background(), t1, nil); err != nil {
		t.Fatalf("connect server: %v", err)
	}
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "v0.0.0"}, nil)
	cs, err := client.Connect(context.Background(), t2, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// unmarshalStructured decodes a tool result's structured content into v.
func unmarshalStructured(t *testing.T, res *mcpsdk.CallToolResult, v any) {
	t.Helper()
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("unmarshal structured content: %v", err)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func TestListsAllTools(t *testing.T) {
	cs := newTestServer(t)
	want := []string{
		"health", "get_me", "update_me", "update_handle", "atproto_status",
		"list_tokens", "create_token", "delete_token", "export_opml", "import_opml",
		"list_entries", "get_entry", "update_entries", "update_entry_status_by_url",
		"toggle_entry_starred", "toggle_entry_starred_by_url", "toggle_entry_read_later",
		"list_feeds", "get_feed", "create_feed", "update_feed", "delete_feed",
		"preview_feed", "refresh_feed", "mark_feed_read", "feed_subscribers",
		"list_folders", "create_folder", "update_folder", "delete_folder",
		"list_history",
		"list_following", "search_users", "get_user_profile", "follow_user", "unfollow_user",
		"list_followers", "list_user_following", "social_timeline",
		"my_shared_articles", "share_article", "unshare_article",
		"article_share_count", "article_star_count",
	}
	got := map[string]bool{}
	for tool, err := range cs.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatalf("list tools: %v", err)
		}
		got[tool.Name] = true
		if tool.InputSchema == nil {
			t.Errorf("tool %s has no input schema", tool.Name)
		}
	}
	for _, name := range want {
		if !got[name] {
			t.Errorf("tool %q not registered", name)
		}
	}
	if len(got) != len(want) {
		t.Errorf("registered %d tools, want exactly %d", len(got), len(want))
	}
}

func callTool(t *testing.T, cs *mcpsdk.ClientSession, name string, args any) *mcpsdk.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("call %s: %v", name, err)
	}
	return res
}

func TestHealth(t *testing.T) {
	cs := newTestServer(t)
	res := callTool(t, cs, "health", map[string]any{})
	if res.IsError {
		t.Fatalf("health returned error: %+v", res.Content)
	}
	var body struct {
		Status string `json:"status"`
	}
	unmarshalStructured(t, res, &body)
	if body.Status != "ok" {
		t.Errorf("status = %q, want ok", body.Status)
	}
}

func TestListEntriesFilters(t *testing.T) {
	cs := newTestServer(t)
	res := callTool(t, cs, "list_entries", map[string]any{"status": "unread", "limit": 10})
	if res.IsError {
		t.Fatalf("list_entries returned error: %+v", res.Content)
	}
	var entries []struct {
		ID     int64  `json:"id"`
		Title  string `json:"title"`
		Status string `json:"status"`
	}
	unmarshalStructured(t, res, &entries)
	if len(entries) != 1 || entries[0].ID != 42 || entries[0].Status != "unread" {
		t.Errorf("unexpected entries: %+v", entries)
	}
}

func TestUpdateEntries(t *testing.T) {
	cs := newTestServer(t)
	res := callTool(t, cs, "update_entries", map[string]any{
		"entry_ids": []int64{42},
		"status":    "read",
	})
	if res.IsError {
		t.Fatalf("update_entries returned error: %+v", res.Content)
	}
	var body map[string]any
	unmarshalStructured(t, res, &body)
	if body["ok"] != true || body["status"] != "read" {
		t.Errorf("unexpected result: %v", body)
	}
}

func TestToggleEntryReadLater(t *testing.T) {
	cs := newTestServer(t)
	res := callTool(t, cs, "toggle_entry_read_later", map[string]any{
		"entry_id":   42,
		"read_later": true,
	})
	if res.IsError {
		t.Fatalf("toggle_entry_read_later returned error: %+v", res.Content)
	}
	var body map[string]any
	unmarshalStructured(t, res, &body)
	if body["ok"] != true || body["read_later"] != true || body["entry_id"] != float64(42) {
		t.Errorf("unexpected result: %v", body)
	}
}

func TestAPIErrorIsToolError(t *testing.T) {
	cs := newTestServer(t)
	// The stub rejects any list_entries call without status=unread.
	res := callTool(t, cs, "list_entries", map[string]any{})
	if !res.IsError {
		t.Fatalf("expected IsError result for API 400, got %+v", res)
	}
}

func TestInvalidEnumRejected(t *testing.T) {
	cs := newTestServer(t)
	res := callTool(t, cs, "list_entries", map[string]any{"status": "bogus"})
	if !res.IsError {
		t.Fatalf("expected IsError for invalid enum value, got %+v", res)
	}
}
