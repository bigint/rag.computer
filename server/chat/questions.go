package chat

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/bigint/rag.computer/server/catalog"
	"github.com/bigint/rag.computer/server/model"
	"github.com/bigint/rag.computer/server/settings"
	"github.com/bigint/rag.computer/server/store"
)

const (
	questionCount         = 5
	questionDocuments     = 6
	questionChunks        = 4
	questionChunkChars    = 900
	questionPromptChunks  = 12
	questionMinTemp       = 0.7
	questionSystemPrompt  = "Generate concise, specific test questions for retrieval evaluation. Return JSON only."
	questionShape         = `{"questions":["question 1","question 2","question 3","question 4","question 5"]}`
	questionNoChunksLabel = "(no chunks available)"
)

var (
	errNoReadyDocuments = invalid("Generate questions after this collection has ready documents.")
	errNotFiveQuestions = upstream("Question generation did not return five questions.")
	errNoQuestionChoice = upstream("Question generation returned no choices.")
	listMarkerPattern   = regexp.MustCompile(`^\s*[-*\d.)]+\s*`)
)

type sampledDocument struct {
	ID         uuid.UUID
	Filename   string
	ChunkCount int
}

type sampledChunk struct {
	filename string
	text     string
}

func (s *Service) Suggestions(ctx context.Context, c *catalog.Collection) (model.ChatQuestionSuggestionsResponse, error) {
	out := model.ChatQuestionSuggestionsResponse{Collection: c.Name, Questions: []string{}}
	var (
		raw         []any
		modelName   *string
		generatedAt time.Time
	)
	err := s.core.Store.Read().QueryRow(ctx,
		"SELECT questions, model, generated_at FROM chat_question_suggestions WHERE collection_id = $1",
		c.ID).Scan(&raw, &modelName, &generatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, nil
	}
	if err != nil {
		return out, fmt.Errorf("read question suggestions: %w", err)
	}
	for _, item := range raw {
		if text, ok := item.(string); ok && text != "" {
			out.Questions = append(out.Questions, text)
		}
	}
	out.Model = modelName
	out.GeneratedAt = &generatedAt
	return out, nil
}

func (s *Service) GenerateSuggestions(ctx context.Context, userID *uuid.UUID, c *catalog.Collection,
	req model.ChatQuestionSuggestionsRequest) (model.ChatQuestionSuggestionsResponse, error) {
	modelName := s.core.Settings.String(ctx, settings.ChatModel)
	if req.Model != nil && *req.Model != "" {
		modelName = *req.Model
	}
	temperature := s.core.Settings.Float(ctx, settings.ChatTemperature)
	if req.Temperature != nil {
		temperature = *req.Temperature
	}
	credential, err := s.credential(ctx, userID, nil)
	if err != nil {
		return model.ChatQuestionSuggestionsResponse{}, err
	}
	baseURL, err := s.baseURL(ctx, nil)
	if err != nil {
		return model.ChatQuestionSuggestionsResponse{}, err
	}
	if err := guardInstanceKey(credential, baseURL, nil); err != nil {
		return model.ChatQuestionSuggestionsResponse{}, err
	}
	documents, err := s.sampleDocuments(ctx, c)
	if err != nil {
		return model.ChatQuestionSuggestionsResponse{}, err
	}
	chunks, err := s.sampleChunks(ctx, c, documents)
	if err != nil {
		return model.ChatQuestionSuggestionsResponse{}, err
	}
	text, err := s.complete(ctx, userID, call{
		baseURL:    baseURL,
		credential: credential,
		model:      modelName,
		messages: []Message{
			{Role: string(model.ChatRoleSystem), Content: questionSystemPrompt},
			{Role: string(model.ChatRoleUser), Content: questionPrompt(c.Name, documents, chunks)},
		},
		temperature: max(temperature, questionMinTemp),
		jsonObject:  true,
	})
	if errors.Is(err, errNoChoices) {
		return model.ChatQuestionSuggestionsResponse{}, errNoQuestionChoice
	}
	if err != nil {
		return model.ChatQuestionSuggestionsResponse{}, err
	}
	questions, err := parseQuestions(text)
	if err != nil {
		return model.ChatQuestionSuggestionsResponse{}, err
	}
	generatedAt := store.Now()
	if err := s.saveSuggestions(ctx, c.ID, questions, modelName, userID, generatedAt); err != nil {
		return model.ChatQuestionSuggestionsResponse{}, err
	}
	return model.ChatQuestionSuggestionsResponse{
		Collection:  c.Name,
		Questions:   questions,
		GeneratedAt: &generatedAt,
		Model:       &modelName,
	}, nil
}

func (s *Service) saveSuggestions(ctx context.Context, collectionID uuid.UUID, questions []string, modelName string,
	userID *uuid.UUID, generatedAt time.Time) error {
	tx, err := s.core.Store.Write(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	_, err = tx.Exec(ctx,
		`INSERT INTO chat_question_suggestions (collection_id, questions, model, generated_by, generated_at, updated_at)
         VALUES ($1, $2, $3, $4, $5, $5)
         ON CONFLICT (collection_id) DO UPDATE SET questions = excluded.questions, model = excluded.model,
             generated_by = excluded.generated_by, generated_at = excluded.generated_at, updated_at = excluded.updated_at`,
		collectionID, questions, modelName, userID, generatedAt)
	if err != nil {
		return fmt.Errorf("save question suggestions: %w", err)
	}
	return tx.Commit(ctx)
}

func (s *Service) sampleDocuments(ctx context.Context, c *catalog.Collection) ([]sampledDocument, error) {
	rows, err := s.core.Store.Read().Query(ctx,
		`SELECT id, filename, chunk_count FROM documents
         WHERE collection_id = $1 AND status = 'ready' AND chunk_count > 0
         ORDER BY random() LIMIT $2`, c.ID, questionDocuments)
	if err != nil {
		return nil, fmt.Errorf("sample documents: %w", err)
	}
	documents, err := pgx.CollectRows(rows, pgx.RowToStructByPos[sampledDocument])
	if err != nil {
		return nil, fmt.Errorf("sample documents: %w", err)
	}
	if len(documents) == 0 {
		return nil, errNoReadyDocuments
	}
	return documents, nil
}

func (s *Service) sampleChunks(ctx context.Context, c *catalog.Collection, documents []sampledDocument) ([]sampledChunk, error) {
	var out []sampledChunk
	for _, document := range documents {
		offset := 0
		if spread := document.ChunkCount - questionChunks; spread > 0 {
			offset = rand.IntN(spread + 1)
		}
		chunks, _, err := s.vectors.Chunks(ctx, c, document.ID.String(), questionChunks, offset)
		if err != nil {
			return nil, fmt.Errorf("sample chunks: %w", err)
		}
		for _, chunk := range chunks {
			out = append(out, sampledChunk{filename: document.Filename, text: chunk.Text})
		}
	}
	return out, nil
}

func questionPrompt(collection string, documents []sampledDocument, chunks []sampledChunk) string {
	filenames := make([]string, len(documents))
	for i, document := range documents {
		filenames[i] = "- " + document.Filename
	}
	var lines []string
	for i, chunk := range chunks[:min(len(chunks), questionPromptChunks)] {
		lines = append(lines, "["+strconv.Itoa(i+1)+"] "+chunk.filename+"\n"+truncateRunes(chunk.text, questionChunkChars))
	}
	chunkText := strings.Join(lines, "\n\n")
	if chunkText == "" {
		chunkText = questionNoChunksLabel
	}
	return "Collection: \"" + collection + "\"\n\n" +
		"Ready documents:\n" + strings.Join(filenames, "\n") + "\n\n" +
		"Sampled chunks:\n" + chunkText + "\n\n" +
		"Return exactly this JSON shape: " + questionShape + ". " +
		"Each question must be answerable from the collection, varied, and useful for testing retrieval."
}

func parseQuestions(text string) ([]string, error) {
	var candidates []any
	if object, ok := jsonObjectText(text); ok {
		var decoded any
		if err := json.Unmarshal([]byte(object), &decoded); err == nil {
			if fields, ok := decoded.(map[string]any); ok {
				candidates, _ = fields["questions"].([]any)
			}
		} else {
			candidates = lineQuestions(text)
		}
	} else {
		candidates = lineQuestions(text)
	}
	cleaned := cleanQuestions(candidates)
	if len(cleaned) != questionCount {
		return nil, errNotFiveQuestions
	}
	return cleaned, nil
}

func jsonObjectText(text string) (string, bool) {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end < start {
		return "", false
	}
	return text[start : end+1], true
}

func lineQuestions(text string) []any {
	var out []any
	for _, line := range splitLines(text) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		out = append(out, strings.TrimSpace(listMarkerPattern.ReplaceAllString(line, "")))
	}
	return out
}

func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}

func cleanQuestions(values []any) []string {
	out := []string{}
	for _, value := range values {
		text, ok := value.(string)
		if !ok {
			continue
		}
		cleaned := strings.Trim(strings.Join(strings.Fields(text), " "), `"`)
		if cleaned == "" || slices.Contains(out, cleaned) {
			continue
		}
		out = append(out, cleaned)
		if len(out) == questionCount {
			break
		}
	}
	return out
}
