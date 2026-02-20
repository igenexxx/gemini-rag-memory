package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type Memory struct {
	ID       string `json:"id"`
	Content  string `json:"content"`
	Scope    string `json:"scope"`
	TargetID string `json:"target_id"`
	Tags     string `json:"tags"`
}

var (
	memoryStore = make(map[string]Memory)
	mu          sync.Mutex
	dbFile      = "memory.json"
)

func loadMemory() {
	mu.Lock()
	defer mu.Unlock()
	data, err := os.ReadFile(dbFile)
	if err == nil {
		if err := json.Unmarshal(data, &memoryStore); err != nil {
			log.Printf("Error unmarshaling memory: %v", err)
		}
	}
}

func saveMemoryToFile() {
	data, err := json.MarshalIndent(memoryStore, "", "  ")
	if err != nil {
		log.Printf("Error marshaling memory: %v", err)
		return
	}
	if err := os.WriteFile(dbFile, data, 0644); err != nil {
		log.Printf("Error writing memory file: %v", err)
	}
}

func main() {
	// For stdio transport, we must use stderr for logging to avoid polluting stdout
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	loadMemory()

	s := server.NewMCPServer("MemoryArchitect RAG", "2.2.0")

	// --- TOOL: save_memory ---
	s.AddTool(mcp.NewTool("save_memory",
		mcp.WithDescription("Save a memory with scope and target_id."),
		mcp.WithString("content", mcp.Required(), mcp.Description("Memory content")),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope: task, project, or global")),
		mcp.WithString("target_id", mcp.Description("Task ID, project name, or empty for global")),
		mcp.WithString("tags", mcp.Description("Comma-separated tags")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("Invalid arguments"), nil
		}

		content, _ := args["content"].(string)
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)
		tags, _ := args["tags"].(string)

		id := uuid.New().String()
		mu.Lock()
		memoryStore[id] = Memory{
			ID:       id,
			Content:  content,
			Scope:    scope,
			TargetID: targetID,
			Tags:     tags,
		}
		saveMemoryToFile()
		mu.Unlock()

		return mcp.NewToolResultText(fmt.Sprintf("Memory saved (ID: %s, Scope: %s)", id, scope)), nil
	})

	// --- TOOL: query_memory ---
	s.AddTool(mcp.NewTool("query_memory",
		mcp.WithDescription("Search memories by query and optional scope/target_id."),
		mcp.WithString("query", mcp.Required(), mcp.Description("Search query")),
		mcp.WithString("scope", mcp.Description("Filter by scope")),
		mcp.WithString("target_id", mcp.Description("Filter by target_id")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("Invalid arguments"), nil
		}

		query, _ := args["query"].(string)
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)

		mu.Lock()
		defer mu.Unlock()

		var found []string
		for _, mem := range memoryStore {
			if scope != "" && mem.Scope != scope {
				continue
			}
			if targetID != "" && mem.TargetID != targetID {
				continue
			}
			if strings.Contains(strings.ToLower(mem.Content), strings.ToLower(query)) ||
				strings.Contains(strings.ToLower(mem.Tags), strings.ToLower(query)) {
				found = append(found, fmt.Sprintf("- [%s] %s", mem.Scope, mem.Content))
			}
		}

		if len(found) == 0 {
			return mcp.NewToolResultText("No relevant memories found."), nil
		}

		resp := "💡 [Memory Recalled]:\n" + strings.Join(found, "\n")
		return mcp.NewToolResultText(resp), nil
	})

	// --- TOOL: get_all_memories ---
	s.AddTool(mcp.NewTool("get_all_memories",
		mcp.WithDescription("Retrieve all memories for a specific scope and target_id."),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope: task, project, or global")),
		mcp.WithString("target_id", mcp.Required(), mcp.Description("Task ID or project name")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("Invalid arguments"), nil
		}

		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)

		mu.Lock()
		defer mu.Unlock()

		var found []string
		for _, mem := range memoryStore {
			if mem.Scope == scope && mem.TargetID == targetID {
				found = append(found, fmt.Sprintf("- %s", mem.Content))
			}
		}

		if len(found) == 0 {
			return mcp.NewToolResultText("No memories found for this scope/target."), nil
		}

		resp := fmt.Sprintf("Memories for %s (%s):\n", scope, targetID) + strings.Join(found, "\n")
		return mcp.NewToolResultText(resp), nil
	})

	// --- TOOL: delete_memories ---
	s.AddTool(mcp.NewTool("delete_memories",
		mcp.WithDescription("Delete all memories for a specific scope and target_id."),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope to delete")),
		mcp.WithString("target_id", mcp.Required(), mcp.Description("Target ID to delete")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("Invalid arguments"), nil
		}

		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)

		mu.Lock()
		var toDelete []string
		for id, mem := range memoryStore {
			if mem.Scope == scope && mem.TargetID == targetID {
				toDelete = append(toDelete, id)
			}
		}
		for _, id := range toDelete {
			delete(memoryStore, id)
		}
		saveMemoryToFile()
		mu.Unlock()

		return mcp.NewToolResultText(fmt.Sprintf("Deleted %d memories for %s (%s).", len(toDelete), scope, targetID)), nil
	})

	// Start stdio server
	if err := server.ServeStdio(s); err != nil {
		log.Fatalf("Server Error: %v", err)
	}
}
