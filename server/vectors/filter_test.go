package vectors

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bigint/rag.computer/server/httpapi"
)

func TestAnEmptyFilterCompilesToNothing(t *testing.T) {
	f, err := ParseFilter(nil)
	if err != nil || f != nil {
		t.Fatalf("got %v, %v", f, err)
	}
	where, args := f.clause(3)
	if where != "TRUE" || args != nil {
		t.Fatalf("got %q %v", where, args)
	}
}

func TestAScalarValueMeansEqualityOnMetadata(t *testing.T) {
	f, err := ParseFilter(map[string]any{"lang": "en"})
	if err != nil {
		t.Fatal(err)
	}
	if f.SQL != "metadata @> $1::jsonb" {
		t.Fatalf("got %q", f.SQL)
	}
	if !reflect.DeepEqual(f.Args, []any{map[string]any{"lang": "en"}}) {
		t.Fatalf("got %v", f.Args)
	}
}

func TestFieldsCompileInSortedOrderJoinedByAnd(t *testing.T) {
	f, err := ParseFilter(map[string]any{
		"year":        map[string]any{"$gte": 2020.0, "$lt": 2025.0},
		"chunk_index": map[string]any{"$in": []any{1.0, 2.0}},
		"id":          "abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "chunk_index = ANY($1::float8[]) AND id = $2::text AND " +
		"CASE WHEN jsonb_typeof(metadata -> $3::text) = 'number' THEN (metadata ->> $3::text)::float8 >= $4::float8 ELSE FALSE END AND " +
		"CASE WHEN jsonb_typeof(metadata -> $5::text) = 'number' THEN (metadata ->> $5::text)::float8 < $6::float8 ELSE FALSE END"
	if f.SQL != want {
		t.Fatalf("got  %q\nwant %q", f.SQL, want)
	}
	if len(f.Args) != 6 {
		t.Fatalf("got %d args", len(f.Args))
	}
}

func TestPlaceholdersShiftPastTheQueryArguments(t *testing.T) {
	f, err := ParseFilter(map[string]any{"a": "x", "b": map[string]any{"$ne": true}})
	if err != nil {
		t.Fatal(err)
	}
	where, _ := f.clause(3)
	if where != "metadata @> $4::jsonb AND NOT (metadata @> $5::jsonb)" {
		t.Fatalf("got %q", where)
	}
}

func TestDocumentIDMapsToTheColumnAndEmptyMeansNull(t *testing.T) {
	f, err := ParseFilter(map[string]any{"document_id": ""})
	if err != nil {
		t.Fatal(err)
	}
	if f.SQL != "document_id IS NULL" {
		t.Fatalf("got %q", f.SQL)
	}
	f, err = ParseFilter(map[string]any{"document_id": "not-a-uuid"})
	if err != nil {
		t.Fatal(err)
	}
	if f.SQL != "FALSE" {
		t.Fatalf("got %q", f.SQL)
	}
	f, err = ParseFilter(map[string]any{"document_id": map[string]any{"$ne": "0190a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b"}})
	if err != nil {
		t.Fatal(err)
	}
	if f.SQL != "document_id IS DISTINCT FROM $1::uuid" {
		t.Fatalf("got %q", f.SQL)
	}
}

func TestAnEmptyInListMatchesNothing(t *testing.T) {
	f, err := ParseFilter(map[string]any{"tag": map[string]any{"$in": []any{}}})
	if err != nil {
		t.Fatal(err)
	}
	if f.SQL != "FALSE" {
		t.Fatalf("got %q", f.SQL)
	}
}

func TestBadFiltersAreRejectedAsBadRequests(t *testing.T) {
	cases := map[string]map[string]any{
		"bad field":        {"a-b": "x"},
		"null value":       {"a": nil},
		"list value":       {"a": []any{"x"}},
		"no operators":     {"a": map[string]any{}},
		"unknown operator": {"a": map[string]any{"$regex": "x"}},
		"string range":     {"a": map[string]any{"$gt": "x"}},
		"bool range":       {"a": map[string]any{"$lt": true}},
		"in not a list":    {"a": map[string]any{"$in": "x"}},
		"in with objects":  {"a": map[string]any{"$in": []any{map[string]any{}}}},
		"eq with list":     {"a": map[string]any{"$eq": []any{}}},
	}
	for name, raw := range cases {
		_, err := ParseFilter(raw)
		var httpErr *httpapi.Error
		if !errors.As(err, &httpErr) || httpErr.Status != 400 || !strings.HasPrefix(httpErr.Message, "That filter is invalid: ") {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestMoreThanThirtyTwoConditionsIsRejected(t *testing.T) {
	raw := map[string]any{}
	for i := range 33 {
		raw["f"+strings.Repeat("x", i)] = "v"
	}
	if _, err := ParseFilter(raw); err == nil {
		t.Fatal("expected an error")
	}
	delete(raw, "f")
	if _, err := ParseFilter(raw); err != nil {
		t.Fatal(err)
	}
}

func TestTokenizeKeepsLongEnoughTokensLowercased(t *testing.T) {
	got := Tokenize("What is GPT-4o? a b v1.2 foo_bar, x:y!")
	want := []string{"what", "is", "gpt-4o", "v1.2", "foo_bar", "x:y"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestKeywordScoreIsTheFractionOfTermsMatchedOnWordBoundaries(t *testing.T) {
	terms := []string{"cat", "dog", "fish"}
	if got := KeywordScore("The CAT sat with a dog.", terms); got != 2.0/3.0 {
		t.Fatalf("got %v", got)
	}
	if got := KeywordScore("concatenate dogma", terms); got != 0 {
		t.Fatalf("got %v", got)
	}
	if got := KeywordScore("café", []string{"caf"}); got != 0 {
		t.Fatalf("got %v", got)
	}
	if got := KeywordScore("ends with foo. then", []string{"foo."}); got != 0 {
		t.Fatalf("got %v", got)
	}
	if got := KeywordScore("foo.bar", []string{"foo."}); got != 1 {
		t.Fatalf("got %v", got)
	}
	if got := KeywordScore("anything", nil); got != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestRescoreDropsZerosAndSortsStablyByScore(t *testing.T) {
	candidates := []Chunk{
		{ID: "a", Text: "alpha only"},
		{ID: "b", Text: "nothing here"},
		{ID: "c", Text: "alpha beta gamma"},
		{ID: "d", Text: "beta again"},
	}
	hits := Rescore(candidates, []string{"alpha", "beta", "gamma"}, 10)
	var ids []string
	for _, h := range hits {
		ids = append(ids, h.ID)
	}
	if !reflect.DeepEqual(ids, []string{"c", "a", "d"}) {
		t.Fatalf("got %v", ids)
	}
	if hits[1].Score != 0.3333 {
		t.Fatalf("got %v", hits[1].Score)
	}
	if got := Rescore(candidates, []string{"alpha", "beta", "gamma"}, 1); len(got) != 1 {
		t.Fatalf("got %d", len(got))
	}
}

func TestOnlyTablesBigRAGMadeAreAccepted(t *testing.T) {
	if !ValidTable("chunks_0123456789abcdef0123456789abcdef") {
		t.Fatal("rejected a valid name")
	}
	for _, name := range []string{"chunks_x", "users", `chunks_0123456789abcdef0123456789abcdef"; drop`} {
		if ValidTable(name) {
			t.Fatalf("accepted %q", name)
		}
	}
}
