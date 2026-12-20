package embed

import (
	"encoding/json/v2"
	"errors"
	"slices"
	"strings"

	"github.com/bigint/rag.computer/server/catalog"
)

type openAIBody struct {
	Model          string   `json:"model"`
	Input          []string `json:"input"`
	EncodingFormat string   `json:"encoding_format"`
	Dimensions     int      `json:"dimensions,omitzero"`
}

func openAIRequest(id catalog.Embedding, texts []string, _ string) any {
	body := openAIBody{Model: id.Model, Input: texts, EncodingFormat: "float"}
	if supportsOpenAIDimensions(id.Model) {
		body.Dimensions = id.Dimension
	}
	return body
}

type cohereBody struct {
	Model           string   `json:"model"`
	Texts           []string `json:"texts"`
	InputType       string   `json:"input_type"`
	EmbeddingTypes  []string `json:"embedding_types"`
	OutputDimension int      `json:"output_dimension,omitzero"`
}

func cohereRequest(id catalog.Embedding, texts []string, inputType string) any {
	body := cohereBody{
		Model:          id.Model,
		Texts:          texts,
		InputType:      "search_document",
		EmbeddingTypes: []string{"float"},
	}
	if inputType == inputQuery {
		body.InputType = "search_query"
	}
	if cohereFlexible(id.Model) {
		body.OutputDimension = id.Dimension
	}
	return body
}

func cohereFlexible(model string) bool {
	return strings.HasPrefix(model, "embed-v4") || strings.HasPrefix(model, "embed-v5")
}

type voyageBody struct {
	Model           string   `json:"model"`
	Input           []string `json:"input"`
	InputType       string   `json:"input_type"`
	OutputDimension int      `json:"output_dimension,omitzero"`
}

func voyageRequest(id catalog.Embedding, texts []string, inputType string) any {
	body := voyageBody{Model: id.Model, Input: texts, InputType: inputDocument}
	if inputType == inputQuery {
		body.InputType = inputQuery
	}
	if voyageFlexible(id.Model) {
		body.OutputDimension = id.Dimension
	}
	return body
}

func voyageFlexible(model string) bool {
	switch {
	case strings.HasPrefix(model, "voyage-4"), strings.HasPrefix(model, "voyage-3.5"):
		return true
	}
	return model == "voyage-3-large" || model == "voyage-code-3"
}

type indexedItem struct {
	Index     int       `json:"index"`
	Embedding []float32 `json:"embedding"`
}

type indexedResponse struct {
	Data []indexedItem `json:"data"`
}

func decodeIndexed(body []byte) ([][]float32, error) {
	var resp indexedResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	slices.SortStableFunc(resp.Data, func(a, b indexedItem) int { return a.Index - b.Index })
	out := make([][]float32, len(resp.Data))
	for i, item := range resp.Data {
		out[i] = item.Embedding
	}
	return out, nil
}

type cohereResponse struct {
	Embeddings struct {
		Float [][]float32 `json:"float"`
	} `json:"embeddings"`
}

func decodeCohere(body []byte) ([][]float32, error) {
	var resp cohereResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	if resp.Embeddings.Float == nil {
		return nil, errors.New("no float embeddings in the response")
	}
	return resp.Embeddings.Float, nil
}
