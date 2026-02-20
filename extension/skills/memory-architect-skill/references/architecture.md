# MemoryArchitect Architecture

The MemoryArchitect skill uses a Go-based MCP server to interface with ChromaDB.

## Schema
- **Collection**: `gemini_coding_memory`
- **Metadata**:
  - `tags`: Comma-separated search tags.
  - `project_id`: Unique identifier for the project context.

## Connection
The extension connects via SSE to `http://localhost:8080/sse`.
The server requires a `GITHUB_TOKEN` for initial model/tokenizer downloads from Hugging Face if not cached.
