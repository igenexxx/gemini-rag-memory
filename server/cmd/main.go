package main

import (
"context"
"encoding/json"
"flag"
"fmt"
"log"
"net/http"
"os"
"strings"
"sync"
"time"

"github.com/google/uuid"
"github.com/mark3labs/mcp-go/mcp"
"github.com/mark3labs/mcp-go/server"
)

type DataItem struct {
	ID       string `json:"id"`
	Content  string `json:"content"`
	Scope    string `json:"scope"`
	TargetID string `json:"target_id"`
	Tags     string `json:"tags"`
}

var (
dataStore = make(map[string]DataItem)
mu        sync.Mutex
dbFile    = "data.json"
)

func loadData() {
	mu.Lock()
	defer mu.Unlock()
	data, err := os.ReadFile(dbFile)
	if err == nil {
		if err := json.Unmarshal(data, &dataStore); err != nil {
			log.Printf("Error unmarshaling data: %v", err)
		}
	}
}

func saveDataToFile() {
	data, err := json.MarshalIndent(dataStore, "", "  ")
	if err != nil {
		log.Printf("Error marshaling data: %v", err)
		return
	}
	if err := os.WriteFile(dbFile, data, 0644); err != nil {
		log.Printf("Error writing data file: %v", err)
	}
}

func main() {
	transport := flag.String("transport", "stdio", "Transport to use: sse or stdio")
	flag.Parse()

	log.SetFlags(log.LstdFlags | log.Lshortfile)
	loadData()

	s := server.NewMCPServer("Generic Data Server", "1.0.0", server.WithLogging())

	s.AddTool(mcp.NewTool("save_data",
mcp.WithDescription("Save a data item with scope and target_id."),
mcp.WithString("content", mcp.Required(), mcp.Description("Data content")),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope: task, project, or global")),
		mcp.WithString("target_id", mcp.Description("Task ID, project name, or empty for global")),
		mcp.WithString("tags", mcp.Description("Comma-separated tags")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok { return mcp.NewToolResultError("Invalid arguments"), nil }
		content, _ := args["content"].(string)
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)
		tags, _ := args["tags"].(string)

		id := uuid.New().String()
		mu.Lock()
		dataStore[id] = DataItem{ID: id, Content: content, Scope: scope, TargetID: targetID, Tags: tags}
		saveDataToFile()
		mu.Unlock()

		return mcp.NewToolResultText(fmt.Sprintf("Data saved (ID: %s, Scope: %s)", id, scope)), nil
	})

	s.AddTool(mcp.NewTool("query_data",
mcp.WithDescription("Search data items by query and optional scope/target_id."),
mcp.WithString("query", mcp.Required(), mcp.Description("Search query")),
		mcp.WithString("scope", mcp.Description("Filter by scope")),
		mcp.WithString("target_id", mcp.Description("Filter by target_id")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok { return mcp.NewToolResultError("Invalid arguments"), nil }
		query, _ := args["query"].(string)
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)

		mu.Lock()
		defer mu.Unlock()
		var found []string
		for _, item := range dataStore {
			if scope != "" && item.Scope != scope { continue }
			if targetID != "" && item.TargetID != targetID { continue }
			if strings.Contains(strings.ToLower(item.Content), strings.ToLower(query)) ||
				strings.Contains(strings.ToLower(item.Tags), strings.ToLower(query)) {
				found = append(found, fmt.Sprintf("- [%s] %s", item.Scope, item.Content))
			}
		}
		if len(found) == 0 { return mcp.NewToolResultText("No relevant data items found."), nil }
		return mcp.NewToolResultText("💡 [Data Recalled]:\n" + strings.Join(found, "\n")), nil
	})

	s.AddTool(mcp.NewTool("get_all_data",
mcp.WithDescription("Retrieve all data items for a specific scope and target_id."),
mcp.WithString("scope", mcp.Required(), mcp.Description("Scope: task, project, or global")),
		mcp.WithString("target_id", mcp.Required(), mcp.Description("Task ID or project name")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok { return mcp.NewToolResultError("Invalid arguments"), nil }
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)

		mu.Lock()
		defer mu.Unlock()
		var found []string
		for _, item := range dataStore {
			if item.Scope == scope && item.TargetID == targetID {
				found = append(found, fmt.Sprintf("- %s", item.Content))
			}
		}
		if len(found) == 0 { return mcp.NewToolResultText("No data items found for this scope/target."), nil }
		return mcp.NewToolResultText(fmt.Sprintf("Data items for %s (%s):\n", scope, targetID) + strings.Join(found, "\n")), nil
	})

	s.AddTool(mcp.NewTool("delete_data",
mcp.WithDescription("Delete all data items for a specific scope and target_id."),
mcp.WithString("scope", mcp.Required(), mcp.Description("Scope to delete")),
		mcp.WithString("target_id", mcp.Required(), mcp.Description("Target ID to delete")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]interface{})
		if !ok { return mcp.NewToolResultError("Invalid arguments"), nil }
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)

		mu.Lock()
		var toDelete []string
		for id, item := range dataStore {
			if item.Scope == scope && item.TargetID == targetID {
				toDelete = append(toDelete, id)
			}
		}
		for _, id := range toDelete { delete(dataStore, id) }
		saveDataToFile()
		mu.Unlock()

		return mcp.NewToolResultText(fmt.Sprintf("Deleted %d data items for %s (%s).", len(toDelete), scope, targetID)), nil
	})

	if *transport == "sse" {
		log.Println("🚀 Generic Data Server (SSE Mode) running on :8080")
		sseServer := server.NewSSEServer(s)
		http.Handle("/sse", sseServer)
		http.Handle("/messages", sseServer)

		httpServer := &http.Server{
			Addr:         ":8080",
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  60 * time.Second,
		}

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server Error: %v", err)
		}
	} else if *transport == "stdio" {
		log.Println("🚀 Generic Data Server (STDIO Mode) starting...")
		if err := server.ServeStdio(s); err != nil {
			log.Fatalf("Server Error: %v", err)
		}
	} else {
		log.Fatalf("Unknown transport mechanism specified: %s", *transport)
	}
}
