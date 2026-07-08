package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	chroma "github.com/amikos-tech/chroma-go/pkg/api/v2"
	"github.com/amikos-tech/chroma-go/pkg/embeddings"
	"github.com/mark3labs/mcp-go/mcp"
)

// ─── Mock Implementations ─────────────────────────────────────────────────────

type mockCollection struct {
	chroma.Collection // embeds the interface to auto-delegate other methods
	addFn    func(ctx context.Context, opts ...chroma.CollectionAddOption) error
	getFn    func(ctx context.Context, opts ...chroma.CollectionGetOption) (chroma.GetResult, error)
	queryFn  func(ctx context.Context, opts ...chroma.CollectionQueryOption) (chroma.QueryResult, error)
	deleteFn func(ctx context.Context, opts ...chroma.CollectionDeleteOption) error
}

func (m *mockCollection) Add(ctx context.Context, opts ...chroma.CollectionAddOption) error {
	if m.addFn != nil {
		return m.addFn(ctx, opts...)
	}
	return nil
}

func (m *mockCollection) Get(ctx context.Context, opts ...chroma.CollectionGetOption) (chroma.GetResult, error) {
	if m.getFn != nil {
		return m.getFn(ctx, opts...)
	}
	return nil, nil
}

func (m *mockCollection) Query(ctx context.Context, opts ...chroma.CollectionQueryOption) (chroma.QueryResult, error) {
	if m.queryFn != nil {
		return m.queryFn(ctx, opts...)
	}
	return nil, nil
}

func (m *mockCollection) Delete(ctx context.Context, opts ...chroma.CollectionDeleteOption) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, opts...)
	}
	return nil
}

type mockGetResult struct {
	chroma.GetResult
	ids   chroma.DocumentIDs
	docs  chroma.Documents
	metas chroma.DocumentMetadatas
	count int
}

func (m *mockGetResult) GetIDs() chroma.DocumentIDs { return m.ids }
func (m *mockGetResult) GetDocuments() chroma.Documents { return m.docs }
func (m *mockGetResult) GetMetadatas() chroma.DocumentMetadatas { return m.metas }
func (m *mockGetResult) Count() int { return m.count }

type mockQueryResult struct {
	chroma.QueryResult
	ids   []chroma.DocumentIDs
	docs  []chroma.Documents
	metas []chroma.DocumentMetadatas
	dists []embeddings.Distances
}

func (m *mockQueryResult) GetIDGroups() []chroma.DocumentIDs { return m.ids }
func (m *mockQueryResult) GetDocumentsGroups() []chroma.Documents { return m.docs }
func (m *mockQueryResult) GetMetadatasGroups() []chroma.DocumentMetadatas { return m.metas }
func (m *mockQueryResult) GetDistancesGroups() []embeddings.Distances { return m.dists }

type mockDocument struct {
	chroma.Document
	content string
}

func (m *mockDocument) ContentString() string { return m.content }
func (m *mockDocument) ContentRaw() []byte    { return []byte(m.content) }

// ─── Unit Tests ───────────────────────────────────────────────────────────────

func TestSaveData(t *testing.T) {
	tests := []struct {
		name       string
		arguments  map[string]interface{}
		mockAdd    func(ctx context.Context, opts ...chroma.CollectionAddOption) error
		wantText   string
		wantIsErr  bool
		errContain string
	}{
		{
			name: "Success with all fields",
			arguments: map[string]interface{}{
				"content":   "test content",
				"scope":     "project",
				"target_id": "proj-1",
				"tags":      "tag1,tag2",
			},
			mockAdd: func(ctx context.Context, opts ...chroma.CollectionAddOption) error {
				op, err := chroma.NewCollectionAddOp(opts...)
				if err != nil {
					return err
				}
				if len(op.Documents) != 1 || op.Documents[0].ContentString() != "test content" {
					t.Errorf("expected document content 'test content', got %v", op.Documents)
				}
				if len(op.Metadatas) != 1 {
					t.Fatalf("expected 1 metadata, got %d", len(op.Metadatas))
				}
				scope, _ := op.Metadatas[0].GetString("scope")
				targetID, _ := op.Metadatas[0].GetString("target_id")
				tags, _ := op.Metadatas[0].GetString("tags")
				if scope != "project" || targetID != "proj-1" || tags != "tag1,tag2" {
					t.Errorf("metadata mismatch: scope=%s, target_id=%s, tags=%s", scope, targetID, tags)
				}
				return nil
			},
			wantText: "Saved ✓",
		},
		{
			name: "Missing content error",
			arguments: map[string]interface{}{
				"scope": "project",
			},
			wantIsErr:  true,
			errContain: "content is required",
		},
		{
			name: "Missing scope error",
			arguments: map[string]interface{}{
				"content": "test content",
			},
			wantIsErr:  true,
			errContain: "scope is required",
		},
		{
			name: "Database insertion failure",
			arguments: map[string]interface{}{
				"content": "test content",
				"scope":   "project",
			},
			mockAdd: func(ctx context.Context, opts ...chroma.CollectionAddOption) error {
				return errors.New("chroma connection refused")
			},
			wantIsErr:  true,
			errContain: "database save failed: chroma connection refused",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col := &mockCollection{addFn: tt.mockAdd}
			app := &App{Col: col}

			req := mcp.CallToolRequest{
				Params: mcp.CallToolParams{
					Name:      "save_data",
					Arguments: tt.arguments,
				},
			}

			res, err := app.SaveData(context.Background(), req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantIsErr {
				if !res.IsError {
					t.Errorf("expected result to indicate error, but got success")
				}
				// Extract error message
				msg := ""
				if len(res.Content) > 0 {
					if textContent, ok := res.Content[0].(mcp.TextContent); ok {
						msg = textContent.Text
					}
				}
				if !strings.Contains(msg, tt.errContain) {
					t.Errorf("expected error message to contain '%s', got '%s'", tt.errContain, msg)
				}
			} else {
				if res.IsError {
					t.Errorf("expected success, got error")
				}
				msg := ""
				if len(res.Content) > 0 {
					if textContent, ok := res.Content[0].(mcp.TextContent); ok {
						msg = textContent.Text
					}
				}
				if !strings.Contains(msg, tt.wantText) {
					t.Errorf("expected success message to contain '%s', got '%s'", tt.wantText, msg)
				}
			}
		})
	}
}

func TestQueryData(t *testing.T) {
	tests := []struct {
		name       string
		arguments  map[string]interface{}
		mockQuery  func(ctx context.Context, opts ...chroma.CollectionQueryOption) (chroma.QueryResult, error)
		wantText   string
		wantIsErr  bool
		errContain string
	}{
		{
			name: "Success with results",
			arguments: map[string]interface{}{
				"query":     "ml algorithms",
				"scope":     "project",
				"target_id": "proj-1",
			},
			mockQuery: func(ctx context.Context, opts ...chroma.CollectionQueryOption) (chroma.QueryResult, error) {
				op, err := chroma.NewCollectionQueryOp(opts...)
				if err != nil {
					return nil, err
				}
				// Verify query text
				if len(op.FilterTextsOp.QueryTexts) != 1 || op.FilterTextsOp.QueryTexts[0] != "ml algorithms" {
					t.Errorf("unexpected query texts: %v", op.FilterTextsOp.QueryTexts)
				}

				// Prepare mock result
				meta, _ := chroma.NewDocumentMetadataFromMap(map[string]interface{}{
					"scope": "project",
				})
				return &mockQueryResult{
					ids:   []chroma.DocumentIDs{{"id-1"}},
					docs:  []chroma.Documents{{&mockDocument{content: "ml test doc"}}},
					metas: []chroma.DocumentMetadatas{{meta}},
					dists: []embeddings.Distances{{0.2}}, // 1 - 0.2 = 80% similarity
				}, nil
			},
			wantText: "sim=80%",
		},
		{
			name: "No results found",
			arguments: map[string]interface{}{
				"query": "something remote",
			},
			mockQuery: func(ctx context.Context, opts ...chroma.CollectionQueryOption) (chroma.QueryResult, error) {
				return &mockQueryResult{
					ids:   []chroma.DocumentIDs{{}},
					docs:  []chroma.Documents{{}},
					metas: []chroma.DocumentMetadatas{{}},
					dists: []embeddings.Distances{{}},
				}, nil
			},
			wantText: "No relevant data found.",
		},
		{
			name: "Missing query error",
			arguments: map[string]interface{}{
				"scope": "global",
			},
			wantIsErr:  true,
			errContain: "query is required",
		},
		{
			name: "Database query failure",
			arguments: map[string]interface{}{
				"query": "ml algorithms",
			},
			mockQuery: func(ctx context.Context, opts ...chroma.CollectionQueryOption) (chroma.QueryResult, error) {
				return nil, errors.New("query failed in DB")
			},
			wantIsErr:  true,
			errContain: "query failed: query failed in DB",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col := &mockCollection{queryFn: tt.mockQuery}
			app := &App{Col: col}

			req := mcp.CallToolRequest{
				Params: mcp.CallToolParams{
					Name:      "query_data",
					Arguments: tt.arguments,
				},
			}

			res, err := app.QueryData(context.Background(), req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantIsErr {
				if !res.IsError {
					t.Errorf("expected error")
				}
				msg := res.Content[0].(mcp.TextContent).Text
				if !strings.Contains(msg, tt.errContain) {
					t.Errorf("expected error message to contain '%s', got '%s'", tt.errContain, msg)
				}
			} else {
				if res.IsError {
					t.Errorf("expected success")
				}
				msg := res.Content[0].(mcp.TextContent).Text
				if !strings.Contains(msg, tt.wantText) {
					t.Errorf("expected result to contain '%s', got '%s'", tt.wantText, msg)
				}
			}
		})
	}
}

func TestGetAllData(t *testing.T) {
	tests := []struct {
		name       string
		arguments  map[string]interface{}
		mockGet    func(ctx context.Context, opts ...chroma.CollectionGetOption) (chroma.GetResult, error)
		wantText   string
		wantIsErr  bool
		errContain string
	}{
		{
			name: "Retrieve successfully",
			arguments: map[string]interface{}{
				"scope":     "task",
				"target_id": "TASK-1",
			},
			mockGet: func(ctx context.Context, opts ...chroma.CollectionGetOption) (chroma.GetResult, error) {
				meta, _ := chroma.NewDocumentMetadataFromMap(map[string]interface{}{
					"tags": "debugging",
				})
				return &mockGetResult{
					ids:   chroma.DocumentIDs{"id-1"},
					docs:  chroma.Documents{&mockDocument{content: "task test doc"}},
					metas: chroma.DocumentMetadatas{meta},
					count: 1,
				}, nil
			},
			wantText: "All data for task/TASK-1 (1 items):\n- task test doc [tags: debugging]",
		},
		{
			name: "No items match filter",
			arguments: map[string]interface{}{
				"scope":     "task",
				"target_id": "TASK-2",
			},
			mockGet: func(ctx context.Context, opts ...chroma.CollectionGetOption) (chroma.GetResult, error) {
				return &mockGetResult{count: 0}, nil
			},
			wantText: "No data found for this scope/target.",
		},
		{
			name: "Missing scope error",
			arguments: map[string]interface{}{
				"target_id": "TASK-1",
			},
			wantIsErr:  true,
			errContain: "scope is required",
		},
		{
			name: "Missing target_id error",
			arguments: map[string]interface{}{
				"scope": "task",
			},
			wantIsErr:  true,
			errContain: "target_id is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col := &mockCollection{getFn: tt.mockGet}
			app := &App{Col: col}

			req := mcp.CallToolRequest{
				Params: mcp.CallToolParams{
					Name:      "get_all_data",
					Arguments: tt.arguments,
				},
			}

			res, err := app.GetAllData(context.Background(), req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantIsErr {
				if !res.IsError {
					t.Errorf("expected error")
				}
				msg := res.Content[0].(mcp.TextContent).Text
				if !strings.Contains(msg, tt.errContain) {
					t.Errorf("expected error to contain '%s', got '%s'", tt.errContain, msg)
				}
			} else {
				if res.IsError {
					t.Errorf("expected success")
				}
				msg := res.Content[0].(mcp.TextContent).Text
				if !strings.Contains(msg, tt.wantText) {
					t.Errorf("expected result to contain '%s', got '%s'", tt.wantText, msg)
				}
			}
		})
	}
}

func TestDeleteData(t *testing.T) {
	tests := []struct {
		name       string
		arguments  map[string]interface{}
		mockGet    func(ctx context.Context, opts ...chroma.CollectionGetOption) (chroma.GetResult, error)
		mockDelete func(ctx context.Context, opts ...chroma.CollectionDeleteOption) error
		wantText   string
		wantIsErr  bool
		errContain string
	}{
		{
			name: "Successful deletion of items",
			arguments: map[string]interface{}{
				"scope":     "task",
				"target_id": "TASK-1",
			},
			mockGet: func(ctx context.Context, opts ...chroma.CollectionGetOption) (chroma.GetResult, error) {
				return &mockGetResult{count: 3}, nil
			},
			mockDelete: func(ctx context.Context, opts ...chroma.CollectionDeleteOption) error {
				op, err := chroma.NewCollectionDeleteOp(opts...)
				if err != nil {
					return err
				}
				if op.FilterOp.Where == nil {
					t.Errorf("expected delete to have where filter, got nil")
				}
				return nil
			},
			wantText: "Deleted 3 items for task/TASK-1.",
		},
		{
			name: "No items to delete",
			arguments: map[string]interface{}{
				"scope":     "task",
				"target_id": "TASK-2",
			},
			mockGet: func(ctx context.Context, opts ...chroma.CollectionGetOption) (chroma.GetResult, error) {
				return &mockGetResult{count: 0}, nil
			},
			wantText: "No data found for task/TASK-2.",
		},
		{
			name: "Missing scope error",
			arguments: map[string]interface{}{
				"target_id": "TASK-1",
			},
			wantIsErr:  true,
			errContain: "scope is required",
		},
		{
			name: "Missing target_id error",
			arguments: map[string]interface{}{
				"scope": "task",
			},
			wantIsErr:  true,
			errContain: "target_id is required",
		},
		{
			name: "Delete DB call fails",
			arguments: map[string]interface{}{
				"scope":     "task",
				"target_id": "TASK-1",
			},
			mockGet: func(ctx context.Context, opts ...chroma.CollectionGetOption) (chroma.GetResult, error) {
				return &mockGetResult{count: 1}, nil
			},
			mockDelete: func(ctx context.Context, opts ...chroma.CollectionDeleteOption) error {
				return errors.New("disk full")
			},
			wantIsErr:  true,
			errContain: "delete failed: disk full",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			col := &mockCollection{getFn: tt.mockGet, deleteFn: tt.mockDelete}
			app := &App{Col: col}

			req := mcp.CallToolRequest{
				Params: mcp.CallToolParams{
					Name:      "delete_data",
					Arguments: tt.arguments,
				},
			}

			res, err := app.DeleteData(context.Background(), req)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantIsErr {
				if !res.IsError {
					t.Errorf("expected error")
				}
				msg := res.Content[0].(mcp.TextContent).Text
				if !strings.Contains(msg, tt.errContain) {
					t.Errorf("expected error message to contain '%s', got '%s'", tt.errContain, msg)
				}
			} else {
				if res.IsError {
					t.Errorf("expected success")
				}
				msg := res.Content[0].(mcp.TextContent).Text
				if !strings.Contains(msg, tt.wantText) {
					t.Errorf("expected success message to contain '%s', got '%s'", tt.wantText, msg)
				}
			}
		})
	}
}
