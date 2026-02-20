import { Client } from "@modelcontextprotocol/sdk/client/index.js";
import { StdioClientTransport } from "@modelcontextprotocol/sdk/client/stdio.js";
import { CallToolResultSchema } from "@modelcontextprotocol/sdk/types.js";

// Utility to parse command string into parts, handling quotes
function parseCommand(cmd: string): { command: string, args: string[] } {
  const parts = cmd.match(/(?:[^\s"]+|"[^"]*")+/g) || [];
  const cleanParts = parts.map(p => p.startsWith('"') && p.endsWith('"') ? p.slice(1, -1) : p);
  
  if (cleanParts.length === 0) return { command: "", args: [] };
  return {
    command: cleanParts[0],
    args: cleanParts.slice(1)
  };
}

export class McpService {
  private client: Client;
  private transport: StdioClientTransport;
  private isConnected = false;
  private connectionPromise: Promise<void> | null = null;

  constructor(commandStr: string) {
    const { command, args } = parseCommand(commandStr);
    
    // We need to pass environment variables that the extension might need, 
    // though for Docker stdio, the host environment is less critical than the container's.
    const env: Record<string, string> = {};
    for (const [key, value] of Object.entries(process.env)) {
      if (value !== undefined) env[key] = value;
    }

    this.transport = new StdioClientTransport({
      command: command,
      args: args,
      env: env
    });

    this.client = new Client(
      { name: "memory-architect-ext", version: "2.2.0" },
      { capabilities: {} }
    );
  }

  async connect(retries = 3, backoff = 500): Promise<void> {
    if (this.isConnected) return;
    if (this.connectionPromise) return this.connectionPromise;

    this.connectionPromise = (async () => {
      for (let attempt = 1; attempt <= retries; attempt++) {
        try {
          process.stderr.write(`Connecting to MCP server (Attempt ${attempt}/${retries})...\n`);
          
          const timeoutPromise = new Promise((_, reject) => 
            setTimeout(() => reject(new Error("Connection timeout")), 10000)
          );

          await Promise.race([
            this.client.connect(this.transport),
            timeoutPromise
          ]);

          this.isConnected = true;
          process.stderr.write("Successfully connected to MCP server via stdio.\n");
          return;
        } catch (e) {
          process.stderr.write(`Connection failed: ${e instanceof Error ? e.message : String(e)}\n`);
          if (attempt === retries) throw e;
          await new Promise(resolve => setTimeout(resolve, backoff));
          backoff *= 2;
        }
      }
    })();

    try {
      await this.connectionPromise;
    } finally {
      this.connectionPromise = null;
    }
  }

  async callTool(name: string, args: any) {
    if (!this.isConnected) {
      await this.connect();
    }

    try {
      const response = await this.client.callTool({
        name,
        arguments: args
      });

      const result = CallToolResultSchema.parse(response);

      if (result.isError) {
        throw new Error(result.content.map(c => ("text" in c) ? c.text : JSON.stringify(c)).join("\n"));
      }

      if (result.content && Array.isArray(result.content)) {
        return result.content.map(c => ("text" in c) ? c.text : JSON.stringify(c)).join("\n");
      }
      return JSON.stringify(result);
    } catch (e) {
      process.stderr.write(`Error calling tool ${name}: ${e instanceof Error ? e.message : String(e)}\n`);
      throw e;
    }
  }
}

const defaultCommand = "/home/zhenya/projects/personal/rag_agent_knowledge/init/server/server";
const commandStr = process.env.MEMORY_SERVER_PATH || defaultCommand;

export const mcpService = new McpService(commandStr);
