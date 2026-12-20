package mcp

import (
	"context"
	"encoding/json/jsontext"
	"net/url"
	"strconv"

	"github.com/google/jsonschema-go/jsonschema"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	scoreHint        = "Drop results below this score (0–1)"
	rerankHint       = "Run the collection's configured reranker"
	filterHint       = "Metadata filter, e.g. {'source': 'docs'}"
	listLimitHint    = "Max collections to return"
	multiScoreHint   = "Drop results below this score"
	multiRerankHint  = "Run each collection's reranker"
	multiFilterHint  = "Metadata filter"
	maxListLimit     = 100
	maxChunksLimit   = 1000
	collectionsPath  = "/v1/collections"
	multiQueryPath   = "/v1/query"
	unscopedServer   = "bigrag"
	scopedNamePrefix = "bigrag-"
)

type pageIn struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type nameIn struct {
	Name string `json:"name"`
}

type searchIn struct {
	Collection  string         `json:"collection"`
	Collections []string       `json:"collections"`
	Query       string         `json:"query"`
	TopK        int            `json:"top_k"`
	SearchMode  string         `json:"search_mode"`
	MinScore    *float64       `json:"min_score"`
	Rerank      bool           `json:"rerank"`
	SkipCache   bool           `json:"skip_cache"`
	Filters     map[string]any `json:"filters"`
}

type documentsIn struct {
	Collection string  `json:"collection"`
	Limit      int     `json:"limit"`
	Offset     int     `json:"offset"`
	Status     *string `json:"status"`
}

type documentIn struct {
	Collection string `json:"collection"`
	DocumentID string `json:"document_id"`
	Limit      int    `json:"limit"`
	Offset     int    `json:"offset"`
}

type searchBody struct {
	Collections []string       `json:"collections,omitzero"`
	Query       string         `json:"query"`
	TopK        int            `json:"top_k"`
	SearchMode  string         `json:"search_mode"`
	Rerank      bool           `json:"rerank"`
	SkipCache   bool           `json:"skip_cache"`
	MinScore    *float64       `json:"min_score,omitzero"`
	Filters     map[string]any `json:"filters,omitzero"`
}

type tools struct {
	api    *client
	pinned string
}

func newServer(api *client, pinned, version string) *sdk.Server {
	name, instructions := unscopedServer, unscopedInstructions
	if pinned != "" {
		name, instructions = scopedNamePrefix+pinned, scopedInstructions(pinned)
	}
	s := sdk.NewServer(&sdk.Implementation{Name: name, Version: version}, &sdk.ServerOptions{
		Instructions: instructions,
		Capabilities: &sdk.ServerCapabilities{Tools: &sdk.ToolCapabilities{}},
	})
	t := tools{api: api, pinned: pinned}
	if pinned == "" {
		t.registerUnscoped(s)
	} else {
		t.registerScoped(s)
	}
	return s
}

const unscopedInstructions = "bigRAG is a self-hosted RAG platform. Use `query` to retrieve the most " +
	"relevant chunks from a document collection, `list_collections` / `get_collection_stats` to discover " +
	"what's available, and `multi_collection_query` when the right collection is unknown. For unfamiliar " +
	"questions, start with `query` on a relevant collection; return the chunk text verbatim and cite the document_id."

func scopedInstructions(collection string) string {
	return "bigRAG is a self-hosted RAG platform, scoped to the `" + collection + "` collection. Use `query` " +
		"to retrieve the most relevant chunks for a question, and `get_document` / `get_document_chunks` to " +
		"inspect specific documents. Return chunk text verbatim and cite the document_id."
}

func tool(name string, schema *jsonschema.Schema) *sdk.Tool {
	return &sdk.Tool{Name: name, InputSchema: schema}
}

func (t tools) registerUnscoped(s *sdk.Server) {
	sdk.AddTool(s, tool("list_collections", object(nil, limit(listLimitHint, maxListLimit), offset())), t.listCollections)
	sdk.AddTool(s, tool("get_collection", object([]string{"name"}, collectionName("name"))),
		func(ctx context.Context, _ *sdk.CallToolRequest, in nameIn) (*sdk.CallToolResult, any, error) {
			return t.getCollection(ctx, in.Name)
		})
	sdk.AddTool(s, tool("get_collection_stats", object([]string{"name"}, collectionName("name"))),
		func(ctx context.Context, _ *sdk.CallToolRequest, in nameIn) (*sdk.CallToolResult, any, error) {
			return t.getCollectionStats(ctx, in.Name)
		})
	sdk.AddTool(s, tool("query", object([]string{"collection", "query"},
		append([]property{collectionName("collection"), queryText()}, searchOptions(scoreHint, rerankHint, filterHint)...)...)),
		t.query)
	sdk.AddTool(s, tool("multi_collection_query", object([]string{"collections", "query"},
		append([]property{collectionList(), queryText()}, searchOptions(multiScoreHint, multiRerankHint, multiFilterHint)...)...)),
		t.multiQuery)
	sdk.AddTool(s, tool("list_documents", object([]string{"collection"},
		collectionName("collection"), limit("", maxListLimit), offset(), documentStatus())), t.listDocuments)
	sdk.AddTool(s, tool("get_document", object([]string{"collection", "document_id"},
		collectionName("collection"), documentID())), t.getDocument)
	sdk.AddTool(s, tool("get_document_chunks", object([]string{"collection", "document_id"},
		collectionName("collection"), documentID(), limit("", maxChunksLimit), offset())), t.getDocumentChunks)
}

func (t tools) registerScoped(s *sdk.Server) {
	sdk.AddTool(s, tool("get_collection", object(nil)),
		func(ctx context.Context, _ *sdk.CallToolRequest, _ struct{}) (*sdk.CallToolResult, any, error) {
			return t.getCollection(ctx, t.pinned)
		})
	sdk.AddTool(s, tool("get_collection_stats", object(nil)),
		func(ctx context.Context, _ *sdk.CallToolRequest, _ struct{}) (*sdk.CallToolResult, any, error) {
			return t.getCollectionStats(ctx, t.pinned)
		})
	sdk.AddTool(s, tool("query", object([]string{"query"},
		append([]property{queryText()}, searchOptions(scoreHint, rerankHint, filterHint)...)...)), t.query)
	sdk.AddTool(s, tool("list_documents", object(nil, limit("", maxListLimit), offset(), documentStatus())), t.listDocuments)
	sdk.AddTool(s, tool("get_document", object([]string{"document_id"}, documentID())), t.getDocument)
	sdk.AddTool(s, tool("get_document_chunks", object([]string{"document_id"},
		documentID(), limit("", maxChunksLimit), offset())), t.getDocumentChunks)
}

func (t tools) collection(given string) string {
	if t.pinned != "" {
		return t.pinned
	}
	return given
}

func collectionPath(name string, rest ...string) string {
	path := collectionsPath + "/" + url.PathEscape(name)
	for _, part := range rest {
		path += "/" + url.PathEscape(part)
	}
	return path
}

func pageQuery(limit, offset int) url.Values {
	return url.Values{"limit": {strconv.Itoa(limit)}, "offset": {strconv.Itoa(offset)}}
}

func reply(data jsontext.Value, err error) (*sdk.CallToolResult, any, error) {
	if err != nil {
		return nil, nil, err
	}
	return nil, data, nil
}

func (t tools) listCollections(ctx context.Context, _ *sdk.CallToolRequest, in pageIn) (*sdk.CallToolResult, any, error) {
	return reply(t.api.get(ctx, collectionsPath, pageQuery(in.Limit, in.Offset)))
}

func (t tools) getCollection(ctx context.Context, name string) (*sdk.CallToolResult, any, error) {
	return reply(t.api.get(ctx, collectionPath(name), nil))
}

func (t tools) getCollectionStats(ctx context.Context, name string) (*sdk.CallToolResult, any, error) {
	return reply(t.api.get(ctx, collectionPath(name, "stats"), nil))
}

func (in searchIn) body(collections []string) searchBody {
	return searchBody{
		Collections: collections,
		Query:       in.Query,
		TopK:        in.TopK,
		SearchMode:  in.SearchMode,
		Rerank:      in.Rerank,
		SkipCache:   in.SkipCache,
		MinScore:    in.MinScore,
		Filters:     in.Filters,
	}
}

func (t tools) query(ctx context.Context, _ *sdk.CallToolRequest, in searchIn) (*sdk.CallToolResult, any, error) {
	return reply(t.api.post(ctx, collectionPath(t.collection(in.Collection), "query"), in.body(nil)))
}

func (t tools) multiQuery(ctx context.Context, _ *sdk.CallToolRequest, in searchIn) (*sdk.CallToolResult, any, error) {
	collections := in.Collections
	if collections == nil {
		collections = []string{}
	}
	return reply(t.api.post(ctx, multiQueryPath, in.body(collections)))
}

func (t tools) listDocuments(ctx context.Context, _ *sdk.CallToolRequest, in documentsIn) (*sdk.CallToolResult, any, error) {
	query := pageQuery(in.Limit, in.Offset)
	if in.Status != nil {
		query.Set("status", *in.Status)
	}
	return reply(t.api.get(ctx, collectionPath(t.collection(in.Collection), "documents"), query))
}

func (t tools) getDocument(ctx context.Context, _ *sdk.CallToolRequest, in documentIn) (*sdk.CallToolResult, any, error) {
	return reply(t.api.get(ctx, collectionPath(t.collection(in.Collection), "documents", in.DocumentID), nil))
}

func (t tools) getDocumentChunks(ctx context.Context, _ *sdk.CallToolRequest, in documentIn) (*sdk.CallToolResult, any, error) {
	path := collectionPath(t.collection(in.Collection), "documents", in.DocumentID, "chunks")
	return reply(t.api.get(ctx, path, pageQuery(in.Limit, in.Offset)))
}
