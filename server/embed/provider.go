package embed

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/bigint/rag.computer/server/catalog"
)

const (
	requestTimeout = 60 * time.Second
	maxErrorBody   = 4096
)

const (
	inputDocument = "document"
	inputQuery    = "query"
)

const (
	defaultOpenAIBase = "https://api.openai.com/v1"
	defaultCohereBase = "https://api.cohere.com"
	defaultVoyageBase = "https://api.voyageai.com/v1"
)

var (
	ErrMissingBaseURL  = errors.New("OpenAI-compatible providers need a base URL.")
	ErrUnknownProvider = errors.New("Unknown embedding provider. Use openai, openai_compatible, cohere or voyage.")
	ErrCountMismatch   = errors.New("The embedding provider returned a different number of vectors than inputs.")
	ErrNonFinite       = errors.New("The embedding provider returned values that aren't finite numbers.")
)

type DimensionError struct {
	Provider string
	Model    string
	Got      int
	Want     int
}

func (e *DimensionError) Error() string {
	return fmt.Sprintf("The %s model %s returned vectors of length %d, but the collection expects %d.",
		e.Provider, e.Model, e.Got, e.Want)
}

type ProviderError struct {
	Provider string
	Status   int
	Body     string
	Header   http.Header
}

func (e *ProviderError) Error() string {
	return fmt.Sprintf("The %s embedding request failed with status %d.", e.Provider, e.Status)
}

func (e *ProviderError) RateLimited() bool {
	return e.Status == http.StatusTooManyRequests
}

type spec struct {
	maxInputs    int
	maxChars     int
	endpoint     func(base string) string
	defaultBase  string
	customBase   bool
	requireBase  bool
	encode       func(id catalog.Embedding, texts []string, inputType string) any
	decode       func(body []byte) ([][]float32, error)
	providerName string
}

var specs = map[string]*spec{
	"openai": {
		maxInputs:    2048,
		maxChars:     600_000,
		endpoint:     func(base string) string { return base + "/embeddings" },
		defaultBase:  defaultOpenAIBase,
		customBase:   true,
		encode:       openAIRequest,
		decode:       decodeIndexed,
		providerName: "OpenAI",
	},
	"openai_compatible": {
		maxInputs:    2048,
		maxChars:     600_000,
		endpoint:     func(base string) string { return base + "/embeddings" },
		customBase:   true,
		requireBase:  true,
		encode:       openAIRequest,
		decode:       decodeIndexed,
		providerName: "OpenAI-compatible",
	},
	"cohere": {
		maxInputs:    96,
		endpoint:     func(base string) string { return base + "/v2/embed" },
		defaultBase:  defaultCohereBase,
		encode:       cohereRequest,
		decode:       decodeCohere,
		providerName: "Cohere",
	},
	"voyage": {
		maxInputs:    128,
		maxChars:     480_000,
		endpoint:     func(base string) string { return base + "/embeddings" },
		defaultBase:  defaultVoyageBase,
		encode:       voyageRequest,
		decode:       decodeIndexed,
		providerName: "Voyage",
	},
}

func specFor(provider string) (*spec, error) {
	s, ok := specs[provider]
	if !ok {
		return nil, ErrUnknownProvider
	}
	return s, nil
}

func (s *spec) base(id catalog.Embedding) (string, error) {
	if s.customBase && id.BaseURL != "" {
		return id.BaseURL, nil
	}
	if s.requireBase {
		return "", ErrMissingBaseURL
	}
	return s.defaultBase, nil
}

func (s *spec) batches(texts []string) [][]string {
	var (
		out   [][]string
		start int
		chars int
	)
	for i, text := range texts {
		size := len(text)
		full := i-start >= s.maxInputs || (s.maxChars > 0 && i > start && chars+size > s.maxChars)
		if full {
			out = append(out, texts[start:i])
			start, chars = i, 0
		}
		chars += size
	}
	if start < len(texts) {
		out = append(out, texts[start:])
	}
	return out
}

func (s *spec) call(ctx context.Context, client *http.Client, root string, id catalog.Embedding,
	texts []string, inputType string) ([][]float32, error) {
	payload, err := json.Marshal(s.encode(id, texts, inputType))
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint(root), bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if id.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+id.APIKey)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		return nil, &ProviderError{Provider: s.providerName, Status: resp.StatusCode, Body: string(body), Header: resp.Header}
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	vectors, err := s.decode(body)
	if err != nil {
		return nil, fmt.Errorf("The %s embedding response couldn't be read: %w", s.providerName, err)
	}
	if len(vectors) != len(texts) {
		return nil, ErrCountMismatch
	}
	for _, vector := range vectors {
		if len(vector) != id.Dimension {
			return nil, &DimensionError{Provider: s.providerName, Model: id.Model, Got: len(vector), Want: id.Dimension}
		}
		for _, value := range vector {
			if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
				return nil, ErrNonFinite
			}
		}
	}
	return vectors, nil
}

func supportsOpenAIDimensions(model string) bool {
	return strings.HasPrefix(model, "text-embedding-3-")
}
