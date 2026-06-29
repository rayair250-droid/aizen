package skill

import (
	"os"
	"path/filepath"
	"testing"
)

const sample = `---
name: leak-hunt
description: scan a repo for secrets before pushing
when_to_use: before any git push to a public remote
---
Run leak-scan, then review every finding by hand.
`

func TestParse(t *testing.T) {
	s, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "leak-hunt" || s.Description == "" || s.WhenToUse == "" {
		t.Fatalf("front-matter not parsed: %+v", s)
	}
	if s.Body == "" || s.Body[0] == '-' {
		t.Fatalf("body should exclude front-matter, got %q", s.Body)
	}
}

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "leak-hunt"), 0o755)
	os.WriteFile(filepath.Join(root, "leak-hunt", "SKILL.md"), []byte(sample), 0o644)
	skills := Discover(root)
	if len(skills) != 1 || skills[0].Name != "leak-hunt" {
		t.Fatalf("discover = %+v", skills)
	}
}
