# Gemini CLI RAG Memory Extension

A persistent, semantic memory extension for [Gemini CLI](https://github.com/google-gemini/gemini-cli). Unlike the built-in `save_memory` tool (which dumps everything into the context window), this extension stores data in a local **ChromaDB vector database** (running in Docker) and retrieves only what's relevant via **cosine similarity search** — no context bloat, no degradation as your knowledge base grows.

No cloud required. Gradients and local embeddings on CPU. One command to install.

## How it differs from built-in Gemini memory

| Feature | Built-in `save_memory` | This extension |
|---|---|---|
| **Storage** | Markdown file appended to `GEMINI.md` | ChromaDB in Docker (persisted via Docker volumes) |
| **Retrieval** | Whole file injected into every session | Semantic similarity query, on-demand |
| **Scale** | Degrades as it grows (context bloat) | Scales — only top-K relevant items returned |
| **Scope** | Global only | `task` / `project` / `global` + `target_id` |
| **Search** | None (model reads everything) | Cosine similarity with % scores |

## How it works

- A Go binary (`mcp-server`) runs as an MCP stdio server, spawned automatically by Gemini CLI.
- Items are embedded and stored directly in a persistent **ChromaDB** container.
- `query_data` performs semantic search — results ranked by similarity, not keyword match.
- A `GEMINI.md` context file and skill guide the model on when and how to use the tools.

### Embedding backends (auto-selected in priority order)

1. **Ollama `nomic-embed-text`** — if Ollama is running locally (semantic, local). At startup, the server automatically checks if the model is locally loaded, and if not, **automatically pulls it** from the Ollama library.
2. **Hash-based fallback** — always available, no external API keys or Docker dependencies required for offline testing (Go-native consistent hashing).

## Prerequisites

- [Go 1.25+](https://go.dev/dl/)
- Docker & Docker Compose
- [Gemini CLI](https://github.com/google-gemini/gemini-cli) (`npm install -g @google/gemini-cli`)
- *Optional:* Ollama running locally (for local semantic embeddings)

## Install

1. Start the ChromaDB container:
   ```bash
   docker compose -f server/docker-compose.yml up -d chromadb
   ```

2. Run the installation script:
   ```bash
   chmod +x install.sh && ./install.sh
   ```

The script builds the Go binary into `server/mcp-server` and links the extension with `gemini extensions link`.

Then just run:
```bash
gemini
```

The `save_data`, `query_data`, `get_all_data`, and `delete_data` tools are immediately available.

## Uninstall

```bash
gemini extensions unlink generic-data
```

---

## Memory scopes

Every item is stored with a `scope` and optional `target_id`:

| Scope | Purpose | Example `target_id` |
|---|---|---|
| `task` | Ephemeral — debug logs, investigation notes | `TASK-101`, `fix-cors-bug` |
| `project` | Persistent — patterns, rules, solved issues | `my-api`, `frontend` |
| `global` | Universal preferences across all projects | *(empty)* |

---

## The Wrap-up Loop

At the end of a task, trigger a consolidation:

**Trigger**: `Task complete`, `Wrap up`, or `/wrapup <task_id>`

1. **Retrieve** all `task` scope items for the given ID
2. **Compress** — extract root cause and key solution
3. **Promote** — save a concise rule to `project` scope
4. **Cleanup** — delete raw task logs to prevent bloat

---

## MCP Tools

| Tool | Description | Parameters |
|---|---|---|
| `save_data` | Embed and store an item | `content`, `scope`, `target_id`, `tags` |
| `query_data` | Semantic similarity search | `query`, `scope` (opt), `target_id` (opt) |
| `get_all_data` | List all items for a scope/target | `scope`, `target_id` |
| `delete_data` | Delete all items for a scope/target | `scope`, `target_id` |

---

## Verification & Testing

We provide robust, automated test suites to verify compile and runtime functionality:

1. **Unit Tests**: Check Go logic mock databases:
   ```bash
   cd server && go test -v ./...
   ```

2. **Server Heartbeat Check**: Verifies compile and basic stdio JSON-RPC initialization:
   ```bash
   ./verify_server.sh
   ```

3. **Full Integration Scenario**: Starts ChromaDB, compiles the server, and runs a sequential save -> query -> delete pipeline over stdio using coprocesses:
   ```bash
   ./verify_integration.sh
   ```

## Data storage

- Vector index & metadata: Persisted via Docker volume `chroma_data` inside ChromaDB.
- Legacy migration: if `data.json` exists from an older version, items are automatically migrated to ChromaDB on the first startup, and the source file is safely truncated to `{}`.

## Troubleshooting

- **ChromaDB connection issues**: Ensure the ChromaDB container is running by typing `docker ps`.
- **Model pull failures**: Pulling `nomic-embed-text` requires an internet connection during the first run. If it fails or times out, the server falls back to consistent hashing.
- **WSL 2 Docker Desktop Errors**: If you encounter credential helper issues under WSL, run `./verify_integration.sh` which automatically isolates `DOCKER_CONFIG`.
