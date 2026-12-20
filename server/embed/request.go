package embed

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/bigint/rag.computer/server/catalog"
)

var maxBatchSize = regexp.MustCompile(`(?i)maximum allowed batch size (\d+)`)

func batchTooLarge(err error) (int, bool) {
	var perr *ProviderError
	if !errors.As(err, &perr) {
		return 0, false
	}
	switch perr.Status {
	case http.StatusRequestEntityTooLarge:
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		if !strings.Contains(strings.ToLower(perr.Body), "batch size") {
			return 0, false
		}
	default:
		return 0, false
	}
	if match := maxBatchSize.FindStringSubmatch(perr.Body); match != nil {
		if size, err := strconv.Atoi(match[1]); err == nil && size > 0 {
			return size, true
		}
	}
	return 0, true
}

func (s *Service) batchCap(root string, fallback int) int {
	if learned, ok := s.caps.Load(root); ok {
		return min(learned.(int), fallback)
	}
	return fallback
}

func (s *Service) lowerCap(root string, size int) {
	for {
		current, loaded := s.caps.LoadOrStore(root, size)
		if !loaded || current.(int) <= size || s.caps.CompareAndSwap(root, current, size) {
			return
		}
	}
}

func (s *Service) request(ctx context.Context, sp *spec, id catalog.Embedding, texts []string, inputType string,
	policy retryPolicy) ([][]float32, error) {
	client, root, err := s.connect(ctx, sp, id)
	if err != nil {
		return nil, err
	}
	sized := *sp
	sized.maxInputs = s.batchCap(root, sp.maxInputs)
	batches := sized.batches(texts)
	results := make([][][]float32, len(batches))
	group, groupCtx := errgroup.WithContext(ctx)
	var send func(ctx context.Context, batch []string) ([][]float32, error)
	send = func(ctx context.Context, batch []string) ([][]float32, error) {
		vectors, err := s.withRetries(ctx, id, policy, func(callCtx context.Context) ([][]float32, error) {
			return sp.call(callCtx, client, root, id, batch, inputType)
		})
		limit, tooLarge := batchTooLarge(err)
		if !tooLarge || len(batch) < 2 {
			return vectors, err
		}
		if limit <= 0 || limit >= len(batch) {
			limit = len(batch) / 2
		}
		s.lowerCap(root, limit)
		out := make([][]float32, 0, len(batch))
		for start := 0; start < len(batch); start += limit {
			part, err := send(ctx, batch[start:min(start+limit, len(batch))])
			if err != nil {
				return nil, err
			}
			out = append(out, part...)
		}
		return out, nil
	}
	for i, batch := range batches {
		group.Go(func() error {
			vectors, err := send(groupCtx, batch)
			results[i] = vectors
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	out := make([][]float32, 0, len(texts))
	for _, vectors := range results {
		out = append(out, vectors...)
	}
	return out, nil
}
