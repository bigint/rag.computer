package vectors

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
)

var tokenPattern = regexp.MustCompile(`[a-zA-Z0-9][a-zA-Z0-9_.:-]*`)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func Tokenize(query string) []string {
	var terms []string
	for _, token := range tokenPattern.FindAllString(query, -1) {
		if len(token) >= 2 {
			terms = append(terms, strings.ToLower(token))
		}
	}
	return terms
}

func KeywordScore(text string, terms []string) float64 {
	if len(terms) == 0 {
		return 0
	}
	lowered := strings.ToLower(text)
	matched := 0
	for _, term := range terms {
		if containsWord(lowered, term) {
			matched++
		}
	}
	return float64(matched) / float64(len(terms))
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}

func containsWord(text, term string) bool {
	if term == "" {
		return false
	}
	first, _ := utf8.DecodeRuneInString(term)
	last, _ := utf8.DecodeLastRuneInString(term)
	firstWord, lastWord := isWordRune(first), isWordRune(last)
	for from := 0; from <= len(text)-len(term); {
		i := strings.Index(text[from:], term)
		if i < 0 {
			return false
		}
		start := from + i
		end := start + len(term)
		before := false
		if start > 0 {
			r, _ := utf8.DecodeLastRuneInString(text[:start])
			before = isWordRune(r)
		}
		after := false
		if end < len(text) {
			r, _ := utf8.DecodeRuneInString(text[end:])
			after = isWordRune(r)
		}
		if before != firstWord && after != lastWord {
			return true
		}
		from = start + 1
	}
	return false
}

func websearchText(terms []string) string {
	quoted := make([]string, len(terms))
	for i, term := range terms {
		quoted[i] = `"` + term + `"`
	}
	return strings.Join(quoted, " or ")
}

func Rescore(candidates []Chunk, terms []string, limit int) []Hit {
	hits := make([]Hit, 0, len(candidates))
	for _, candidate := range candidates {
		score := KeywordScore(candidate.Text, terms)
		if score > 0 {
			hits = append(hits, Hit{Chunk: candidate, Score: math.Round(score*1e4) / 1e4})
		}
	}
	slices.SortStableFunc(hits, func(a, b Hit) int {
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		}
		return 0
	})
	if limit > 0 && len(hits) > limit {
		hits = hits[:limit]
	}
	return hits
}

func (s *Store) Keyword(ctx context.Context, c *catalog.Collection, query string, o SearchOptions) ([]Hit, error) {
	table, err := collectionTable(c)
	if err != nil {
		return nil, err
	}
	terms := Tokenize(query)
	if len(terms) == 0 {
		return []Hit{}, nil
	}
	k := o.TopK
	if k <= 0 {
		k = defaultTopK
	}
	pool := max(o.Pool, k)
	candidates, err := s.keywordCandidates(ctx, table, terms, pool, o.Filter)
	if err != nil {
		return nil, err
	}
	hits := Rescore(candidates, terms, k)
	if o.MinScore != nil {
		hits = slices.DeleteFunc(hits, func(h Hit) bool { return h.Score < *o.MinScore })
	}
	return hits, nil
}

func (s *Store) keywordCandidates(ctx context.Context, table string, terms []string, pool int, f *Filter) ([]Chunk, error) {
	db := s.read()
	text := websearchText(terms)
	var nodes int
	if err := db.QueryRow(ctx, "SELECT numnode(websearch_to_tsquery('simple', $1))", text).Scan(&nodes); err != nil {
		return nil, fmt.Errorf("parse keyword query: %w", err)
	}
	where, filterArgs := f.clause(2)
	var (
		query string
		first any
	)
	if nodes > 0 {
		first = text
		query = `SELECT ` + chunkColumns + ` FROM ` + table + `
WHERE tsv @@ websearch_to_tsquery('simple', $1) AND ` + where + `
ORDER BY ts_rank_cd(tsv, websearch_to_tsquery('simple', $1)) DESC, id
LIMIT $2`
	} else {
		patterns := make([]string, len(terms))
		for i, term := range terms {
			patterns[i] = "%" + likeEscaper.Replace(term) + "%"
		}
		first = patterns
		query = `SELECT ` + chunkColumns + ` FROM ` + table + `
WHERE text ILIKE ANY($1::text[]) AND ` + where + `
ORDER BY document_id, chunk_index, id
LIMIT $2`
	}
	args := append([]any{first, pool}, filterArgs...)
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search keywords: %w", err)
	}
	candidates, err := pgx.CollectRows(rows, scanChunk)
	if err != nil {
		return nil, fmt.Errorf("search keywords: %w", err)
	}
	return candidates, nil
}
