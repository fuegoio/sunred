package store

import (
	"context"
	"testing"
)

// TestToggleEntryReadLater verifies the local-only read-later flag: saving
// upserts a row keyed by article URL, removing deletes it, and ListEntries /
// GetEntryByID surface the flag. The flag combines with the status filter, so
// a saved article leaves the unread read-later view once read but stays in
// the read-later list itself.
func TestToggleEntryReadLater(t *testing.T) {
	s := testDB(t)
	ctx := context.Background()
	userID := seedUser(t, s, "readlater@example.com")
	otherID := seedUser(t, s, "readlater-other@example.com")
	feedID := seedFeed(t, s, userID, nil, "ReadLaterFeed")
	entryID := seedEntry(t, s, userID, feedID, "Read Later Post", "unread", false)

	readLater := true
	listSaved := func(uid int) []Entry {
		t.Helper()
		entries, err := s.ListEntries(ctx, uid, nil, nil, "", nil, &readLater, "", "", 50, 0)
		if err != nil {
			t.Fatalf("ListEntries read_later: %v", err)
		}
		return entries
	}

	// Absent state means not saved.
	entry, err := s.GetEntryByID(ctx, entryID, userID)
	if err != nil {
		t.Fatalf("GetEntryByID: %v", err)
	}
	if entry.ReadLater {
		t.Errorf("ReadLater = true before toggle, want false")
	}
	if got := listSaved(userID); len(got) != 0 {
		t.Fatalf("read_later list has %d entries before toggle, want 0", len(got))
	}

	// Save for later.
	if err := s.ToggleEntryReadLater(ctx, entryID, userID, true); err != nil {
		t.Fatalf("ToggleEntryReadLater(true): %v", err)
	}
	entry, err = s.GetEntryByID(ctx, entryID, userID)
	if err != nil {
		t.Fatalf("GetEntryByID: %v", err)
	}
	if !entry.ReadLater {
		t.Errorf("ReadLater = false after save, want true")
	}
	saved := listSaved(userID)
	if len(saved) != 1 || saved[0].ID != entryID {
		t.Fatalf("read_later list = %+v, want just entry %d", saved, entryID)
	}

	// Combined with the unread status filter.
	entries, err := s.ListEntries(ctx, userID, nil, nil, "unread", nil, &readLater, "", "", 50, 0)
	if err != nil {
		t.Fatalf("ListEntries unread+read_later: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != entryID {
		t.Fatalf("unread+read_later list = %+v, want just entry %d", entries, entryID)
	}

	// Reading the article drops it from the unread read-later view but keeps
	// it in the read-later list.
	if err := s.UpdateEntryStatus(ctx, []int64{entryID}, userID, "read", false); err != nil {
		t.Fatalf("UpdateEntryStatus: %v", err)
	}
	entries, err = s.ListEntries(ctx, userID, nil, nil, "unread", nil, &readLater, "", "", 50, 0)
	if err != nil {
		t.Fatalf("ListEntries unread+read_later after read: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("unread+read_later list has %d entries after read, want 0", len(entries))
	}
	if got := listSaved(userID); len(got) != 1 {
		t.Errorf("read_later list has %d entries after read, want 1", len(got))
	}

	// Another user cannot save an entry they can't see.
	if err := s.ToggleEntryReadLater(ctx, entryID, otherID, true); err != nil {
		t.Fatalf("ToggleEntryReadLater as other user: %v", err)
	}
	if got := listSaved(otherID); len(got) != 0 {
		t.Errorf("other user's read_later list has %d entries, want 0 (entry not visible)", len(got))
	}

	// Remove.
	if err := s.ToggleEntryReadLater(ctx, entryID, userID, false); err != nil {
		t.Fatalf("ToggleEntryReadLater(false): %v", err)
	}
	if got := listSaved(userID); len(got) != 0 {
		t.Errorf("read_later list has %d entries after remove, want 0", len(got))
	}
	entry, err = s.GetEntryByID(ctx, entryID, userID)
	if err != nil {
		t.Fatalf("GetEntryByID: %v", err)
	}
	if entry.ReadLater {
		t.Errorf("ReadLater = true after remove, want false")
	}
}
