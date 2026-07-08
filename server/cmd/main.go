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
	"time"

	chroma "github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/amikos-tech/chroma-go/pkg/embeddings"
	"github.com/amikos-tech/chroma-go/pkg/embeddings/ollama"
	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// ─── Constants ────────────────────────────────────────────────────────────────

const (
	collectionName = "data"
	legacyDataFile = "./data.json"
)

// ─── App Struct ───────────────────────────────────────────────────────────────

type App struct {
	Col chroma.Collection
}

// getStringArg safely extracts and trims a string argument.
func getStringArg(args map[string]interface{}, key string) string {
	val, ok := args[key]
	if !ok || val == nil {
		return ""
	}
	str, _ := val.(string)
	return strings.TrimSpace(str)
}

// ─── MCP Tool Handlers ────────────────────────────────────────────────────────

// SaveData persists a text item with scope, target_id, and tags into ChromaDB.
func (a *App) SaveData(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := req.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("invalid arguments format"), nil
	}

	content := getStringArg(args, "content")
	scope := getStringArg(args, "scope")
	targetID := getStringArg(args, "target_id")
	tags := getStringArg(args, "tags")

	if content == "" {
		return mcp.NewToolResultError("content is required"), nil
	}
	if scope == "" {
		return mcp.NewToolResultError("scope is required"), nil
	}

	id := uuid.New().String()
	metadata, err := chroma.NewDocumentMetadataFromMap(map[string]interface{}{
		"scope":     scope,
		"target_id": targetID,
		"tags":      tags,
	})
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to construct metadata: %v", err)), nil
	}

	err = a.Col.Add(ctx,
		chroma.WithIDs(chroma.DocumentID(id)),
		chroma.WithTexts(content),
		chroma.WithMetadatas(metadata),
	)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("database save failed: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Saved ✓  id=%s  scope=%s", id, scope)), nil
}

// QueryData searches ChromaDB for semantically similar items, optionally filtered by scope/target_id.
func (a *App) QueryData(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := req.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("invalid arguments format"), nil
	}

	query := getStringArg(args, "query")
	scope := getStringArg(args, "scope")
	targetID := getStringArg(args, "target_id")

	if query == "" {
		return mcp.NewToolResultError("query is required"), nil
	}

	var opts []chroma.QueryOption
	opts = append(opts, chroma.WithQueryTexts(query))
	opts = append(opts, chroma.WithNResults(10))
	opts = append(opts, chroma.WithInclude(chroma.IncludeDocuments, chroma.IncludeMetadatas, chroma.IncludeDistances))

	// Construct metadata filter
	var filter chroma.WhereClause
	if scope != "" && targetID != "" {
		filter = chroma.And(
			chroma.EqString("scope", scope),
			chroma.EqString("target_id", targetID),
		)
	} else if scope != "" {
		filter = chroma.EqString("scope", scope)
	} else if targetID != "" {
		filter = chroma.EqString("target_id", targetID)
	}

	if filter != nil {
		opts = append(opts, chroma.WithWhere(filter))
	}

	qr, err := a.Col.Query(ctx, opts...)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("query failed: %v", err)), nil
	}

	docsGroups := qr.GetDocumentsGroups()
	if len(docsGroups) == 0 || len(docsGroups[0]) == 0 {
		return mcp.NewToolResultText("No relevant data found."), nil
	}

	metaGroups := qr.GetMetadatasGroups()
	distGroups := qr.GetDistancesGroups()

	var lines []string
	for i, doc := range docsGroups[0] {
		itemScope := "unknown"
		if len(metaGroups) > 0 && len(metaGroups[0]) > i {
			meta := metaGroups[0][i]
			if val, ok := meta.GetString("scope"); ok {
				itemScope = val
			}
		}

		simStr := "N/A"
		if len(distGroups) > 0 && len(distGroups[0]) > i {
			dist := distGroups[0][i]
			// Cosine distance similarity = 1.0 - distance
			sim := 1.0 - float32(dist)
			if sim < 0 {
				sim = 0
			}
			simStr = fmt.Sprintf("%.0f%%", sim*100)
		}

		lines = append(lines, fmt.Sprintf("- [%s] (sim=%s) %s", itemScope, simStr, doc.ContentString()))
	}

	return mcp.NewToolResultText("💡 [Semantic Recall]:\n" + strings.Join(lines, "\n")), nil
}

// GetAllData retrieves all documents for a specific scope and target_id (exact match).
func (a *App) GetAllData(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := req.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("invalid arguments format"), nil
	}

	scope := getStringArg(args, "scope")
	targetID := getStringArg(args, "target_id")

	if scope == "" {
		return mcp.NewToolResultError("scope is required"), nil
	}
	if targetID == "" {
		return mcp.NewToolResultError("target_id is required"), nil
	}

	filter := chroma.And(
		chroma.EqString("scope", scope),
		chroma.EqString("target_id", targetID),
	)

	gr, err := a.Col.Get(ctx,
		chroma.WithWhere(filter),
		chroma.WithInclude(chroma.IncludeDocuments, chroma.IncludeMetadatas),
	)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("retrieve failed: %v", err)), nil
	}

	if gr.Count() == 0 {
		return mcp.NewToolResultText("No data found for this scope/target."), nil
	}

	docs := gr.GetDocuments()
	metas := gr.GetMetadatas()

	var lines []string
	for i, doc := range docs {
		tags := ""
		if len(metas) > i {
			if t, ok := metas[i].GetString("tags"); ok && t != "" {
				tags = fmt.Sprintf(" [tags: %s]", t)
			}
		}
		lines = append(lines, "- "+doc.ContentString()+tags)
	}

	header := fmt.Sprintf("All data for %s/%s (%d items):\n", scope, targetID, gr.Count())
	return mcp.NewToolResultText(header + strings.Join(lines, "\n")), nil
}

// DeleteData deletes all documents for a specific scope and target_id.
func (a *App) DeleteData(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args, ok := req.Params.Arguments.(map[string]interface{})
	if !ok {
		return mcp.NewToolResultError("invalid arguments format"), nil
	}

	scope := getStringArg(args, "scope")
	targetID := getStringArg(args, "target_id")

	if scope == "" {
		return mcp.NewToolResultError("scope is required"), nil
	}
	if targetID == "" {
		return mcp.NewToolResultError("target_id is required"), nil
	}

	filter := chroma.And(
		chroma.EqString("scope", scope),
		chroma.EqString("target_id", targetID),
	)

	// Verify if items exist first to get the count
	gr, err := a.Col.Get(ctx,
		chroma.WithWhere(filter),
		chroma.WithInclude(chroma.IncludeMetadatas),
	)
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("verification failed: %v", err)), nil
	}

	count := gr.Count()
	if count == 0 {
		return mcp.NewToolResultText(fmt.Sprintf("No data found for %s/%s.", scope, targetID)), nil
	}

	err = a.Col.Delete(ctx, chroma.WithWhere(filter))
	if err != nil {
		return mcp.NewToolResultError(fmt.Sprintf("delete failed: %v", err)), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Deleted %d items for %s/%s.", count, scope, targetID)), nil
}

// ─── Migration from legacy data.json ─────────────────────────────────────────

type legacyItem struct {
	ID       string `json:"id"`
	Content  string `json:"content"`
	Scope    string `json:"scope"`
	TargetID string `json:"target_id"`
	Tags     string `json:"tags"`
}

func migrateFromLegacy(ctx context.Context, col chroma.Collection) {
	if _, err := os.Stat(legacyDataFile); os.IsNotExist(err) {
		return
	}
	data, err := os.ReadFile(legacyDataFile)
	if err != nil {
		return
	}
	var legacy map[string]legacyItem
	if err := json.Unmarshal(data, &legacy); err != nil || len(legacy) == 0 {
		return
	}
	log.Printf("🔄 Migrating %d items from legacy data.json to ChromaDB...", len(legacy))
	migrated := 0
	for _, item := range legacy {
		metadata, err := chroma.NewDocumentMetadataFromMap(map[string]interface{}{
			"scope":     item.Scope,
			"target_id": item.TargetID,
			"tags":      item.Tags,
		})
		if err != nil {
			log.Printf("  migration warning metadata (id=%s): %v", item.ID, err)
			continue
		}
		err = col.Add(ctx,
			chroma.WithIDs(chroma.DocumentID(item.ID)),
			chroma.WithTexts(item.Content),
			chroma.WithMetadatas(metadata),
		)
		if err != nil {
			log.Printf("  migration warning add (id=%s): %v", item.ID, err)
			continue
		}
		migrated++
	}
	log.Printf("✅ Migration complete: %d/%d items", migrated, len(legacy))
	_ = os.WriteFile(legacyDataFile, []byte("{}"), 0644)
}

// ─── Embedding Selection & Ollama Auto-Pull ──────────────────────────────────

// ollamaAvailable probes whether Ollama is reachable at baseURL.
func ollamaAvailable(baseURL string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", baseURL+"/api/version", nil)
	if err != nil {
		return false
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == 200
}

type ollamaModel struct {
	Name string `json:"name"`
}

type ollamaTagsResponse struct {
	Models []ollamaModel `json:"models"`
}

// checkOllamaModel checks if the model is locally loaded in Ollama.
func checkOllamaModel(baseURL, modelName string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", baseURL+"/api/tags", nil)
	if err != nil {
		return false
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false
	}

	var tagsResp ollamaTagsResponse
	if err := json.NewDecoder(resp.Body).Decode(&tagsResp); err != nil {
		return false
	}

	for _, m := range tagsResp.Models {
		if m.Name == modelName || m.Name == modelName+":latest" || strings.HasPrefix(m.Name, modelName+":") {
			return true
		}
	}
	return false
}

// pullOllamaModel pulls the specified model from Ollama library.
func pullOllamaModel(baseURL, modelName string) error {
	log.Printf("📥 Model '%s' not found in Ollama. Downloading model now...", modelName)

	// Ollama model download might take a few minutes depending on network. Set 5m timeout.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	payload := map[string]interface{}{
		"name":   modelName,
		"stream": false,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", baseURL+"/api/pull", strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code from pull api: %d", resp.StatusCode)
	}

	log.Printf("✅ Model '%s' successfully downloaded and ready!", modelName)
	return nil
}

// pickEmbeddingFunc returns Ollama or consistent-hash fallback.
func pickEmbeddingFunc() (embeddings.EmbeddingFunction, error) {
	ollamaURL := os.Getenv("OLLAMA_BASE_URL")
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}

	modelName := "nomic-embed-text"

	if ollamaAvailable(ollamaURL) {
		log.Printf("📡 Ollama is running at %s.", ollamaURL)

		// Check and auto-download model
		if !checkOllamaModel(ollamaURL, modelName) {
			err := pullOllamaModel(ollamaURL, modelName)
			if err != nil {
				log.Printf("⚠️ Failed to download model '%s': %v. Falling back to consistent-hash.", modelName, err)
				return embeddings.NewConsistentHashEmbeddingFunction(), nil
			}
		} else {
			log.Printf("✅ Model '%s' is already locally available in Ollama.", modelName)
		}

		log.Printf("📡 Embedding: Ollama %s at %s (semantic, local)", modelName, ollamaURL)
		return ollama.NewOllamaEmbeddingFunction(
			ollama.WithBaseURL(ollamaURL),
			ollama.WithModel(embeddings.EmbeddingModel(modelName)),
		)
	}

	log.Println("📡 Embedding: consistent-hash fallback (keyword-level similarity)")
	log.Println("   → Start Ollama with nomic-embed-text for true local semantic search")
	return embeddings.NewConsistentHashEmbeddingFunction(), nil
}

// ─── Main ─────────────────────────────────────────────────────────────────────

func main() {
	transport := flag.String("transport", "stdio", "Transport: sse or stdio")
	flag.Parse()
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	chromaURL := os.Getenv("CHROMA_URL")
	if chromaURL == "" {
		chromaURL = "http://localhost:8000"
	}

	log.Printf("🔌 Connecting to ChromaDB at %s...", chromaURL)
	client, err := chroma.NewHTTPClient(chroma.WithBaseURL(chromaURL))
	if err != nil {
		log.Fatalf("Error creating client: %s \n", err)
	}

	ctx := context.Background()

	// Select local embedding function (Ollama or Consistent Hash)
	ef, err := pickEmbeddingFunc()
	if err != nil {
		log.Fatalf("Error selecting embedding function: %v \n", err)
	}

	col, err := client.GetOrCreateCollection(ctx, collectionName, chroma.WithEmbeddingFunctionCreate(ef))
	if err != nil {
		log.Fatalf("Error getting or creating collection: %s \n", err)
	}

	// Run migration if legacy file exists
	migrateFromLegacy(ctx, col)

	app := &App{Col: col}
	s := server.NewMCPServer("Generic Data Server", "2.0.0", server.WithLogging())

	// ── save_data ─────────────────────────────────────────────────────────────
	s.AddTool(mcp.NewTool("save_data",
		mcp.WithDescription("Persist a text item with scope and optional target_id/tags. The item is embedded and stored for semantic retrieval."),
		mcp.WithString("content", mcp.Required(), mcp.Description("Text content to save")),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope: task | project | global")),
		mcp.WithString("target_id", mcp.Description("Identifier: task/ticket ID, project name, or empty for global")),
		mcp.WithString("tags", mcp.Description("Comma-separated tags")),
	), app.SaveData)

	// ── query_data ────────────────────────────────────────────────────────────
	s.AddTool(mcp.NewTool("query_data",
		mcp.WithDescription("Search stored data by semantic similarity (cosine). Returns the most relevant items, optionally filtered by scope/target_id."),
		mcp.WithString("query", mcp.Required(), mcp.Description("Natural language search query")),
		mcp.WithString("scope", mcp.Description("Optional: filter by scope (task|project|global)")),
		mcp.WithString("target_id", mcp.Description("Optional: filter by target_id")),
	), app.QueryData)

	// ── get_all_data ──────────────────────────────────────────────────────────
	s.AddTool(mcp.NewTool("get_all_data",
		mcp.WithDescription("Retrieve ALL data items for a specific scope and target_id (exact match, ordered by insertion)."),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope: task | project | global")),
		mcp.WithString("target_id", mcp.Required(), mcp.Description("Task ID or project name")),
	), app.GetAllData)

	// ── delete_data ───────────────────────────────────────────────────────────
	s.AddTool(mcp.NewTool("delete_data",
		mcp.WithDescription("Delete all data items for a specific scope and target_id."),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope to delete")),
		mcp.WithString("target_id", mcp.Required(), mcp.Description("Target ID to delete")),
	), app.DeleteData)

	// Start Transport
	switch *transport {
	case "sse":
		log.Println("🚀 Generic Data Server (SSE) on :8080")
		sseServer := server.NewSSEServer(s)
		http.Handle("/sse", sseServer)
		http.Handle("/messages", sseServer)
		srv := &http.Server{
			Addr:         ":8080",
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  60 * time.Second,
		}
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	case "stdio":
		log.Println("🚀 Generic Data Server (STDIO) starting...")
		if err := server.ServeStdio(s); err != nil {
			log.Fatalf("server error: %v", err)
		}
	default:
		log.Fatalf("unknown transport: %s", *transport)
	}
}
