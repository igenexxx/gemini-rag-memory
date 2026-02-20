import { mcpService } from './mcpClient.js';

const tools = [
  {
    name: "save_memory",
    description: "Saves a snippet, error fix, or rule with scope and target_id.",
    parameters: {
      type: "object",
      properties: {
        content: { type: "string", description: "The information to save" },
        scope: { type: "string", description: "Scope: task, project, or global" },
        target_id: { type: "string", description: "Target ID (e.g., TASK-123 or repo-name)" },
        tags: { type: "string", description: "Comma-separated tags" }
      },
      required: ["content", "scope"]
    },
    execute: async (args: any) => mcpService.callTool("save_memory", args)
  },
  {
    name: "query_memory",
    description: "Searches the database for relevant memories with optional scope filtering.",
    parameters: {
      type: "object",
      properties: { 
        query: { type: "string", description: "The search query" },
        scope: { type: "string", description: "Filter by scope" },
        target_id: { type: "string", description: "Filter by target_id" }
      },
      required: ["query"]
    },
    execute: async (args: any) => mcpService.callTool("query_memory", args)
  },
  {
    name: "get_all_memories",
    description: "Retrieves all memories for a specific scope and target_id (e.g. for Ralph Loop).",
    parameters: {
      type: "object",
      properties: { 
        scope: { type: "string", description: "Scope to retrieve" },
        target_id: { type: "string", description: "Target ID to retrieve" }
      },
      required: ["scope", "target_id"]
    },
    execute: async (args: any) => mcpService.callTool("get_all_memories", args)
  },
  {
    name: "delete_memories",
    description: "Deletes all memories for a specific scope and target_id.",
    parameters: {
      type: "object",
      properties: { 
        scope: { type: "string", description: "Scope to delete" },
        target_id: { type: "string", description: "Target ID to delete" }
      },
      required: ["scope", "target_id"]
    },
    execute: async (args: any) => mcpService.callTool("delete_memories", args)
  }
];

export default {
  id: "rag-memory",
  name: "MCP Memory Extension",
  description: "Provides Advanced RAG tools via MCP",
  tools: tools
};
