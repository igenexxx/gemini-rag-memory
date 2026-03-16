# Gemini CLI RAG Memory Extension

A persistent, semantic memory extension for [Gemini CLI](https://github.com/google-gemini/gemini-cli). Unlike the built-in `save_memory` tool (which dumps everything into the context window), this extension stores data in a local **vector database** and retrieves only what's relevant via **cosine similarity search** — no context bloat, no degradation as your knowledge base grows.

No Docker. No cloud. No API keys required (falls back gracefully). One command to install.

## How it differs from built-in Gemini memory

| | Built-in `save_memory` | This extension |
|---|---|---|
| Storage | Markdown file appended to `GEMINI.md` | Vector DB (chromem-go, persisted to disk) |
| Retrieval | Whole file injected into every session | Semantic similarity query, on-demand |
| Scale | Degrades as it grows (context bloat) | Scales — only top-K relevant items returned |
| Scope | Global only | `task` / `project` / `global` + `target_id` |
| Search | None (model reads everything) | Cosine similarity with % scores |

## How it works

- A Go binary (`mcp-server`) runs as an MCP stdio server, spawned automatically by Gemini CLI.
- Items are embedded and stored in a local [chromem-go](https://github.com/philippgille/chromem-go) vector database.
- `query_data` performs semantic search — results ranked by similarity, not keyword match.
- A `GEMINI.md` context file and skill guide the model on when and how to use the tools.

### Embedding backends (auto-selected in priority order)

1. **Gemini `text-embedding-004`** — if `GEMINI_API_KEY` is set (768-dim, true semantic)
2. **Ollama `nomic-embed-text`** — if Ollama is running locally (semantic, no API key)
3. **Hash-based fallback** — always available, no dependencies (512-dim, bigram bag-of-words)

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- [Gemini CLI](https://github.com/google-gemini/gemini-cli) (`npm install -g @google/gemini-cli`)

## Install

```bash
git clone https://github.com/igenexxx/gemini-rag-memory
cd gemini-rag-memory
chmod +x install.sh && ./install.sh
```

The script builds the Go binary into `extension/mcp-server` and links the extension with `gemini extensions link`.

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

## Data storage

- Vector index: `extension/chromem-data/` (chromem-go persistent DB)
- Metadata sidecar: `extension/metadata.json` (for exact-match listing and deletion)
- Legacy migration: if `data.json` exists from an older version, items are automatically re-embedded and migrated on first run

## Troubleshooting

- **Wrong embedding quality**: Set `GEMINI_API_KEY` for true semantic search; check startup logs to see which backend was selected.
- **Extension not found**: Run `gemini extensions list` to confirm it's linked; re-run `install.sh` if needed.
- **Build fails**: Ensure Go 1.21+ is installed (`go version`).
