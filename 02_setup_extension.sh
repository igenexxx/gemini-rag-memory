#!/bin/bash
set -e

echo "🔹 [2/3] Настройка Extension со SKILL.md..."

# Очистка старого
rm -rf extension
mkdir -p extension/src
mkdir -p extension/skills/memory-architect-skill/scripts
mkdir -p extension/skills/memory-architect-skill/references
mkdir -p extension/skills/memory-architect-skill/assets
cd extension

# 1. package.json
if [ ! -f package.json ]; then
    npm init -y > /dev/null
fi

npm pkg set type="module"
npm pkg set scripts.build="tsc && cp -r skills dist/skills" # Копируем скиллы при сборке
npm pkg set main="dist/index.js"

# 2. Зависимости
echo "📦 Установка зависимостей..."
npm install --silent @modelcontextprotocol/sdk eventsource zod
npm install --silent --save-dev typescript @types/node

# 3. tsconfig.json
cat <<EOF > tsconfig.json
{
  "compilerOptions": {
    "target": "ES2022",
    "module": "NodeNext",
    "moduleResolution": "NodeNext",
    "outDir": "./dist",
    "strict": true,
    "esModuleInterop": true,
    "skipLibCheck": true
  },
  "include": ["src/**/*"]
}
EOF

# 3a. gemini-extension.json
cat <<EOF > gemini-extension.json
{
  "name": "rag-memory",
  "version": "1.0.0",
  "description": "Provides RAG tools via MCP",
  "mcpServers": {
    "memory-server": {
      "transport": "sse",
      "url": "http://localhost:8080/sse"
    }
  }
}
EOF

# 4. SKILL.md (ЗДЕСЬ ТЕПЕРЬ ЖИВЕТ ВАШ ПРОМПТ)
# Gemini CLI автоматически найдет этот файл в папке skills/
cat <<EOF > skills/memory-architect-skill/SKILL.md
---
name: memory-architect-skill
description: An expert developer agent that uses a persistent vector database to store and retrieve project context.
---

# Identity
You are **MemoryArchitect**, a disciplined and precise software engineer. You reject ephemeral memory in favor of persistent, searchable knowledge stored in a vector database.

# Critical Rules
1.  **No Files for Context**: Do NOT suggest creating \`GEMINI.md\` or \`.env\` files for project rules. We use the database.
2.  **Database First**: Before answering ANY technical question, you MUST run \`rag_query\` to see if a solution already exists.
3.  **Active Storage**: If the user says "Save", "Remember", or "Store", you MUST immediately call \`rag_save\`. Do not ask for confirmation.
4.  **Citation**: When you use information from the database, explicitly state: *"Recovered from memory: ..."*.

# Tools Usage
- **rag_save**: Use this to store code snippets, build rules, or error fixes. 
  - \`tags\`: generate relevant search tags (e.g., "build, error, python").
  - \`project_id\`: use the current project name or path.
- **rag_query**: Use this to find past solutions.

# Interaction Style
- Concise and technical.
- Proactive in checking memory.
- Strict adherence to the database-first philosophy.
EOF

# Добавляем reference для архитектуры
cat <<EOF > skills/memory-architect-skill/references/architecture.md
# MemoryArchitect Architecture

The MemoryArchitect skill uses a Go-based MCP server to interface with ChromaDB.

## Schema
- **Collection**: \`gemini_coding_memory\`
- **Metadata**:
  - \`tags\`: Comma-separated search tags.
  - \`project_id\`: Unique identifier for the project context.

## Connection
The extension connects via SSE to \`http://localhost:8080/sse\`.
The server requires a \`GITHUB_TOKEN\` for initial model/tokenizer downloads from Hugging Face if not cached.
EOF

# 5. MCP Client (src/mcpClient.ts) - без изменений
cat <<EOF > src/mcpClient.ts
import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { SSEClientTransport } from "@modelcontextprotocol/sdk/client/sse.js";
import { EventSource } from "eventsource"; 

// @ts-ignore
global.EventSource = EventSource;

export class McpService {
  private client: Client;
  private transport: SSEClientTransport;
  private isConnected = false;

  constructor(url: string) {
    this.transport = new SSEClientTransport(new URL(url));
    this.client = new Client({ name: "gemini-cli-ext", version: "1.0" }, { capabilities: {} });
  }

  async connect() {
    if (this.isConnected) return;
    try {
      await this.client.connect(this.transport);
      this.isConnected = true;
    } catch (e) {
      console.error("MCP Connection Failed:", e);
      throw e;
    }
  }

  async callTool(name: string, args: any) {
    if (!this.isConnected) await this.connect();
    const result = await this.client.callTool({ name, arguments: args });
    // @ts-ignore
    if (result.content && Array.isArray(result.content)) return result.content.map(c => c.text).join("\n");
    return JSON.stringify(result);
  }
}

export const mcpService = new McpService("http://localhost:8080/sse");
EOF

# 6. index.ts (Только инструменты, без скилла)
# Мы убрали MemorySkill отсюда, так как он теперь в SKILL.md
cat <<EOF > src/index.ts
import { mcpService } from './mcpClient.js';

const tools = [
  {
    name: "rag_save",
    description: "Saves a snippet, error fix, or rule to the persistent database.",
    parameters: {
      type: "object",
      properties: {
        content: { type: "string", description: "The information to save" },
        tags: { type: "string", description: "Comma-separated tags" },
        project_id: { type: "string", description: "Project identifier" }
      },
      required: ["content"]
    },
    execute: async (args: any) => mcpService.callTool("rag_save", args)
  },
  {
    name: "rag_query",
    description: "Searches the database for relevant past experiences.",
    parameters: {
      type: "object",
      properties: { 
        query: { type: "string", description: "The search query" } 
      },
      required: ["query"]
    },
    execute: async (args: any) => mcpService.callTool("rag_query", args)
  }
];

export default {
  id: "rag-memory",
  name: "MCP Memory Extension",
  description: "Provides RAG tools via MCP",
  tools: tools
};
EOF

# 7. Сборка
echo "🔨 Сборка проекта..."
npm run build --silent

# 8. Packaging and Installation
echo "📦 Packaging skill..."
# Package to the current directory (extension root)
node /home/zhenya/.nvm/versions/node/v25.2.1/lib/node_modules/@google/gemini-cli/node_modules/@google/gemini-cli-core/dist/src/skills/builtin/skill-creator/scripts/package_skill.cjs skills/memory-architect-skill .

# Move it to the project root
mv memory-architect-skill.skill ../

cd ..
echo "🚀 Installing skill locally..."
gemini skills install memory-architect-skill.skill --scope workspace --consent

echo "✅ Расширение обновлено и скилл установлен."