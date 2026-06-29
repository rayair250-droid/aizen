package scan

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"aizen/internal/guard"
)

func TestLeakScanGitTrackedOnly(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		if err := exec.Command("git", append([]string{"-C", dir}, args...)...).Run(); err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
	}
	git("init")
	git("config", "user.email", "t@example.com")
	git("config", "user.name", "t")

	// gitignored file holding a real secret — must NOT be scanned (never pushed).
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(".env\n"), 0o644)
	os.WriteFile(filepath.Join(dir, ".env"), []byte("password=x8Kf9wP2mQ7vL4nR3sT6uW\n"), 0o644)
	// a clean tracked file
	os.WriteFile(filepath.Join(dir, "ok.go"), []byte("package x\n"), 0o644)
	git("add", ".gitignore", "ok.go")
	git("commit", "-m", "init")

	if r := LeakScanGit(dir); r.Status != guard.OK {
		t.Fatalf("gitignored .env secret must NOT be flagged, got %s %+v", r.Status, r.Findings)
	}

	// add a TRACKED file with a secret — must FAIL.
	os.WriteFile(filepath.Join(dir, "leak.py"), []byte("password=x8Kf9wP2mQ7vL4nR3sT6uW\n"), 0o644)
	git("add", "leak.py")
	if r := LeakScanGit(dir); r.Status != guard.FAIL {
		t.Fatalf("tracked secret must FAIL, got %s", r.Status)
	}
}

func TestLeakScanGitFallbackNonRepo(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "x.js"), []byte("ok\n"), 0o644)
	r := LeakScanGit(dir)
	if r.Status != guard.OK {
		t.Fatalf("non-repo clean dir should be OK via fallback, got %s", r.Status)
	}
}
