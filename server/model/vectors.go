package model

type VectorEntry struct {
	ID        string         `json:"id"`
	Embedding []float32      `json:"embedding"`
	Text      string         `json:"text,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

type VectorUpsertRequest struct {
	Vectors []VectorEntry `json:"vectors"`
}

type VectorUpsertResponse struct {
	Status   string `json:"status"`
	Upserted int    `json:"upserted"`
}

type VectorDeleteRequest struct {
	IDs    []string       `json:"ids,omitempty"`
	Filter map[string]any `json:"filter,omitempty"`
}

type VectorDeleteResponse struct {
	Status  string `json:"status"`
	Deleted int    `json:"deleted"`
}

type VectorFetchRequest struct {
	IDs []string `json:"ids"`
}

type VectorRecord struct {
	ID         string         `json:"id"`
	DocumentID *string        `json:"document_id"`
	ChunkIndex int            `json:"chunk_index"`
	Text       string         `json:"text"`
	Metadata   map[string]any `json:"metadata"`
	Embedding  []float32      `json:"embedding"`
}

type VectorFetchResponse struct {
	Vectors []VectorRecord `json:"vectors"`
}

func vectorsDeclarations() []declaration {
	return []declaration{
		typeOf(VectorEntry{}),
		typeOf(VectorUpsertRequest{}),
		typeOf(VectorUpsertResponse{}),
		typeOf(VectorDeleteRequest{}),
		typeOf(VectorDeleteResponse{}),
		typeOf(VectorFetchRequest{}),
		typeOf(VectorRecord{}),
		typeOf(VectorFetchResponse{}),
	}
}
