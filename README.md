# Gemini Memory RAG Agent Knowledge

A persistent knowledge base for Gemini CLI, using **ChromaDB** as a vector store and a **Go-based MCP Server** to provide long-term memory for your AI agent.

## Features
- **Persistent Memory**: Store coding rules, project context, and bug fixes in a local vector database.
- **Semantic Search**: Retrieve relevant past solutions using the `query_memory` tool.
- **MemoryArchitect Skill**: A specialized persona that automatically manages and uses the knowledge base.
- **MCP Integration**: Compatible with Gemini CLI via Model Context Protocol (MCP) over SSE.

## System Components
1.  **Vector Database**: [ChromaDB](https://www.trychroma.com/) running in a Docker container.
2.  **MCP Server**: A Go application that acts as a bridge between the agent and ChromaDB.
3.  **Gemini Extension**: A TypeScript extension providing `save_memory` and `query_memory` tools.
4.  **Skill**: The `memory-architect-skill` which implements the "database-first" philosophy.

---

## Installation

### 1. Prerequisites
- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/install/)
- [Go 1.25+](https://go.dev/dl/)
- [Node.js 20+](https://nodejs.org/)
- [Gemini CLI](https://github.com/google/gemini-cli)
- [GitHub CLI (gh)](https://cli.github.com/) - *Required for initial tokenizer downloads from Hugging Face.*

### 2. Setup Server
Build and start the backend services:
```bash
# Create a .env file for the GitHub token
echo "GITHUB_TOKEN=$(gh auth token)" > server/.env

# Start services
docker compose -f server/docker-compose.yml up -d
```

### 3. Setup Extension
Build the TypeScript extension and package the skill:
```bash
cd extension
npm install
npm run build
cd ..
```

### 4. Install the Skill
The pre-packaged `.skill` file is located in the root directory.
```bash
gemini skills install memory-architect-skill.skill --scope workspace
```

### 5. Configure Gemini CLI
Add the MCP server to your project's configuration:
```bash
gemini mcp add --transport sse memory http://localhost:8080/sse
```

---

## Usage

### Activating the Skill
In your Gemini CLI session, activate the skill:
```text
/skills reload
Use skill 'memory-architect-skill'
```

### Manual Tool Calls
You can also use the tools directly:
- `save_memory(content, tags?, project_id?)`: Store new information.
- `query_memory(query)`: Search for relevant past experiences.

### Key Rules (MemoryArchitect)
1.  **No Files for Context**: Replaces `GEMINI.md` or `.env` for project-wide rules.
2.  **Database First**: Always queries the database before answering technical questions.
3.  **Active Storage**: Automatically stores important facts when told to "remember" or "save".

## Project Structure
- `server/`: Go-based MCP server and Docker orchestration.
- `extension/`: TypeScript MCP client and skill definition.
- `memory-architect-skill.skill`: Distributable skill package.
- `install_all.sh`: Helper script to automate the entire setup.

---

## Troubleshooting
- **403 Forbidden on Startup**: Ensure your `GITHUB_TOKEN` is correctly set in `server/.env`. This is needed for downloading embedding models.
- **Server Not Found**: Check if `docker ps` shows both `server-mcp-server-1` and `server-chromadb-1` as "Up".
