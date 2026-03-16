package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	chromem "github.com/philippgille/chromem-go"
)

// ─── Constants ────────────────────────────────────────────────────────────────

const (
	chromemDBDir   = "./chromem-data"
	collectionName = "data"
	metadataFile   = "./metadata.json"
	legacyDataFile = "./data.json"
	defaultTopK    = 10
	embDimFallback = 512 // dimension for hash-based fallback embedding
)

// ─── Metadata sidecar ─────────────────────────────────────────────────────────
// Stores full item metadata for get_all_data / delete_data without vector queries.

type ItemMeta struct {
	ID       string `json:"id"`
	Content  string `json:"content"`
	Scope    string `json:"scope"`
	TargetID string `json:"target_id"`
	Tags     string `json:"tags"`
}

type metaStore struct {
	Items map[string]ItemMeta `json:"items"`
	mu    sync.Mutex
}

func loadMetaStore() *metaStore {
	s := &metaStore{Items: make(map[string]ItemMeta)}
	if data, err := os.ReadFile(metadataFile); err == nil {
		_ = json.Unmarshal(data, s)
	}
	return s
}

func (s *metaStore) persist() {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		log.Printf("metadata marshal error: %v", err)
		return
	}
	if err := os.WriteFile(metadataFile, data, 0644); err != nil {
		log.Printf("metadata write error: %v", err)
	}
}

func (s *metaStore) add(item ItemMeta) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Items[item.ID] = item
	s.persist()
}

func (s *metaStore) listByFilter(scope, targetID string) []ItemMeta {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []ItemMeta
	for _, item := range s.Items {
		if item.Scope == scope && item.TargetID == targetID {
			out = append(out, item)
		}
	}
	return out
}

func (s *metaStore) removeByFilter(scope, targetID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for id, item := range s.Items {
		if item.Scope == scope && item.TargetID == targetID {
			delete(s.Items, id)
			count++
		}
	}
	if count > 0 {
		s.persist()
	}
	return count
}

// ─── Embedding functions ──────────────────────────────────────────────────────

// newGeminiEmbeddingFunc calls Gemini text-embedding-004 (768-dim, semantic).
func newGeminiEmbeddingFunc(apiKey string) chromem.EmbeddingFunc {
	type part struct {
		Text string `json:"text"`
	}
	type content struct {
		Parts []part `json:"parts"`
	}
	type reqBody struct {
		Model   string  `json:"model"`
		Content content `json:"content"`
	}
	return func(ctx context.Context, text string) ([]float32, error) {
		body, _ := json.Marshal(reqBody{
			Model:   "models/text-embedding-004",
			Content: content{Parts: []part{{Text: text}}},
		})
		url := "https://generativelanguage.googleapis.com/v1beta/models/text-embedding-004:embedContent?key=" + apiKey
		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("gemini API: %w", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			raw, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("gemini API HTTP %d: %s", resp.StatusCode, string(raw))
		}
		var result struct {
			Embedding struct {
				Values []float32 `json:"values"`
			} `json:"embedding"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return nil, err
		}
		if len(result.Embedding.Values) == 0 {
			return nil, fmt.Errorf("gemini returned empty embedding")
		}
		return result.Embedding.Values, nil
	}
}

// newHashEmbeddingFunc returns a deterministic bag-of-words embedding (no API needed).
func newHashEmbeddingFunc() chromem.EmbeddingFunc {
	return func(_ context.Context, text string) ([]float32, error) {
		vec := make([]float32, embDimFallback)
		for _, tok := range tokenize(text) {
			h := fnv.New32a()
			h.Write([]byte(tok))
			vec[h.Sum32()%embDimFallback] += 1.0
		}
		normalizeVec(vec)
		return vec, nil
	}
}

func tokenize(text string) []string {
	text = strings.ToLower(text)
	for _, ch := range `.,;:!?"'()[]{}/<>\|` {
		text = strings.ReplaceAll(text, string(ch), " ")
	}
	words := strings.Fields(text)
	out := make([]string, 0, len(words)*2)
	out = append(out, words...)
	for i := 0; i < len(words)-1; i++ {
		out = append(out, words[i]+"_"+words[i+1])
	}
	return out
}

func normalizeVec(v []float32) {
	var sum float64
	for _, x := range v {
		sum += float64(x * x)
	}
	if n := float32(math.Sqrt(sum)); n > 0 {
		for i := range v {
			v[i] /= n
		}
	}
}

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

// pickEmbeddingFunc selects: Gemini → Ollama → hash fallback.
func pickEmbeddingFunc() chromem.EmbeddingFunc {
	if key := os.Getenv("GEMINI_API_KEY"); key != "" {
		log.Println("📡 Embedding: Gemini text-embedding-004 (semantic, 768-dim)")
		return newGeminiEmbeddingFunc(key)
	}
	ollamaURL := os.Getenv("OLLAMA_BASE_URL")
	if ollamaURL == "" {
		ollamaURL = "http://localhost:11434"
	}
	if ollamaAvailable(ollamaURL) {
		log.Printf("📡 Embedding: Ollama nomic-embed-text at %s (semantic, local)", ollamaURL)
		return chromem.NewEmbeddingFuncOllama("nomic-embed-text", ollamaURL)
	}
	log.Println("📡 Embedding: hash-based fallback (keyword-level similarity)")
	log.Println("   → Set GEMINI_API_KEY for true semantic search")
	return newHashEmbeddingFunc()
}

// ─── Migration from legacy data.json ─────────────────────────────────────────

type legacyItem struct {
	ID       string `json:"id"`
	Content  string `json:"content"`
	Scope    string `json:"scope"`
	TargetID string `json:"target_id"`
	Tags     string `json:"tags"`
}

func migrateFromLegacy(ctx context.Context, col *chromem.Collection, meta *metaStore) {
	if _, err := os.Stat(legacyDataFile); os.IsNotExist(err) {
		return
	}
	if len(meta.Items) > 0 {
		return // already migrated
	}
	data, err := os.ReadFile(legacyDataFile)
	if err != nil {
		return
	}
	var legacy map[string]legacyItem
	if err := json.Unmarshal(data, &legacy); err != nil || len(legacy) == 0 {
		return
	}
	log.Printf("🔄 Migrating %d items from legacy data.json to vector store...", len(legacy))
	migrated := 0
	for _, item := range legacy {
		doc := chromem.Document{
			ID:      item.ID,
			Content: item.Content,
			Metadata: map[string]string{
				"scope":     item.Scope,
				"target_id": item.TargetID,
				"tags":      item.Tags,
			},
		}
		if err := col.AddDocument(ctx, doc); err != nil {
			log.Printf("  migration warning (id=%s): %v", item.ID, err)
			continue
		}
		meta.add(ItemMeta{
			ID: item.ID, Content: item.Content,
			Scope: item.Scope, TargetID: item.TargetID, Tags: item.Tags,
		})
		migrated++
	}
	log.Printf("✅ Migration complete: %d/%d items", migrated, len(legacy))
	_ = os.Rename(legacyDataFile, legacyDataFile+".bak")
}

// ─── Main ─────────────────────────────────────────────────────────────────────

func main() {
	transport := flag.String("transport", "stdio", "Transport: sse or stdio")
	flag.Parse()
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	embFunc := pickEmbeddingFunc()
	meta := loadMetaStore()

	db, err := chromem.NewPersistentDB(chromemDBDir, false)
	if err != nil {
		log.Fatalf("vector DB open failed: %v", err)
	}
	col, err := db.GetOrCreateCollection(collectionName, nil, embFunc)
	if err != nil {
		log.Fatalf("collection init failed: %v", err)
	}

	migrateFromLegacy(context.Background(), col, meta)
	log.Printf("📦 Vector store ready (%d documents)", col.Count())

	s := server.NewMCPServer("Generic Data Server", "2.0.0", server.WithLogging())

	// ── save_data ─────────────────────────────────────────────────────────────
	s.AddTool(mcp.NewTool("save_data",
		mcp.WithDescription("Persist a text item with scope and optional target_id/tags. The item is embedded and stored for semantic retrieval."),
		mcp.WithString("content", mcp.Required(), mcp.Description("Text content to save")),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope: task | project | global")),
		mcp.WithString("target_id", mcp.Description("Identifier: task/ticket ID, project name, or empty for global")),
		mcp.WithString("tags", mcp.Description("Comma-separated tags")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := req.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("invalid arguments"), nil
		}
		content, _ := args["content"].(string)
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)
		tags, _ := args["tags"].(string)
		if content == "" {
			return mcp.NewToolResultError("content is required"), nil
		}

		id := uuid.New().String()
		doc := chromem.Document{
			ID:      id,
			Content: content,
			Metadata: map[string]string{
				"scope":     scope,
				"target_id": targetID,
				"tags":      tags,
			},
		}
		if err := col.AddDocument(ctx, doc); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("save failed: %v", err)), nil
		}
		meta.add(ItemMeta{ID: id, Content: content, Scope: scope, TargetID: targetID, Tags: tags})
		return mcp.NewToolResultText(fmt.Sprintf("Saved ✓  id=%s  scope=%s", id, scope)), nil
	})

	// ── query_data ────────────────────────────────────────────────────────────
	s.AddTool(mcp.NewTool("query_data",
		mcp.WithDescription("Search stored data by semantic similarity (cosine). Returns the most relevant items, optionally filtered by scope/target_id."),
		mcp.WithString("query", mcp.Required(), mcp.Description("Natural language search query")),
		mcp.WithString("scope", mcp.Description("Optional: filter by scope (task|project|global)")),
		mcp.WithString("target_id", mcp.Description("Optional: filter by target_id")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := req.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("invalid arguments"), nil
		}
		query, _ := args["query"].(string)
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)

		total := col.Count()
		if total == 0 {
			return mcp.NewToolResultText("No data stored yet."), nil
		}

		var where map[string]string
		if scope != "" || targetID != "" {
			where = make(map[string]string)
			if scope != "" {
				where["scope"] = scope
			}
			if targetID != "" {
				where["target_id"] = targetID
			}
		}

		nResults := defaultTopK
		if total < nResults {
			nResults = total
		}

		results, err := col.Query(ctx, query, nResults, where, nil)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("query failed: %v", err)), nil
		}
		if len(results) == 0 {
			return mcp.NewToolResultText("No relevant data found."), nil
		}

		var lines []string
		for _, r := range results {
			sim := fmt.Sprintf("%.0f%%", r.Similarity*100)
			sc := r.Metadata["scope"]
			lines = append(lines, fmt.Sprintf("- [%s] (sim=%s) %s", sc, sim, r.Content))
		}
		return mcp.NewToolResultText("💡 [Semantic Recall]:\n" + strings.Join(lines, "\n")), nil
	})

	// ── get_all_data ──────────────────────────────────────────────────────────
	s.AddTool(mcp.NewTool("get_all_data",
		mcp.WithDescription("Retrieve ALL data items for a specific scope and target_id (exact match, ordered by insertion)."),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope: task | project | global")),
		mcp.WithString("target_id", mcp.Required(), mcp.Description("Task ID or project name")),
	), func(_ context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := req.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("invalid arguments"), nil
		}
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)

		items := meta.listByFilter(scope, targetID)
		if len(items) == 0 {
			return mcp.NewToolResultText("No data found for this scope/target."), nil
		}
		var lines []string
		for _, item := range items {
			tagStr := ""
			if item.Tags != "" {
				tagStr = fmt.Sprintf(" [tags: %s]", item.Tags)
			}
			lines = append(lines, "- "+item.Content+tagStr)
		}
		header := fmt.Sprintf("All data for %s/%s (%d items):\n", scope, targetID, len(items))
		return mcp.NewToolResultText(header + strings.Join(lines, "\n")), nil
	})

	// ── delete_data ───────────────────────────────────────────────────────────
	s.AddTool(mcp.NewTool("delete_data",
		mcp.WithDescription("Delete all data items for a specific scope and target_id."),
		mcp.WithString("scope", mcp.Required(), mcp.Description("Scope to delete")),
		mcp.WithString("target_id", mcp.Required(), mcp.Description("Target ID to delete")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := req.Params.Arguments.(map[string]interface{})
		if !ok {
			return mcp.NewToolResultError("invalid arguments"), nil
		}
		scope, _ := args["scope"].(string)
		targetID, _ := args["target_id"].(string)

		count := meta.removeByFilter(scope, targetID)
		if count == 0 {
			return mcp.NewToolResultText(fmt.Sprintf("No data found for %s/%s.", scope, targetID)), nil
		}
		if err := col.Delete(ctx,
			map[string]string{"scope": scope, "target_id": targetID},
			nil,
		); err != nil {
			log.Printf("vector delete warning: %v", err)
		}
		return mcp.NewToolResultText(fmt.Sprintf("Deleted %d items for %s/%s.", count, scope, targetID)), nil
	})

	// ── start server ──────────────────────────────────────────────────────────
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
