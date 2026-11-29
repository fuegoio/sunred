# Sunred MCP Server

`sunred-mcp` is a [Model Context Protocol](https://modelcontextprotocol.io)
server that exposes a Sunred instance to LLMs over stdio. An LLM client
(Claude Desktop, Cursor, Claude Code, ...) can list your feeds, read unread
entries, mark articles read, star them, browse history and the social
timeline, manage subscriptions and folders, and more.

```
LLM client ──stdio (JSON-RPC)──> sunred-mcp ──bearer token──> Sunred API ──> Postgres/PDS
```

## Tools

43 tools covering the REST API, grouped by area:

- **Account**: `health`, `get_me`, `update_me`, `update_handle`,
  `atproto_status`, `list_tokens`, `create_token`, `delete_token`,
  `export_opml`, `import_opml`
- **Entries**: `list_entries` (filter by status/starred/feed/folder/search/
  source), `get_entry`, `update_entries`, `update_entry_status_by_url`,
  `toggle_entry_starred`, `toggle_entry_starred_by_url`
- **Feeds**: `list_feeds`, `get_feed`, `create_feed`, `update_feed`,
  `delete_feed`, `preview_feed`, `refresh_feed`, `mark_feed_read`,
  `feed_subscribers`
- **Folders**: `list_folders`, `create_folder`, `update_folder`, `delete_folder`
- **History**: `list_history`
- **Social**: `list_following`, `search_users`, `get_user_profile`,
  `follow_user`, `unfollow_user`, `list_followers`, `list_user_following`,
  `social_timeline`, `my_shared_articles`, `share_article`, `unshare_article`,
  `article_share_count`, `article_star_count`

Device-flow login, avatar upload, onboarding, and account deletion are
intentionally not exposed as tools.

## Build

```bash
make build        # produces ./sunred-mcp
```

## Configuration

The server authenticates with an API bearer token. Resolution order:

1. `--url` / `--token` flags
2. `SUNRED_BASE_URL` / `SUNRED_TOKEN` environment variables
3. `~/.config/sunred/config.json` — the same file the `sunred` CLI uses, so
   if you already ran `sunred login`, no extra setup is needed
4. Default base URL: `https://api.sunred.app`

## Run

The server speaks MCP over stdio. Configure your LLM client to launch it,
e.g. for Claude Code:

```bash
claude mcp add sunred -- /path/to/sunred-mcp
```

or in a client config file:

```json
{
  "mcpServers": {
    "sunred": {
      "command": "/path/to/sunred-mcp",
      "env": {
        "SUNRED_BASE_URL": "https://api.your-instance.com",
        "SUNRED_TOKEN": "pla_your-token-here"
      }
    }
  }
}
```

Logs go to stderr; stdout carries only MCP protocol messages.

## Development

```bash
make test     # unit tests (in-memory MCP transport + stub API)
make tidy
```
