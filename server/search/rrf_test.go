package search

import (
	"math"
	"reflect"
	"testing"

	"github.com/bigint/rag.computer/server/vectors"
)

func hits(ids ...string) []vectors.Hit {
	out := make([]vectors.Hit, len(ids))
	for i, id := range ids {
		out[i] = vectors.Hit{Chunk: vectors.Chunk{ID: id}}
	}
	return out
}

func ids(hs []vectors.Hit) []string {
	out := make([]string, len(hs))
	for i, h := range hs {
		out[i] = h.ID
	}
	return out
}

func TestFusionRanksItemsInBothListsFirstAndNormalisesToOne(t *testing.T) {
	fused := Fuse([][]vectors.Hit{hits("a", "b", "c"), hits("b", "d")}, 60)
	if !reflect.DeepEqual(ids(fused), []string{"b", "a", "d", "c"}) {
		t.Fatalf("got %v", ids(fused))
	}
	want := math.Round((1.0/62+1.0/61)/(2.0/61)*1e6) / 1e6
	if fused[0].Score != want {
		t.Fatalf("got %v, want %v", fused[0].Score, want)
	}
	if fused[1].Score != math.Round((1.0/61)/(2.0/61)*1e6)/1e6 {
		t.Fatalf("got %v", fused[1].Score)
	}
}

func TestFusionOfATopRankedItemInEveryListScoresOne(t *testing.T) {
	fused := Fuse([][]vectors.Hit{hits("a"), hits("a")}, 60)
	if fused[0].Score != 1 {
		t.Fatalf("got %v", fused[0].Score)
	}
}

func TestFusionKeepsFirstSeenOrderForTies(t *testing.T) {
	fused := Fuse([][]vectors.Hit{hits("a"), hits("b")}, 60)
	if !reflect.DeepEqual(ids(fused), []string{"a", "b"}) {
		t.Fatalf("got %v", ids(fused))
	}
}

func TestFusionOfNothingIsEmpty(t *testing.T) {
	if got := Fuse(nil, 60); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestRecallCountsDistinctExpectedIDsFound(t *testing.T) {
	if got := Recall([]string{"a", "a", "x"}, []string{"a", "b"}); got != 0.5 {
		t.Fatalf("got %v", got)
	}
	if got := Recall([]string{"a"}, nil); got != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestReciprocalRankUsesTheFirstRelevantHit(t *testing.T) {
	if got := ReciprocalRank([]string{"x", "y", "b"}, []string{"b"}); got != 1.0/3 {
		t.Fatalf("got %v", got)
	}
	if got := ReciprocalRank([]string{"x"}, []string{"b"}); got != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestNDCGMatchesTheHandComputedValue(t *testing.T) {
	got := NDCG([]string{"x", "a", "b"}, []string{"a", "b", "c"})
	dcg := 1/math.Log2(3) + 1/math.Log2(4)
	ideal := 1/math.Log2(2) + 1/math.Log2(3) + 1/math.Log2(4)
	if math.Abs(got-dcg/ideal) > 1e-12 {
		t.Fatalf("got %v, want %v", got, dcg/ideal)
	}
	if got := NDCG([]string{"a"}, []string{"a", "b"}); got != 1 {
		t.Fatalf("got %v", got)
	}
	if got := NDCG(nil, []string{"a"}); got != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestForcedFiltersOverrideRequestedOnes(t *testing.T) {
	merged := MergeFilters(map[string]any{"tenant": "evil", "lang": "en"}, map[string]any{"tenant": map[string]any{"$eq": "t1"}})
	want := map[string]any{"tenant": map[string]any{"$eq": "t1"}, "lang": "en"}
	if !reflect.DeepEqual(merged, want) {
		t.Fatalf("got %v", merged)
	}
}

func TestInternalMetadataKeysStayPrivate(t *testing.T) {
	hit := vectors.Hit{Chunk: vectors.Chunk{ID: "x", Metadata: map[string]any{
		"char_start": 3.0, "char_end": 9.0, "page_no": 2.0, "content_kinds": []any{"table"},
		"multimodal_elements": []any{map[string]any{"kind": "table", "text": "t"}}, "lang": "en",
	}}}
	plain := toResult(hit, false)
	if !reflect.DeepEqual(plain.Metadata, map[string]any{"lang": "en"}) {
		t.Fatalf("got %v", plain.Metadata)
	}
	if *plain.CharStart != 3 || *plain.CharEnd != 9 || *plain.PageNo != 2 || len(plain.MultimodalElements) != 0 {
		t.Fatalf("got %+v", plain)
	}
	rich := toResult(hit, true)
	if len(rich.MultimodalElements) != 1 || rich.MultimodalElements[0].Kind != "table" {
		t.Fatalf("got %+v", rich.MultimodalElements)
	}
}
