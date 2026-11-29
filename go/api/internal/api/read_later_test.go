package api

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/fuegoio/sunred/go/api/internal/store"
)

// TestHTTP_EntryReadLater exercises the read-later endpoint end-to-end:
// PUT /v1/entries/{entryId}/read-later toggles the local-only flag, the entry
// response carries read_later, and GET /v1/entries?read_later=true filters on
// it (combined with status=unread for the read-later view).
func TestHTTP_EntryReadLater(t *testing.T) {
	e := newTestEnv(t)
	ctx := context.Background()

	feed, err := e.store.GetOrCreateFeed(ctx,
		"https://readlaterfeed.example.com/rss", "https://readlaterfeed.example.com", "Read Later Feed", "")
	if err != nil {
		t.Fatalf("seed feed: %v", err)
	}
	if _, err := e.store.CreateSubscription(ctx, e.userID, feed.ID, nil, ""); err != nil {
		t.Fatalf("seed sub: %v", err)
	}
	article := fmt.Sprintf("https://readlater-%d.example.com/post", time.Now().UnixNano())
	hash := fmt.Sprintf("hash-readlater-%d", time.Now().UnixNano())
	var entryID int64
	if err := e.store.DB.QueryRowContext(ctx,
		`INSERT INTO entries (feed_id, hash, title, url, content, published_at) VALUES ($1,$2,$3,$4,$5,NOW()) RETURNING id`,
		feed.ID, hash, "Read Later Entry", article, "body",
	).Scan(&entryID); err != nil {
		t.Fatalf("seed entry: %v", err)
	}
	// Absent read-status row means read; insert an explicit unread row so the
	// status=unread filter matches.
	if _, err := e.store.DB.ExecContext(ctx,
		`INSERT INTO entry_read_status (user_id, article_url, entry_id, status) VALUES ($1,$2,$3,'unread')`,
		e.userID, article, entryID,
	); err != nil {
		t.Fatalf("seed unread row: %v", err)
	}
	t.Cleanup(func() {
		_, _ = e.store.DB.Exec(`DELETE FROM entry_read_later WHERE article_url=$1`, article)
		_, _ = e.store.DB.Exec(`DELETE FROM entry_read_status WHERE article_url=$1`, article)
		_, _ = e.store.DB.Exec(`DELETE FROM entries WHERE feed_id=$1 AND hash=$2`, feed.ID, hash)
		_, _ = e.store.DB.Exec(`DELETE FROM subscriptions WHERE feed_id=$1`, feed.ID)
		_, _ = e.store.DB.Exec(`DELETE FROM feeds WHERE id=$1`, feed.ID)
	})

	listSaved := func(t *testing.T, query string) []store.Entry {
		t.Helper()
		resp := e.do(t, http.MethodGet, query, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", query, resp.StatusCode)
		}
		var entries []store.Entry
		readJSON(t, resp, &entries)
		return entries
	}

	// Not saved yet.
	if got := listSaved(t, "/v1/entries?read_later=true"); len(got) != 0 {
		t.Fatalf("read_later=true list has %d entries before toggle, want 0", len(got))
	}

	// Save for later.
	resp := e.do(t, http.MethodPut, fmt.Sprintf("/v1/entries/%d/read-later", entryID), map[string]any{"read_later": true})
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		t.Fatalf("save status = %d", resp.StatusCode)
	}
	_ = resp.Body.Close()

	// The entry response carries the flag.
	resp = e.do(t, http.MethodGet, fmt.Sprintf("/v1/entries/%d", entryID), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get entry status = %d", resp.StatusCode)
	}
	var entry store.Entry
	readJSON(t, resp, &entry)
	if !entry.ReadLater {
		t.Errorf("entry.read_later = false after save, want true")
	}

	// The read-later filter lists it, also combined with status=unread.
	for _, q := range []string{"/v1/entries?read_later=true", "/v1/entries?read_later=true&status=unread"} {
		entries := listSaved(t, q)
		if len(entries) != 1 || entries[0].URL != article {
			t.Errorf("GET %s = %d entries, want just %q", q, len(entries), article)
		}
	}

	// Remove from read later.
	resp = e.do(t, http.MethodPut, fmt.Sprintf("/v1/entries/%d/read-later", entryID), map[string]any{"read_later": false})
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		t.Fatalf("unsave status = %d", resp.StatusCode)
	}
	_ = resp.Body.Close()
	if got := listSaved(t, "/v1/entries?read_later=true"); len(got) != 0 {
		t.Errorf("read_later=true list has %d entries after unsave, want 0", len(got))
	}

	// Unknown entry 404s.
	resp = e.do(t, http.MethodPut, "/v1/entries/999999999/read-later", map[string]any{"read_later": true})
	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("toggle unknown entry status = %d, want 404", resp.StatusCode)
	}
	_ = resp.Body.Close()
}
