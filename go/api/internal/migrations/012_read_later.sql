-- Read-later is a local-only per-user flag marking an article the user wants
-- to read later. Unlike stars it is NOT federated: no ATProto record is
-- written and the relay never sees it. Keyed by (user_id, article_url) like
-- entry_stars / entry_read_status so the flag survives entry deletion;
-- entry_id is a nullable cache column, repopulated when the entry is
-- materialized locally.
CREATE TABLE entry_read_later (
  user_id     INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  article_url TEXT NOT NULL,
  entry_id    BIGINT REFERENCES entries (id) ON DELETE SET NULL,
  saved_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (user_id, article_url)
);
CREATE INDEX idx_entry_read_later_entry_id ON entry_read_later (entry_id);
