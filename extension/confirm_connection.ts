import { mcpService } from './src/mcpClient.js';

async function test() {
  try {
    console.log("Attempting to connect and query memory...");
    const result = await mcpService.callTool("query_memory", { query: "past rules" });
    console.log("Connection successful! Result:");
    console.log(result);
  } catch (error) {
    console.error("Connection failed:", error);
    process.exit(1);
  }
}

test();
