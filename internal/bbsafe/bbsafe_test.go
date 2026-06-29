package bbsafe

import (
	"os"
	"path/filepath"
	"testing"

	"aizen/internal/guard"
)

func writeToolkit(t *testing.T, profile string) string {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "lib"), 0o755)
	os.WriteFile(filepath.Join(root, "lib", "common.sh"), []byte("BB_RATE_PROFILE=\""+profile+"\"\n"), 0o644)
	os.WriteFile(filepath.Join(root, "lib", "scope_filter.py"), []byte("# filter\n"), 0o644)
	os.WriteFile(filepath.Join(root, "QUALITY_GATES.md"), []byte("# gates\n"), 0o644)
	return root
}

func TestSafeCheckOK(t *testing.T) {
	root := writeToolkit(t, "safe")
	if r := Check(root); r.Status != guard.OK {
		t.Fatalf("intact toolkit should be OK, got %s %+v", r.Status, r.Findings)
	}
}

func TestSafeCheckWeakenedProfile(t *testing.T) {
	root := writeToolkit(t, "fast")
	if r := Check(root); r.Status != guard.FAIL {
		t.Fatalf("non-safe default profile should FAIL, got %s", r.Status)
	}
}

func TestSafeCheckMissingScopeFilter(t *testing.T) {
	root := writeToolkit(t, "safe")
	os.Remove(filepath.Join(root, "lib", "scope_filter.py"))
	if r := Check(root); r.Status != guard.FAIL {
		t.Fatalf("missing scope_filter must FAIL, got %s", r.Status)
	}
}

func TestSafeCheckCommentSafeIsFalseNegative(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "lib"), 0o755)
	os.WriteFile(filepath.Join(root, "lib", "common.sh"), []byte("BB_RATE_PROFILE=fast # safe default removed\n"), 0o644)
	os.WriteFile(filepath.Join(root, "lib", "scope_filter.py"), []byte("# filter\n"), 0o644)
	os.WriteFile(filepath.Join(root, "QUALITY_GATES.md"), []byte("# gates\n"), 0o644)
	if r := Check(root); r.Status != guard.FAIL {
		t.Fatalf("fast profile with trailing 'safe' comment must FAIL, got %s", r.Status)
	}
}

func TestSafeCheckSafeguardProfileIsFalseNegative(t *testing.T) {
	root := writeToolkit(t, "safeguard")
	if r := Check(root); r.Status != guard.FAIL {
		t.Fatalf("profile 'safeguard' must FAIL (only exact 'safe' allowed), got %s", r.Status)
	}
}
