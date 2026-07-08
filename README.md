# Universal RAG Memory MCP Server

A universal, persistent, semantic memory server for AI assistants and IDEs, implementing the [Model Context Protocol (MCP)](https://modelcontextprotocol.io/). 

This server provides a central, semantic memory bank that can be shared across all your development environments (e.g., **Cursor**, **Claude Desktop**, **Zed**, and **Gemini CLI**). It stores developer preferences, project rules, solved tickets, and debug history in a local **ChromaDB vector database** (running in Docker) and retrieves relevant context on-demand via **cosine similarity search**.

## Key Features

* **Multi-Environment Sharing**: Connect Cursor, Claude Desktop, and CLI clients to the same local memory database.
* **Semantic Retrieval**: Search memory via cosine similarity with percentage similarity metrics instead of simple keyword matching.
* **Memory Scoping**: Group rules and facts by `task` (ephemeral logs), `project` (repository-specific patterns), or `global` (universal preferences).
* **Automated Embedding Setup**: Automatically detects local **Ollama** models (defaults to `nomic-embed-text`) and automatically **downloads** the model if it is missing, falling back to local consistent hashing in offline modes.
* **Dual Transport**: Supports standard `stdio` (pipe) transport for local assistants and `sse` (HTTP server) for remote/containerized execution.

---

## Prerequisites

* [Go 1.25+](https://go.dev/dl/)
* Docker & Docker Compose
* *Optional:* Ollama running locally (for CPU-based local semantic embeddings)

---

## Quick Start

### 1. Run ChromaDB
Start the persistent ChromaDB container in the background:
```bash
docker compose -f server/docker-compose.yml up -d chromadb
```

### 2. Build the MCP Server
Compile the Go MCP server binary:
```bash
cd server
go build -o mcp-server cmd/main.go
```

### 3. Connect to your MCP Client

#### A. Claude Desktop
Add this to your Claude Desktop configuration file (typically `~/Library/Application Support/Claude/claude_desktop_config.json` on macOS or `%APPDATA%\Claude\claude_desktop_config.json` on Windows):

```json
{
  "mcpServers": {
    "rag-memory": {
      "command": "/absolute/path/to/server/mcp-server",
      "args": ["-transport=stdio"],
      "env": {
        "CHROMA_URL": "http://localhost:8000"
      }
    }
  }
}
```

#### B. Cursor IDE
1. Open Cursor Settings -> **Beta** -> **MCP**.
2. Click **+ Add New MCP Server**.
3. Fill in:
   - **Name**: `rag-memory`
   - **Type**: `stdio`
   - **Command**: `/absolute/path/to/server/mcp-server -transport=stdio`

#### C. Gemini CLI
To link as a Gemini CLI extension:
```bash
chmod +x install.sh && ./install.sh
```

---

## Memory Scopes

Memory entries are stored with a `scope` and an optional `target_id`:

| Scope | Purpose | Example `target_id` |
|---|---|---|
| `task` | Ephemeral data — debug logs, terminal commands, active research | `TASK-101`, `fix-cors-bug` |
| `project` | Persistent guidelines — coding styles, database setups, CI configs | `my-api`, `frontend` |
| `global` | Universal rules — natural language preferences, editor configs | *(empty)* |

### The Wrap-up consolidation Loop
At the end of any task, prompt your AI assistant to run a wrap-up:
1. **Retrieve** all `task` items for the active `target_id` (using `get_all_data`).
2. **Consolidate** — extract root causes, solutions, and reusable rules.
3. **Promote** — save the resulting rule to `project` or `global` scope (using `save_data`).
4. **Cleanup** — delete the raw task logs (using `delete_data`) to prevent context bloat.

---

## MCP Tools Provided

* **`save_data`**: Persist a text item under a given scope and target.
  - *Arguments*: `content` (string, required), `scope` (string, required), `target_id` (string, optional), `tags` (string, optional)
* **`query_data`**: Query stored data using semantic similarity (cosine distance).
  - *Arguments*: `query` (string, required), `scope` (string, optional), `target_id` (string, optional)
* **`get_all_data`**: Retrieve all records matching a specific scope and target ID.
  - *Arguments*: `scope` (string, required), `target_id` (string, required)
* **`delete_data`**: Delete all memory entries for a specific scope and target ID.
  - *Arguments*: `scope` (string, required), `target_id` (string, required)

---

## Verification & Testing

We include automated scripts to verify both stdio transport and full functional operations:

```bash
# 1. Run unit tests with database stubs
cd server && go test -v ./...

# 2. Test basic stdio JSON-RPC initialization
./verify_server.sh

# 3. Run a complete sequential integration scenario (write -> search -> delete)
./verify_integration.sh
```

## Data Storage

* All memory and vectors are persisted inside the `chroma_data` Docker volume.
* **Migration**: If a legacy `data.json` file is found in the project root, the server automatically migrates its contents to ChromaDB on startup and truncates the file to `{}`.
