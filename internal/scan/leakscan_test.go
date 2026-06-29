package scan

import (
	"os"
	"path/filepath"
	"testing"

	"aizen/internal/guard"
)

func TestLeakScanFindsSecret(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "config.js"), []byte("const apiKey = \"x8Kf9wP2mQ7vL4nR3sT6uW\"\nconst ok = 1\n"), 0o644)
	r := LeakScan(dir)
	if r.Status != guard.FAIL {
		t.Fatalf("status = %s, want FAIL", r.Status)
	}
	if len(r.Findings) == 0 || r.Findings[0].Line != 1 {
		t.Fatalf("expected finding on line 1, got %+v", r.Findings)
	}
}

func TestLeakScanCleanRepo(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "ok.go"), []byte("package main\nfunc main(){}\n"), 0o644)
	if r := LeakScan(dir); r.Status != guard.OK {
		t.Fatalf("clean repo should be OK, got %s %+v", r.Status, r.Findings)
	}
}

func TestLeakScanSecretInHTML(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "page.html"), []byte("<script>const t = \"ghp_abcdefghijklmnopqrstuvwxyz0123\";</script>\n"), 0o644)
	if r := LeakScan(dir); r.Status != guard.FAIL {
		t.Fatalf("embedded token should FAIL, got %s", r.Status)
	}
}

func TestLeakScanEnvVariants(t *testing.T) {
	for _, name := range []string{".env.local", ".env.production", ".env.staging"} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, name), []byte("password=x8Kf9wP2mQ7vL4nR3sT6uW\n"), 0o644)
		r := LeakScan(dir)
		if r.Status != guard.FAIL {
			t.Errorf("%s with secret: got %s, want FAIL", name, r.Status)
		}
	}
}
