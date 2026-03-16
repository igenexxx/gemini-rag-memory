# Conversion Report: General Use Data Persistence MCP Server

## What Was Done

This project was successfully transformed from a highly specific "MemoryArchitect RAG" agent to a **General Purpose Data Persistence Extension** compatible with the Google Gemini CLI via the Model Context Protocol (MCP). The transformation removes hardcoded "Ralph Loop" or personal avatar assumptions and empowers you with a simple, agnostic Key-Value context database.

### 1. The Backend (Go MCP Server)
- **Generic Terminology**: The core structs and storage endpoints were rewritten (e.g., `Memory` -> `DataItem`, `memory.json` -> `data.json`).
- **Flexible Architectures**: Code was refactored to conditionally allow *both* modes of communication via the `-transport` flag:
  - `-transport=stdio`: Default for local CLI workflows like Gemini standard interactions.
  - `-transport=sse`: For containerized remote web interactions (exposing port `8080`).
- **Docker Compose Adaptations**: The `docker-compose.yml` and `Dockerfile` logic were adjusted to compile `mcp-server` and immediately mount the generic `data.json` volume using SSE.

### 2. The Gemini Extension (TypeScript)
- **Tool Proxies**: We swapped the extension tools mapping. Instead of proxying `save_memory`, the extension now elegantly proxies generic handlers (`save_data`, `query_data`, `get_all_data`, `delete_data`) bridging the standard TS abstractions directly into the Go CLI process over `stdio`.
- **NPM Package**: Internal metadata (`package.json`, `gemini-extension.json`) was updated to identify fully as `generic-data-extension`.

### 3. Agent Skill Guidelines (`SKILL.md`)
- The internal agent logic (`extension/skills/generic-data-skill/SKILL.md`) was completely overhauled to maintain broad workflow assistance scopes:
  - `task` for isolated loops and debugging contexts.
  - `project` for repository best-practices.
  - `global` for general user settings.

---

## How to Use 

We've simplified the execution flow using modern NPM Scripts and dedicated bash workflows.

### Method 1: The Quick Start Script
From the root of the project, simply run the end-to-end wrapper script, which compiles everything, registers the server with `gemini mcp add`, and launches the custom assistant:
```bash
./run_generic_agent.sh
```

### Method 2: Manually via NPM NPM Scripts
Inside the `extension/` folder, the flow has been packaged into npm primitives if you're actively working on the TS payload:
1. `npm run build:server` – Builds only the underlying Go binary.
2. `npm run build` – Transpiles your local TS into `dist/`.
3. `npm run sync:gemini` – Copies these tools right into your `~/.gemini/extensions/` root.
4. **`npm start`** – Effectively chains the entire workflow natively (`build:server` -> `build` -> `sync` -> `gemini start`).

### Example Agent Interactions
Once launched inside Gemini, try prompts like:
- *"Save this data: using React Query efficiently. scope: project, target_id: my-react-app"*
- *"Can you query data for rules about the my-react-app architecture?"*
- *"I'm going to start debugging a typescript error, please open a fresh loop with target_id: TS-DEBUG"* 
