# 🧠 MemoryArchitect

**MemoryArchitect** is an advanced AI coding assistant equipped with a multi-tiered, persistent vector database (via MCP) and an automated reflection protocol (the **Ralph Loop**) for long-term knowledge retention.

Unlike standard agents that rely on ephemeral file-based context, MemoryArchitect uses a robust, Dockerized Go server to store and retrieve project rules, architectural decisions, and task history.

---

## 🚀 Quick Start

### 1. Prerequisites
- **Docker**: For running the memory server in a minimal, isolated container.
- **Node.js**: For the Gemini CLI extension.
- **Go 1.25+**: Only if you wish to build the server binary locally without Docker.

### 2. Installation
Run the distribution setup script to build the Docker image and prepare the extension:
```bash
chmod +x setup_dist.sh
./setup_dist.sh
```
*The script will prompt you for an optional `GITHUB_TOKEN` or other secrets, which will be stored in a local `.memory-env` file and propagated to the container.*

### 3. Usage
Launch the Gemini CLI with the MemoryArchitect skill and Dockerized backend:
```bash
./run_dist.sh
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
