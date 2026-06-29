package corpus

import (
	"context"
	"path/filepath"
	"testing"

	"aizen/internal/store"
)

func TestIngestPDFsWithFakeExtractor(t *testing.T) {
	db, _ := store.Open(filepath.Join(t.TempDir(), "papers.db"))
	defer db.Close()

	fake := func(path string) (string, error) {
		return "an example research result. " + filepath.Base(path), nil
	}
	n, err := IngestPDFs(context.Background(), db, nil, []string{"/papers/a.pdf", "/papers/b.pdf"}, fake)
	if err != nil {
		t.Fatal(err)
	}
	if n < 2 {
		t.Fatalf("expected >=2 chunks, got %d", n)
	}
	all, _ := db.All()
	for _, c := range all {
		if c.SourceType != "published_pdf" || c.Trust != "high" {
			t.Fatalf("bad provenance: %+v", c)
		}
	}
}

func TestIngestPDFsScrubs(t *testing.T) {
	db, _ := store.Open(filepath.Join(t.TempDir(), "g.db"))
	defer db.Close()
	leaky := func(string) (string, error) { return "reach me at user@example.com", nil }
	IngestPDFs(context.Background(), db, nil, []string{"/x.pdf"}, leaky)
	all, _ := db.All()
	for _, c := range all {
		if contains(c.Text, "user@example.com") {
			t.Fatal("email leaked into PDF corpus")
		}
	}
}

func contains(s, sub string) bool { return len(s) >= len(sub) && (indexOf(s, sub) >= 0) }
func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
