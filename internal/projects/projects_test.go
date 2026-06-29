package projects

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveBuiltin(t *testing.T) {
	t.Setenv("AIZEN_HOME", t.TempDir())
	p, err := Resolve("general")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "general" {
		t.Fatalf("name = %q", p.Name)
	}
	if p.IndexPath != filepath.Join(os.Getenv("AIZEN_HOME"), "index", "general.db") {
		t.Fatalf("index path = %q", p.IndexPath)
	}
}

func TestResolveUnknown(t *testing.T) {
	t.Setenv("AIZEN_HOME", t.TempDir())
	if _, err := Resolve("does-not-exist"); err == nil {
		t.Fatal("want error for unknown project")
	}
}

func TestResolveFromConf(t *testing.T) {
	home := t.TempDir()
	t.Setenv("AIZEN_HOME", home)
	conf := "# my projects\nalpha = /srv/alpha\n\nbeta = /srv/beta\n"
	if err := os.WriteFile(filepath.Join(home, "projects.conf"), []byte(conf), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := Resolve("alpha")
	if err != nil {
		t.Fatal(err)
	}
	if p.RepoPath != "/srv/alpha" {
		t.Fatalf("repo path = %q, want /srv/alpha", p.RepoPath)
	}
	// built-ins still resolve alongside configured entries.
	if _, err := Resolve("general"); err != nil {
		t.Fatalf("built-in general should still resolve: %v", err)
	}
}
