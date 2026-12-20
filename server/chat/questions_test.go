package chat

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestParseQuestionsFromJSON(t *testing.T) {
	text := "Here you go: {\"questions\": [\"  What is A? \", \"What is B?\", \"\\\"What is C?\\\"\", " +
		"\"What is B?\", \"What  is\\nD?\", \"What is E?\", \"What is F?\"]} thanks"
	got, err := parseQuestions(text)
	if err != nil {
		t.Fatalf("parseQuestions: %v", err)
	}
	want := "What is A?|What is B?|What is C?|What is D?|What is E?"
	if strings.Join(got, "|") != want {
		t.Fatalf("got %q", got)
	}
}

func TestParseQuestionsFromLines(t *testing.T) {
	text := "1. First?\n2) Second?\n- Third?\n* Fourth?\n\n5. Fifth?"
	got, err := parseQuestions(text)
	if err != nil || strings.Join(got, "|") != "First?|Second?|Third?|Fourth?|Fifth?" {
		t.Fatalf("got %q, err %v", got, err)
	}
}

func TestParseQuestionsNeedsFive(t *testing.T) {
	if _, err := parseQuestions(`{"questions":["a","b"]}`); err != errNotFiveQuestions {
		t.Fatalf("err = %v", err)
	}
	if _, err := parseQuestions(`{"other":1}`); err != errNotFiveQuestions {
		t.Fatalf("err = %v", err)
	}
}

func TestQuestionPrompt(t *testing.T) {
	documents := []sampledDocument{{ID: uuid.New(), Filename: "a.pdf"}, {ID: uuid.New(), Filename: "b.md"}}
	got := questionPrompt("docs", documents, nil)
	want := "Collection: \"docs\"\n\nReady documents:\n- a.pdf\n- b.md\n\nSampled chunks:\n(no chunks available)\n\n" +
		"Return exactly this JSON shape: " + questionShape + ". " +
		"Each question must be answerable from the collection, varied, and useful for testing retrieval."
	if got != want {
		t.Fatalf("got\n%q", got)
	}
	got = questionPrompt("docs", documents[:1], []sampledChunk{{filename: "a.pdf", text: strings.Repeat("x", 1000)}})
	if !strings.Contains(got, "[1] a.pdf\n"+strings.Repeat("x", 900)+"\n\nReturn") {
		t.Fatalf("got\n%q", got)
	}
}
