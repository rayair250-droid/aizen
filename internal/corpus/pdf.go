package corpus

import (
	"context"
	"os/exec"
	"strconv"

	"aizen/internal/chunk"
	"aizen/internal/redact"
	"aizen/internal/store"
)

// Embedder mirrors rag.Embedder so corpus can embed without importing rag.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float64, error)
}

// Extractor turns a PDF path into plain text. Production uses PdftotextExtract;
// tests inject a fake.
type Extractor func(path string) (string, error)

// PdftotextExtract runs poppler's pdftotext (writes to stdout via "-").
func PdftotextExtract(path string) (string, error) {
	out, err := exec.Command("pdftotext", "-q", path, "-").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// IngestPDFs extracts, scrubs, chunks, and stores each PDF as published_pdf/high.
func IngestPDFs(ctx context.Context, db *store.DB, emb Embedder, paths []string, extract Extractor) (int, error) {
	count := 0
	for _, p := range paths {
		text, err := extract(p)
		if err != nil {
			continue // skip unreadable/scanned-without-OCR; never fail the whole batch
		}
		clean, _ := redact.Scrub(text)
		for i, ch := range chunk.Split(clean, 200, 40) {
			src := p + ":" + strconv.Itoa(i)
			c := store.Chunk{Source: src, SourceType: "published_pdf", Trust: "high", Text: ch}
			if err := db.Upsert(c); err != nil {
				return count, err
			}
			if emb != nil {
				if v, e := emb.Embed(ctx, ch); e == nil {
					_ = db.SetVector(src, v)
				}
			}
			count++
		}
	}
	return count, nil
}
