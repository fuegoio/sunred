package api

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fuegoio/sunred/go/api/internal/auth"
	"github.com/fuegoio/sunred/go/api/internal/mcp"
	"github.com/fuegoio/sunred/go/sdk/sunred"
)

// internalBaseURL is a placeholder base URL for the in-process SDK client used
// by MCP tools; its requests never leave the process (see inProcessDoer), so
// the host is never dialed.
const internalBaseURL = "http://sunred.internal"

// mcpSessionTimeout is how long an idle MCP session stays open.
const mcpSessionTimeout = 30 * time.Minute

// MCPHandler returns the MCP streamable-HTTP handler for the /mcp endpoint.
// Mount it behind auth.Middleware: each MCP session is bound to the user
// authenticated on its initialize request, and the tools call back into this
// same API in-process as that user.
func (a *API) MCPHandler() http.Handler {
	return mcpsdk.NewStreamableHTTPHandler(func(req *http.Request) *mcpsdk.Server {
		userID := auth.UserIDFromCtx(req.Context())
		if userID == 0 {
			return nil
		}
		c, err := sunred.NewClientWithResponses(internalBaseURL,
			sunred.WithHTTPClient(&inProcessDoer{handler: a.huma.Adapter(), userID: userID}))
		if err != nil {
			slog.Error("mcp: build internal client", "err", err)
			return nil
		}
		return mcp.New(c)
	}, &mcpsdk.StreamableHTTPOptions{
		Logger:         slog.Default(),
		SessionTimeout: mcpSessionTimeout,
	})
}

// inProcessDoer implements the SDK client's HttpRequestDoer by serving
// requests against the API's own HTTP handler in-process, with the
// authenticated user ID injected into the request context so the REST
// handlers see the MCP session's user without a bearer token round-trip.
type inProcessDoer struct {
	handler http.Handler
	userID  int
}

// Do serves req through the in-process handler and returns the recorded
// response.
func (d *inProcessDoer) Do(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req = req.WithContext(auth.ContextWithUserID(req.Context(), d.userID))
	rec := httptest.NewRecorder()
	d.handler.ServeHTTP(rec, req)
	resp := rec.Result()
	resp.Request = req
	return resp, nil
}
