# MemoryArchitect Architecture

The MemoryArchitect skill uses a Go-based MCP server to interface with ChromaDB.

## Schema
- **Collection**: `gemini_coding_memory`
- **Metadata**:
  - `tags`: Comma-separated search tags.
  - `project_id`: Unique identifier for the project context.

## Connection
The extension communicates via **stdio** (JSON-RPC 2.0). No network port required.
