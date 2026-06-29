package sandbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSnapshotCopies(t *testing.T) {
	src := t.TempDir()
	os.WriteFile(filepath.Join(src, "f.txt"), []byte("hi"), 0o644)
	dst := filepath.Join(t.TempDir(), "snap")
	if err := Snapshot(src, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dst, "f.txt"))
	if err != nil || string(got) != "hi" {
		t.Fatalf("snapshot content = %q err %v", got, err)
	}
}

func TestBwrapArgvIsolates(t *testing.T) {
	argv := BwrapArgv("/snap/toolkit", "/work/run1", []string{"/home/u/.ssh", "/secrets"}, []string{"bash", "hunt.sh"})
	s := strings.Join(argv, " ")
	if argv[0] != "bwrap" {
		t.Fatalf("argv[0] = %s", argv[0])
	}
	// read-only bind of the toolkit, writable bind of the workspace, masked secrets
	if !strings.Contains(s, "--ro-bind /snap/toolkit") {
		t.Fatalf("toolkit not read-only bound: %s", s)
	}
	if !strings.Contains(s, "--bind /work/run1") {
		t.Fatalf("workspace not writable bound: %s", s)
	}
	for _, masked := range []string{"/home/u/.ssh", "/secrets"} {
		if !strings.Contains(s, "--tmpfs "+masked) {
			t.Fatalf("%s not masked: %s", masked, s)
		}
	}
	// the actual command must be present at the end
	if !strings.Contains(s, "bash hunt.sh") {
		t.Fatalf("command missing: %s", s)
	}
}

func TestNetnsArgvAllowlist(t *testing.T) {
	argv := NetnsArgv([]string{"api.acme.com"})
	s := strings.Join(argv, " ")
	if !strings.Contains(s, "unshare") || !strings.Contains(s, "--net") {
		t.Fatalf("netns not requested: %s", s)
	}
}

func TestNetnsArgvEmptyScopeFailsClosed(t *testing.T) {
	if argv := NetnsArgv(nil); argv != nil {
		t.Fatalf("empty host list must return nil argv (fail-closed), got %v", argv)
	}
}
