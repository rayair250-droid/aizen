package rag

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"aizen/internal/bm25"
	"aizen/internal/chunk"
	"aizen/internal/store"
)

// Embedder is the subset of llm.Client that rag needs (so tests can pass nil/mocks).
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float64, error)
}

const (
	chunkWords     = 200
	chunkOverlap   = 40
	bm25Candidates = 40
)

var indexExts = map[string]bool{
	".go": true, ".md": true, ".py": true, ".txt": true, ".sol": true,
	".js": true, ".ts": true, ".json": true, ".sh": true, ".html": true,
}

var skipDirs = map[string]bool{".git": true, ".venv": true, "node_modules": true, "vendor": true, "__pycache__": true}

// Ingest walks paths (files or dirs), chunks indexable text files, and upserts
// chunks into db. If emb != nil, each chunk is embedded and its vector stored.
func Ingest(ctx context.Context, db *store.DB, emb Embedder, sourceType string, paths ...string) (int, error) {
	count := 0
	for _, root := range paths {
		err := filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
			if err == nil && fi.IsDir() && skipDirs[fi.Name()] {
				return filepath.SkipDir
			}
			if err != nil || fi.IsDir() {
				return nil // skip unreadable/dirs, never fail the whole ingest
			}
			if !indexExts[strings.ToLower(filepath.Ext(p))] {
				return nil
			}
			data, err := os.ReadFile(p)
			if err != nil {
				return nil
			}
			for i, ch := range chunk.Split(string(data), chunkWords, chunkOverlap) {
				src := p + ":" + strconv.Itoa(i)
				c := store.Chunk{Source: src, SourceType: sourceType, Trust: "high", Text: ch}
				if err := db.Upsert(c); err != nil {
					return err
				}
				if emb != nil {
					if v, e := emb.Embed(ctx, ch); e == nil {
						_ = db.SetVector(src, v)
					}
				}
				count++
			}
			return nil
		})
		if err != nil {
			return count, err
		}
	}
	return count, nil
}

// Recall returns up to n chunks most relevant to query: BM25 narrows to
// bm25Candidates, then (if emb != nil and vectors exist) cosine re-ranks.
func Recall(ctx context.Context, db *store.DB, emb Embedder, query string, n int) ([]store.Chunk, error) {
	all, err := db.All()
	if err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, nil
	}
	texts := make([]string, len(all))
	for i, c := range all {
		texts[i] = c.Text
	}
	cand := bm25.New(texts).TopN(query, bm25Candidates)
	if len(cand) == 0 {
		return nil, nil
	}

	// BM25-only path (no model / no query embedding).
	if emb == nil {
		return take(all, cand, n), nil
	}
	qv, err := emb.Embed(ctx, query)
	if err != nil || len(qv) == 0 {
		return take(all, cand, n), nil // degrade to BM25 order
	}
	type sc struct {
		id    int
		score float64
	}
	var scored []sc
	for _, id := range cand {
		s := Cosine(qv, all[id].Vector)
		if all[id].Trust == "high" {
			s += 0.05 // small provenance boost
		}
		scored = append(scored, sc{id, s})
	}
	// stable sort desc
	for i := 1; i < len(scored); i++ {
		for j := i; j > 0 && scored[j].score > scored[j-1].score; j-- {
			scored[j], scored[j-1] = scored[j-1], scored[j]
		}
	}
	ids := make([]int, 0, n)
	for i := 0; i < len(scored) && i < n; i++ {
		ids = append(ids, scored[i].id)
	}
	return take(all, ids, n), nil
}

func take(all []store.Chunk, ids []int, n int) []store.Chunk {
	if n > len(ids) {
		n = len(ids)
	}
	out := make([]store.Chunk, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, all[ids[i]])
	}
	return out
}
