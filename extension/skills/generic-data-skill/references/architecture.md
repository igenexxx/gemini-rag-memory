# Generic Data Extension Architecture

The `generic-data` extension uses a Go-based MCP server with local JSON storage.

## Data Schema
Each item has: `id`, `content`, `scope`, `target_id`, `tags`.

## Scopes
- `task` — ephemeral per-task logs (`target_id` = task/ticket ID)
- `project` — persistent project rules (`target_id` = repo/project name)
- `global` — universal user preferences (`target_id` = empty)

## Transport
The server communicates via **stdio** (JSON-RPC 2.0). Gemini CLI spawns the binary
directly — no network port, no Docker required.

## Storage
Data is persisted to `data.json` in the extension directory (next to the binary).
