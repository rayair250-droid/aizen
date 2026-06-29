package corpus

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseJSONL(t *testing.T) {
	line := func(role, text string) string {
		return `{"type":"` + role + `","message":{"role":"` + role + `","content":[{"type":"text","text":"` + text + `"}]}}`
	}
	content := line("user", "we renamed the project to aizen") + "\n" +
		`{"type":"system","subtype":"reminder","content":"ignore me"}` + "\n" +
		line("assistant", "Got it, renaming.") + "\n"
	path := filepath.Join(t.TempDir(), "t.jsonl")
	os.WriteFile(path, []byte(content), 0o644)

	turns, err := ParseJSONL(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(turns) != 2 {
		t.Fatalf("got %d turns, want 2 (system line dropped)", len(turns))
	}
	if turns[0].Role != "user" || turns[0].Text != "we renamed the project to aizen" {
		t.Fatalf("turn 0 = %+v", turns[0])
	}
}
