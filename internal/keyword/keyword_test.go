package keyword

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuiltinResolve(t *testing.T) {
	m := New()
	cmd, ok := m.Resolve("scan")
	if !ok || cmd != "scan" {
		t.Fatalf("builtin 'scan' should resolve to \"scan\", got %q ok=%v", cmd, ok)
	}
	if cmd, ok := m.Resolve("save"); !ok || cmd != "backup aizen-backup.tar.gz" {
		t.Fatalf("builtin 'save' = %q ok=%v", cmd, ok)
	}
	if cmd, ok := m.Resolve("status"); !ok || cmd != "engine list" {
		t.Fatalf("builtin 'status' = %q ok=%v", cmd, ok)
	}
}

func TestUserOverridesAndAdds(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "keywords.toml")
	os.WriteFile(f, []byte("[keywords]\naudit = \"bb safe-check\"\nscan = \"scan ./src\"\n"), 0o644)
	m := New()
	m.LoadFile(f)
	if cmd, ok := m.Resolve("audit"); !ok || cmd != "bb safe-check" {
		t.Fatalf("user macro 'audit' = %q ok=%v", cmd, ok)
	}
	if cmd, _ := m.Resolve("scan"); cmd != "scan ./src" {
		t.Fatalf("user override of 'scan' failed: %q", cmd)
	}
}

func TestUnknownSuggest(t *testing.T) {
	m := New()
	if _, ok := m.Resolve("scn"); ok {
		t.Fatal("typo should not resolve")
	}
	if s := m.Suggest("scn"); s != "scan" {
		t.Fatalf("Suggest('scn') = %q, want scan", s)
	}
}

func TestMergeDoesNotOverrideExisting(t *testing.T) {
	m := New()
	before, _ := m.Resolve("scan")
	m.Merge(map[string]string{"scan": "SHOULD-NOT-WIN", "newkw": "engine list"})
	if got, _ := m.Resolve("scan"); got != before {
		t.Fatalf("Merge must not override existing 'scan': %q", got)
	}
	if got, ok := m.Resolve("newkw"); !ok || got != "engine list" {
		t.Fatalf("Merge should add 'newkw', got %q ok=%v", got, ok)
	}
}
