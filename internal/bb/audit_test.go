package bb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditAppends(t *testing.T) {
	log := filepath.Join(t.TempDir(), "audit.log")
	if err := Audit(log, AuditEntry{Module: "subs", Active: false, DryRun: true, Scope: "scope.txt", Snapshot: "snap-1"}); err != nil {
		t.Fatal(err)
	}
	Audit(log, AuditEntry{Module: "nuclei", Active: true, DryRun: false, Scope: "scope.txt", Snapshot: "snap-2"})
	data, _ := os.ReadFile(log)
	lines := strings.Count(string(data), "\n")
	if lines != 2 {
		t.Fatalf("want 2 audit lines, got %d", lines)
	}
	if !strings.Contains(string(data), "nuclei") || !strings.Contains(string(data), "active=true") {
		t.Fatalf("audit content missing fields:\n%s", data)
	}
}
