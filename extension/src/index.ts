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
