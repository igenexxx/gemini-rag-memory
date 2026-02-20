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
