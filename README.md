# Team MCP Server

An MCP (Model Context Protocol) server that provides a structured collaboration space for multi-agent workflows.

The server exposes a desk-topic-message model so agents can coordinate work predictably and keep context in one place.

## Tools

### Coordination tools

- `desk_create` — Creates a collaboration desk and returns `desk_id`
- `topic_create` — Creates a topic in a desk and returns `topic_id`
- `topic_list` — Lists topic headers for a desk in creation order
- `message_create` — Creates a message from `content` or an absolute UTF-8 `.txt`/`.md` `file_path` inside the user's home directory or the temporary directory, and returns `message_id`
- `message_list` — Lists message headers for a topic in creation order
- `message_get` — Returns full message payload by `message_id`
- `save_message_to_file` — Saves the exact message payload to an absolute `.txt` or `.md` path inside the user's home directory or the temporary directory. `mode` must be `create` or `overwrite`; missing parent directories are created automatically

### 🚨 CRITICAL: Role and tool access policy

- The orchestrator can use all tools.
- Subagents should not have access to `desk_create` and `topic_create`.
- Subagents should focus on topic/message-level work to avoid coordination conflicts.

## Installation

### Binary Releases

Pre-compiled binaries are published for multiple platforms:

- **Linux (AMD64)**
- **Linux (ARM64)**
- **macOS (Intel)**
- **macOS (Apple Silicon)**
- **Windows (AMD64)**

Download the latest release from [GitHub Releases](https://github.com/n-r-w/team-mcp/releases).

### Homebrew

```bash
brew install n-r-w/homebrew-tap/team-mcp
```

### Build from Source

```bash
go build -o team-mcp ./cmd/team-mcp
```

or use Task:

```bash
task build
```

## Environment variables

- `TEAM_MCP_MESSAGE_DIR` (optional, default: `<os-user-cache-dir>/team-mcp/messages`)
  * Absolute directory path where authoritative desk, topic, message, and payload state is stored.
  * If empty, the server uses the OS user cache directory (`~/.cache/team-mcp/messages` on Linux, `~/Library/Caches/team-mcp/messages` on macOS, `%LocalAppData%\team-mcp\messages` on Windows).

- `TEAM_MCP_SESSION_TTL` (optional, default: `168h` - 7 days)
  * TTL for desk sessions.
  * Must be at least `1m`.

- `TEAM_MCP_MAX_TITLE_LENGTH` (optional, default: `200`)
  * Maximum allowed title length for topics/messages (in runes).
  * Must be `>= 1`.

- `TEAM_MCP_TOOL_DESK_CREATE_DESC` (optional, default: built-in `desk_create` description)
  * Overrides MCP `desk_create` tool description.

- `TEAM_MCP_TOOL_TOPIC_CREATE_DESC` (optional, default: built-in `topic_create` description)
  * Overrides MCP `topic_create` tool description.

- `TEAM_MCP_TOOL_TOPIC_LIST_DESC` (optional, default: built-in `topic_list` description)
  * Overrides MCP `topic_list` tool description.

- `TEAM_MCP_TOOL_MESSAGE_CREATE_DESC` (optional, default: built-in `message_create` description)
  * Overrides MCP `message_create` tool description.

- `TEAM_MCP_TOOL_MESSAGE_LIST_DESC` (optional, default: built-in `message_list` description)
  * Overrides MCP `message_list` tool description.

- `TEAM_MCP_TOOL_MESSAGE_GET_DESC` (optional, default: built-in `message_get` description)
  * Overrides MCP `message_get` tool description.

- `TEAM_MCP_TOOL_SAVE_MESSAGE_TO_FILE_DESC` (optional, default: built-in `save_message_to_file` description)
  * Overrides MCP `save_message_to_file` tool description.

- `TEAM_MCP_SYSTEM_PROMPT` (optional, default: no server instructions)
  * Sets MCP server instructions exposed via `ServerOptions.Instructions`.
  * Not safe for rules that subagents need in Claude Code: Claude Code passes server instructions only to the main agent, and subagents get only tool descriptions. Put such rules into the description of the tool that the rule concerns, with `TEAM_MCP_TOOL_*_DESC`.

- `TEAM_MCP_LOG_LEVEL` (optional, default: `info`)
  * Log level for structured JSON logs.
  * Allowed values: `debug`, `info`, `warn`, `error`.

- `TEAM_MCP_LIFECYCLE_COLLECT_INTERVAL` (optional, default: `1h`)
  * Interval for runtime lifecycle cleanup of expired desks.
  * Must be greater than `0`.

## Client configuration examples

### Claude Code

```bash
claude mcp add -s user --transport stdio team /path/to/team-mcp
```

### VS Code, RooCode, etc.

```json
"team": {
  "command": "/path/to/team-mcp"  
}
```

Notes:

- The `command` must point to the built executable (for this repo, `task build` produces `bin/team-mcp`).
- The server communicates over stdio; clients should use stdio transport.

## Operational notes

- The shared message directory is the authoritative runtime store for desk, topic, message, and payload state. Read [Disk Storage Layout](./docs/disk-storage-layout.md) for details.
- Expired desks are removed by the background TTL collector.
- `message_create` reads `file_path` and `save_message_to_file` writes `file_path` only inside the user's home directory or the temporary directory. The temporary directory is the system temporary directory (`$TMPDIR` on Unix, `%TMP%` on Windows) and, on Unix, also `/tmp`. Symbolic links that lead outside these directories are rejected.
