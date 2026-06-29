package memsync

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIgnoresURLs(t *testing.T) {
	lines := []string{"see https://api.example.com/v2/endpoint.json for docs"}
	if got := Stale(lines); len(got) != 0 {
		t.Fatalf("URL must not be flagged as stale path, got %v", got)
	}
}

func TestFindsStalePaths(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "exists.go"), []byte("x"), 0o644)
	lines := []string{
		"the logic lives in " + filepath.Join(dir, "exists.go"),
		"see " + filepath.Join(dir, "gone.go") + " for details",
		"no path here at all",
	}
	stale := Stale(lines)
	if len(stale) != 1 {
		t.Fatalf("want 1 stale, got %d: %v", len(stale), stale)
	}
	if stale[0].Path == "" || stale[0].Line != 2 {
		t.Fatalf("stale entry wrong: %+v", stale[0])
	}
}
