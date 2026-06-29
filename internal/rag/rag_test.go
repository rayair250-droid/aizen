package rag

import (
	"context"
	"path/filepath"
	"testing"

	"aizen/internal/store"
)

type mockEmb struct{ vecs map[string][]float64 }

func (m mockEmb) Embed(_ context.Context, text string) ([]float64, error) { return m.vecs[text], nil }

func TestRecallBM25NoModel(t *testing.T) {
	db, _ := store.Open(filepath.Join(t.TempDir(), "t.db"))
	defer db.Close()
	db.Upsert(store.Chunk{Source: "1", SourceType: "repo", Trust: "high", Text: "binary search tree balancing proof"})
	db.Upsert(store.Chunk{Source: "2", SourceType: "repo", Trust: "high", Text: "the cat sat on the mat"})

	// No embedder -> BM25-only recall still works.
	got, err := Recall(context.Background(), db, nil, "binary tree", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || got[0].Source != "1" {
		t.Fatalf("expected chunk 1 first, got %+v", got)
	}
}

func TestRecallEmbeddingRerank(t *testing.T) {
	db, _ := store.Open(filepath.Join(t.TempDir(), "t.db"))
	defer db.Close()
	db.Upsert(store.Chunk{Source: "a", SourceType: "repo", Trust: "high", Text: "common alpha"})
	db.Upsert(store.Chunk{Source: "b", SourceType: "repo", Trust: "high", Text: "common beta"})
	db.SetVector("a", []float64{1, 0})
	db.SetVector("b", []float64{0, 1})

	emb := mockEmb{vecs: map[string][]float64{"common": {1, 0}}}
	got, err := Recall(context.Background(), db, emb, "common", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || got[0].Source != "a" {
		t.Fatalf("embedding re-rank should put 'a' first (cosine 1 vs 0), got %+v", got)
	}
}
