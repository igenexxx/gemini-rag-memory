import { mcpService } from './dist/mcpClient.js';

async function test() {
  try {
    console.log("--- Starting direct MCP tool test ---");
    
    // 1. Connect
    await mcpService.connect();
    console.log("Connected to server.");

    // 2. Save memory
    const saveResult = await mcpService.callTool("save_memory", {
      content: "Test memory context",
      scope: "project",
      target_id: "test-project",
      tags: "test, architecture"
    });
    console.log("Save Result:", saveResult);

    // 3. Query memory
    const queryResult = await mcpService.callTool("query_memory", {
      query: "Test memory",
      scope: "project",
      target_id: "test-project"
    });
    console.log("Query Result:", queryResult);

    // 4. Get all (Ralph Loop)
    const getAllResult = await mcpService.callTool("get_all_memories", {
      scope: "project",
      target_id: "test-project"
    });
    console.log("Get All Result:", getAllResult);

    // 5. Delete (Clean up)
    const deleteResult = await mcpService.callTool("delete_memories", {
      scope: "project",
      target_id: "test-project"
    });
    console.log("Delete Result:", deleteResult);

    console.log("--- All tests completed successfully ---");
    process.exit(0);
  } catch (e) {
    console.error("--- Test failed ---");
    console.error(e);
    process.exit(1);
  }
}

test();
