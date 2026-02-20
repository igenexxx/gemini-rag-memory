# MemoryArchitect Architecture Plan

## 🧩 Overview
The MemoryArchitect system consists of a **Go-based MCP Server** and a **TypeScript-based Gemini Extension**. 
Current issue: Connection instability via SSE (Disconnected status).
Goal: Migrate to a robust **stdio-based architecture** for local use, with a fallback to SSE if needed.

## 📦 Dependency Manifest

### Go Server (`server/go.mod`)
- `github.com/mark3labs/mcp-go`: Core MCP protocol implementation.
- `github.com/google/uuid`: Identity generation.
- `encoding/json`: Standard library for robust JSON persistence.

### TS Extension (`extension/package.json`)
- `@modelcontextprotocol/sdk`: Official client library.
- `zod`: Schema validation for tool arguments.

## 🏗️ Architecture Map
1. **Gemini CLI** (Host) -> spawns -> **TS Extension** (via Node.js).
2. **TS Extension** (Client) -> communicates via stdio -> **Go Server** (Server).
3. **Go Server** (Tool Provider) -> reads/writes -> `memory.json`.

## 🔄 Inter-Service Communication (stdio)
- **Transport**: Standard Input/Output (JSON-RPC 2.0).
- **Initialization**: 
  - Host sends `initialize` request.
  - Server responds with capabilities (tools: `save_memory`, `query_memory`, `get_all_memories`, `delete_memories`).
- **Tool Execution**:
  - Host sends `callTool`.
  - Server executes logic and returns `CallToolResult`.

## 🛡️ Error Handling & Robustness
1. **Timeouts**: 
   - Global timeout for tool calls: 10 seconds.
   - Connection timeout in TS client: 5 seconds.
2. **Exponential Backoff**:
   - Implemented in the TS client `connectWithRetry` logic.
   - Initial delay: 500ms, Multiplier: 2, Max attempts: 3.
3. **Graceful Degradation**:
   - If `memory.json` is corrupted, the server initializes an empty store and logs the error.
   - If the Go binary fails to start, the TS extension returns a descriptive error message to the CLI.

## 📝 Implementation Steps
1. **Refactor `server/cmd/main.go`**:
   - Switch from `NewSSEServer` to `NewStdioServer`.
   - Ensure all tools use proper error wrapping and logging.
2. **Update `extension/src/mcpClient.ts`**:
   - Use `StdioClientTransport` to spawn the Go server as a child process.
   - Implement `connectWithRetry` with backoff.
3. **Update `extension/gemini-extension.json`**:
   - Change `transport` to `stdio`.
   - Update command to point to the built Go binary.
4. **Update `extension/src/index.ts`**:
   - Export tools using `StdioClientTransport`.
