package model

type EvaluationCase struct {
	Query       string         `json:"query"`
	RelevantIDs []string       `json:"relevant_ids"`
	TopK        *int           `json:"top_k,omitempty"`
	Filters     map[string]any `json:"filters,omitempty"`
}

type EvaluationRequest struct {
	Collection string           `json:"collection"`
	Cases      []EvaluationCase `json:"cases"`
	TopK       int              `json:"top_k"`
	SearchMode *SearchMode      `json:"search_mode,omitempty"`
	Filters    map[string]any   `json:"filters,omitempty"`
}

type EvaluationCaseResult struct {
	Query          string   `json:"query"`
	HitIDs         []string `json:"hit_ids"`
	ExpectedIDs    []string `json:"expected_ids"`
	RecallAtK      float64  `json:"recall_at_k"`
	ReciprocalRank float64  `json:"reciprocal_rank"`
	NDCGAtK        float64  `json:"ndcg_at_k"`
}

type EvaluationResponse struct {
	Collection   string                 `json:"collection"`
	TotalCases   int                    `json:"total_cases"`
	RecallAtKAvg float64                `json:"recall_at_k_avg"`
	MRR          float64                `json:"mrr"`
	NDCGAtKAvg   float64                `json:"ndcg_at_k_avg"`
	PerCase      []EvaluationCaseResult `json:"per_case"`
}

func evaluationDeclarations() []declaration {
	return []declaration{
		typeOf(EvaluationCase{}),
		typeOf(EvaluationRequest{}),
		typeOf(EvaluationCaseResult{}),
		typeOf(EvaluationResponse{}),
	}
}
