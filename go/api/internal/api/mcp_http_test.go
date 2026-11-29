package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/api/internal/auth"
	"github.com/fuegoio/sunred/go/api/internal/config"
)

// bearerRoundTripper injects a bearer token into outgoing MCP client requests.
type bearerRoundTripper struct {
	token string
	base  http.RoundTripper
}

func (t *bearerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(req)
}

// mcpConnect opens an MCP session against the test server's /mcp endpoint.
func mcpConnect(t *testing.T, env *testEnv) *mcpsdk.ClientSession {
	t.Helper()
	httpClient := &http.Client{Transport: &bearerRoundTripper{token: env.token, base: http.DefaultTransport}}
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "v0.0.0"}, nil)
	cs, err := client.Connect(context.Background(), &mcpsdk.StreamableClientTransport{
		Endpoint:             env.baseURL + "/mcp",
		HTTPClient:           httpClient,
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("mcp connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

// TestMCPStreamableHTTP exercises the /mcp endpoint end-to-end: a client
// authenticating with a bearer token opens a session, lists the tools, and
// reads entries through the in-process API on behalf of the token's user.
func TestMCPStreamableHTTP(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	feed, err := env.store.GetOrCreateFeed(ctx,
		fmt.Sprintf("https://feed.example.com/%s/rss", suffix),
		fmt.Sprintf("https://feed.example.com/%s", suffix),
		"MCP Feed", "")
	if err != nil {
		t.Fatalf("seed feed: %v", err)
	}
	if _, err := env.store.CreateSubscription(ctx, env.userID, feed.ID, nil, ""); err != nil {
		t.Fatalf("seed subscription: %v", err)
	}
	entryID, err := env.store.CreateEntry(ctx, feed.ID, "hash-mcp-"+suffix,
		"MCP Article", fmt.Sprintf("https://example.com/mcp-%s", suffix), "",
		"Author", "content", "desc", time.Now().Add(-time.Hour), nil)
	if err != nil {
		t.Fatalf("seed entry: %v", err)
	}

	cs := mcpConnect(t, env)

	tools := map[string]bool{}
	for tool, err := range cs.Tools(ctx, nil) {
		if err != nil {
			t.Fatalf("list tools: %v", err)
		}
		tools[tool.Name] = true
	}
	for _, want := range []string{"list_entries", "get_entry", "update_entries", "toggle_entry_read_later", "list_feeds", "list_history", "health", "get_me"} {
		if !tools[want] {
			t.Errorf("tool %q not registered", want)
		}
	}
	if len(tools) != 44 {
		t.Errorf("registered %d tools, want 44", len(tools))
	}

	res, err := cs.CallTool(ctx, &mcpsdk.CallToolParams{
		Name:      "list_entries",
		Arguments: map[string]any{"status": "unread"},
	})
	if err != nil {
		t.Fatalf("call list_entries: %v", err)
	}
	if res.IsError {
		t.Fatalf("list_entries returned error: %+v", res.Content)
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var entries []struct {
		ID    int64  `json:"id"`
		Title string `json:"title"`
	}
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatalf("unmarshal entries: %v", err)
	}
	found := false
	for _, e := range entries {
		if e.ID == entryID && e.Title == "MCP Article" {
			found = true
		}
	}
	if !found {
		t.Errorf("seeded entry %d not in list_entries result: %s", entryID, raw)
	}

	// A write tool also works through the session: mark the entry read.
	res, err = cs.CallTool(ctx, &mcpsdk.CallToolParams{
		Name:      "update_entries",
		Arguments: map[string]any{"entry_ids": []int64{entryID}, "status": "read"},
	})
	if err != nil {
		t.Fatalf("call update_entries: %v", err)
	}
	if res.IsError {
		t.Fatalf("update_entries returned error: %+v", res.Content)
	}
}

// TestMCPUnauthenticated verifies /mcp rejects tokenless requests with 401 and
// a WWW-Authenticate header pointing at the OAuth protected-resource metadata.
func TestMCPUnauthenticated(t *testing.T) {
	env := newTestEnv(t)

	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`
	req, err := http.NewRequest(http.MethodPost, env.baseURL+"/mcp", strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := env.server.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
	wwwAuth := resp.Header.Get("WWW-Authenticate")
	if !strings.Contains(wwwAuth, "resource_metadata=") || !strings.Contains(wwwAuth, "/.well-known/oauth-protected-resource") {
		t.Errorf("WWW-Authenticate = %q, want resource_metadata pointing at protected-resource doc", wwwAuth)
	}
}

// TestMCPHandlerInProcess exercises the /mcp streamable-HTTP handler without a
// database: the MCP session's tools call back into the API in-process (here
// only /v1/health is store-free), with the user ID injected by the auth
// middleware stand-in.
func TestMCPHandlerInProcess(t *testing.T) {
	cfg := &config.Config{BaseURL: "http://test.local", WebURL: "http://test.local"}
	humaMux := http.NewServeMux()
	humaRouter := humago.New(humaMux, huma.DefaultConfig("Sunred API", "1.0.0"))
	apiHandler := New(humaRouter, nil, nil, cfg, nil)
	apiHandler.RegisterRoutes()

	// Stand-in for auth.Middleware after it has resolved the user: inject the
	// user ID into the context, exactly like ContextWithUserID.
	fakeAuth := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(w, r.WithContext(auth.ContextWithUserID(r.Context(), 1)))
		})
	}
	mux := http.NewServeMux()
	mux.Handle("/mcp", fakeAuth(apiHandler.MCPHandler()))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	httpClient := &http.Client{Transport: &bearerRoundTripper{token: "unused", base: http.DefaultTransport}}
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "v0.0.0"}, nil)
	cs, err := client.Connect(context.Background(), &mcpsdk.StreamableClientTransport{
		Endpoint:             srv.URL + "/mcp",
		HTTPClient:           httpClient,
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("mcp connect: %v", err)
	}
	defer func() { _ = cs.Close() }()

	tools := map[string]bool{}
	for tool, err := range cs.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatalf("list tools: %v", err)
		}
		tools[tool.Name] = true
	}
	if len(tools) != 44 {
		t.Errorf("registered %d tools, want 44", len(tools))
	}
	if !tools["health"] || !tools["list_entries"] {
		t.Errorf("missing core tools: health=%v list_entries=%v", tools["health"], tools["list_entries"])
	}

	res, err := cs.CallTool(context.Background(), &mcpsdk.CallToolParams{
		Name:      "health",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatalf("call health: %v", err)
	}
	if res.IsError {
		t.Fatalf("health returned error: %+v", res.Content)
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Status != "ok" {
		t.Errorf("health status = %q, want ok", body.Status)
	}
}

// TestMCPAndWellKnownNoDB verifies the parts of the MCP/OAuth surface that
// don't need a database: unauthenticated /mcp gets 401 with a
// WWW-Authenticate discovery header, and the well-known OAuth documents are
// served publicly.
func TestMCPAndWellKnownNoDB(t *testing.T) {
	cfg := &config.Config{BaseURL: "http://test.local", WebURL: "http://test.local"}
	authInst, err := auth.New(cfg, nil, nil)
	if err != nil {
		t.Fatalf("auth.New: %v", err)
	}
	humaMux := http.NewServeMux()
	humaRouter := humago.New(humaMux, huma.DefaultConfig("Sunred API", "1.0.0"))
	apiHandler := New(humaRouter, nil, nil, cfg, nil)
	apiHandler.RegisterRoutes()

	mux := http.NewServeMux()
	for path, handler := range NewOAuthHandlers(nil, nil, authInst, cfg).Routes() {
		mux.Handle(path, handler)
	}
	mux.Handle("/mcp", authInst.Middleware(apiHandler.MCPHandler()))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"0"}}}`
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/mcp", strings.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("POST /mcp without token: expected 401, got %d", resp.StatusCode)
	}
	wwwAuth := resp.Header.Get("WWW-Authenticate")
	if !strings.Contains(wwwAuth, `resource_metadata="http://test.local/.well-known/oauth-protected-resource"`) {
		t.Errorf("WWW-Authenticate = %q", wwwAuth)
	}

	for path, want := range map[string]map[string]string{
		"/.well-known/oauth-protected-resource": {
			"resource": "http://test.local",
		},
		"/.well-known/oauth-authorization-server": {
			"issuer":                        "http://test.local",
			"device_authorization_endpoint": "http://test.local/auth/device/code",
			"token_endpoint":                "http://test.local/auth/device/token",
		},
	} {
		resp, err := srv.Client().Get(srv.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d: %s", path, resp.StatusCode, b)
		}
		var doc map[string]any
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatalf("GET %s: invalid JSON: %v", path, err)
		}
		for k, v := range want {
			if doc[k] != v {
				t.Errorf("GET %s: %s = %v, want %q", path, k, doc[k], v)
			}
		}
	}
}

// TestWellKnownOAuthMetadata verifies the OAuth discovery documents MCP
// clients fetch before starting the device flow.
func TestWellKnownOAuthMetadata(t *testing.T) {
	env := newTestEnv(t)

	for path, check := range map[string]func(map[string]any) error{
		"/.well-known/oauth-protected-resource": func(doc map[string]any) error {
			if doc["resource"] != "http://test.local" {
				return fmt.Errorf("resource = %v, want http://test.local", doc["resource"])
			}
			servers, _ := doc["authorization_servers"].([]any)
			if len(servers) != 1 || servers[0] != "http://test.local" {
				return fmt.Errorf("authorization_servers = %v", doc["authorization_servers"])
			}
			return nil
		},
		"/.well-known/oauth-authorization-server": func(doc map[string]any) error {
			if doc["issuer"] != "http://test.local" {
				return fmt.Errorf("issuer = %v", doc["issuer"])
			}
			if doc["device_authorization_endpoint"] != "http://test.local/auth/device/code" {
				return fmt.Errorf("device_authorization_endpoint = %v", doc["device_authorization_endpoint"])
			}
			if doc["token_endpoint"] != "http://test.local/auth/device/token" {
				return fmt.Errorf("token_endpoint = %v", doc["token_endpoint"])
			}
			return nil
		},
	} {
		resp, err := env.server.Client().Get(env.baseURL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d: %s", path, resp.StatusCode, b)
		}
		var doc map[string]any
		if err := json.Unmarshal(b, &doc); err != nil {
			t.Fatalf("GET %s: invalid JSON: %v", path, err)
		}
		if err := check(doc); err != nil {
			t.Errorf("GET %s: %v", path, err)
		}
	}
}
