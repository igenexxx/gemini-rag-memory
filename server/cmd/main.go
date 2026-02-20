package main

import (
	"context"
	"fmt"
	"log"
	"os"

	// Chroma v2 API
	chroma "github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const CollectionName = "gemini_coding_memory"

func main() {
	chromaURL := os.Getenv("CHROMA_URL")
	if chromaURL == "" {
		chromaURL = "http://localhost:8000"
	}

	// Клиент Chroma v2
	client, err := chroma.NewHTTPClient(chroma.WithBaseURL(chromaURL))
	if err != nil {
		log.Fatalf("Error creating client: %s \n", err)
	}

	ctx := context.Background()
	col, err := client.GetOrCreateCollection(ctx, CollectionName)
	if err != nil {
		log.Printf("Warning: Collection init issue: %v", err)
	}

	s := server.NewMCPServer("Gemini Memory RAG", "1.0.0", server.WithLogging())

	// --- TOOL: Rag Save ---
	s.AddTool(mcp.NewTool("rag_save",
		mcp.WithDescription("Save a coding rule or error fix to ChromaDB."),
		mcp.WithString("content", mcp.Required(), mcp.Description("Content")),
		mcp.WithString("tags", mcp.DefaultString("general"), mcp.Description("Tags")),
		mcp.WithString("project_id", mcp.DefaultString("global"), mcp.Description("Project ID")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		
		var content, tags, pid string
		// Безопасное приведение типов для map[string]interface{}
		if args, ok := request.Params.Arguments.(map[string]interface{}); ok {
			content, _ = args["content"].(string)
			tags, _ = args["tags"].(string)
			pid, _ = args["project_id"].(string)
		} else {
			return mcp.NewToolResultError("Invalid arguments format"), nil
		}

		id := uuid.New().String()

		// Chroma v2 Add
		err := col.Add(ctx,
			chroma.WithIDs(chroma.DocumentID(id)), 
			chroma.WithTexts(content),
			chroma.WithMetadatas(
				chroma.NewDocumentMetadata(
					chroma.NewStringAttribute("tags", tags),
					chroma.NewStringAttribute("project_id", pid),
				),
			),
		)

		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("DB Error: %v", err)), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Saved to memory (ID: %s)", id)), nil
	})

	// --- TOOL: Rag Query ---
	s.AddTool(mcp.NewTool("rag_query",
		mcp.WithDescription("Search ChromaDB for relevant memories."),
		mcp.WithString("query", mcp.Required(), mcp.Description("Search query")),
	), func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		
		var query string
		if args, ok := request.Params.Arguments.(map[string]interface{}); ok {
			query, _ = args["query"].(string)
		}

		qr, err := col.Query(ctx,
			chroma.WithQueryTexts(query),
			chroma.WithNResults(3),
			chroma.WithInclude(chroma.IncludeDocuments, chroma.IncludeMetadatas),
		)
		
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Query Error: %v", err)), nil
		}

		docsGroups := qr.GetDocumentsGroups()
		if len(docsGroups) == 0 || len(docsGroups[0]) == 0 {
			return mcp.NewToolResultText("No relevant memories found."), nil
		}

		resp := "Found memories:\n"
		for _, doc := range docsGroups[0] {
			resp += fmt.Sprintf("- %s\n", doc)
		}
		
		// FIX: Добавлено ", nil" (возврат ошибки)
		return mcp.NewToolResultText(resp), nil
	})

	log.Println("🚀 MCP Server running on :8080/sse")
	
	// Запуск SSE
	sseServer := server.NewSSEServer(s)
	if err := sseServer.Start(":8080"); err != nil {
		log.Fatal(err)
	}
}
