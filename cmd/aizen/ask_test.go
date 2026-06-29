package main

import (
	"context"
	"path/filepath"
	"testing"

	"aizen/internal/rag"
	"aizen/internal/store"
)

// Two projects' indices must never see each other's chunks.
func TestScopePartition(t *testing.T) {
	home := t.TempDir()
	alphaDB, _ := store.Open(filepath.Join(home, "index", "alpha.db"))
	betaDB, _ := store.Open(filepath.Join(home, "index", "beta.db"))
	defer alphaDB.Close()
	defer betaDB.Close()

	alphaDB.Upsert(store.Chunk{Source: "a", SourceType: "repo", Trust: "high", Text: "the widget configuration guide"})
	betaDB.Upsert(store.Chunk{Source: "b", SourceType: "repo", Trust: "high", Text: "the gadget calibration routine"})

	hits, _ := rag.Recall(context.Background(), betaDB, nil, "widget configuration", 5)
	for _, h := range hits {
		if h.Source == "a" {
			t.Fatal("scope leak: beta index returned an alpha chunk")
		}
	}
	ownHits, _ := rag.Recall(context.Background(), betaDB, nil, "gadget calibration", 5)
	if len(ownHits) == 0 || ownHits[0].Source != "b" {
		t.Fatalf("scope test: beta index should return its own chunk, got %+v", ownHits)
	}
}
