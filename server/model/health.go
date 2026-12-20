package model

type ReadinessStatus string

const (
	ReadinessOK       ReadinessStatus = "ok"
	ReadinessDegraded ReadinessStatus = "degraded"
)

type Health struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

type Readiness struct {
	Status             ReadinessStatus `json:"status"`
	Version            string          `json:"version"`
	Postgres           bool            `json:"postgres"`
	PostgresError      string          `json:"postgres_error,omitzero"`
	VectorStore        bool            `json:"vector_store"`
	VectorStoreVersion string          `json:"vector_store_version,omitzero"`
	VectorStoreError   string          `json:"vector_store_error,omitzero"`
	Docling            bool            `json:"docling"`
	DoclingError       string          `json:"docling_error,omitzero"`
	Embedding          *bool           `json:"embedding"`
	EmbeddingSource    string          `json:"embedding_source,omitzero"`
	EmbeddingError     string          `json:"embedding_error,omitzero"`
}

func healthDeclarations() []declaration {
	return []declaration{
		enumOf(ReadinessOK, ReadinessDegraded),
		typeOf(Health{}),
		typeOf(Readiness{}),
	}
}
