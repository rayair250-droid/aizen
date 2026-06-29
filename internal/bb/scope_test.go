package bb

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseScope(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "scope.txt")
	os.WriteFile(f, []byte("# program acme\napi.acme.com\n*.acme.com\n\n# ignore\n"), 0o644)
	hosts, err := ParseScope(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(hosts) != 2 || hosts[0] != "api.acme.com" {
		t.Fatalf("hosts = %v", hosts)
	}
}

func TestParseScopeEmptyFailsClosed(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "empty.txt")
	os.WriteFile(f, []byte("# only comments\n\n"), 0o644)
	hosts, _ := ParseScope(f)
	if len(hosts) != 0 {
		t.Fatalf("empty scope must yield no hosts, got %v", hosts)
	}
}
