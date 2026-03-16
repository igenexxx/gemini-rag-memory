# Generic Data Extension for Gemini CLI

A persistent key-value data store for [Gemini CLI](https://github.com/google-gemini/gemini-cli), implemented as a native extension with a Go-based MCP server. Store and retrieve context across sessions — no Docker, no cloud, no setup beyond a single command.

## How it works

- A Go binary (`mcp-server`) runs as an MCP stdio server, exposing four tools: `save_data`, `query_data`, `get_all_data`, `delete_data`.
- Gemini CLI's native extension system spawns the binary automatically when you start `gemini`.
- Data is persisted to `data.json` in the extension directory.
- A `GEMINI.md` context file and skill (`generic-data-skill`) guide the model on when and how to use the tools.

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [Gemini CLI](https://github.com/google-gemini/gemini-cli) (`npm install -g @google/gemini-cli`)

## Install

```bash
git clone <this-repo>
cd <repo-dir>
chmod +x install.sh && ./install.sh
```

That's it. The script:
1. Builds the Go MCP server binary into `extension/mcp-server`
2. Links the extension with `gemini extensions link`

Then just run:
```bash
gemini
```

The `save_data`, `query_data`, `get_all_data`, and `delete_data` tools are available immediately.

## Alternative: npm install

If you prefer npm:

```bash
cd extension
npm install          # triggers postinstall → builds Go binary
gemini extensions link .
```

## Uninstall

```bash
gemini extensions unlink generic-data
```

---

## 🗂️ Memory Tiers (Scopes)

MemoryArchitect categorizes every piece of information into one of three scopes:

1.  **`task` (Ephemeral)**: Debugging logs, specific bug investigations, and ticket-level context. 
    * *Example Target ID*: `TASK-101`, `fix-cors-bug`.
2.  **`project` (Persistent)**: Repository-specific rules, patterns, and solved complex issues.
    * *Example Target ID*: `rag-agent`, `backend-api`.
3.  **`global` (Universal)**: Universal user preferences that apply across all workspaces.
    * *Example Target ID*: (Empty).

---

## 🔄 The Ralph Loop (Reflection Protocol)

To maintain a high-quality database, MemoryArchitect uses the **Ralph Loop** to consolidate ephemeral task logs into permanent project rules.

**Trigger**: Type `Task complete`, `Wrap up`, or `/wrapup <task_id>`.

**Process**:
1.  **Retrieve**: Fetches all `task` scope memories for the given ID.
2.  **Compress**: Analyzes the logs to identify the root cause and final solution.
3.  **Promote**: Saves a concise "Golden Rule" to the `project` scope.
4.  **Cleanup**: Deletes the raw task logs to prevent database bloat.

---

## 🛠️ MCP Tools Reference

| Tool | Description | Key Parameters |
| :--- | :--- | :--- |
| `save_memory` | Stores a new rule or fact. | `content`, `scope`, `target_id`, `tags` |
| `query_memory` | Searches for past solutions. | `query`, `scope` (opt), `target_id` (opt) |
| `get_all_memories`| Lists all logs for a scope. | `scope`, `target_id` |
| `delete_memories` | Wipes logs after consolidation. | `scope`, `target_id` |

---

## 🛡️ Security & Persistence

*   **Token Handling**: Secrets provided during setup are stored in `.memory-env` (ignored by git) and are only accessible inside the Docker container.
*   **Data Persistence**: The system mounts a local `server/memory.json` file into the Docker container. Your memory survives container restarts and image updates.
*   **Minimal Footprint**: The Go server is statically linked and runs on a minimal Alpine Linux image (~8MB).

---

## 🔧 Troubleshooting

*   **Connection Timeout**: If the extension fails to connect, ensure Docker is running and the `memory-architect-server` image exists (`docker images`).
*   **Logs**: Check `server/server.log` and `extension/verification.log` for detailed diagnostic information.
