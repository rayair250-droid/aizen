package plugin

import (
	"os"
	"path/filepath"
	"testing"
)

const manifest = `name = "bbpack"
description = "bug-bounty shortcuts"
[keywords]
recon = "bb plan recon"
hunt = "bb run subs --scope scope.txt"
`

func TestParse(t *testing.T) {
	p := Parse([]byte(manifest))
	if p.Name != "bbpack" {
		t.Fatalf("name = %q", p.Name)
	}
	if p.Keywords["recon"] != "bb plan recon" || p.Keywords["hunt"] == "" {
		t.Fatalf("keywords = %v", p.Keywords)
	}
}

func TestDiscoverAndDisable(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "bbpack"), 0o755)
	os.WriteFile(filepath.Join(root, "bbpack", "plugin.toml"), []byte(manifest), 0o644)

	ps := Discover([]string{root})
	if len(ps) != 1 || !ps[0].Enabled {
		t.Fatalf("expected 1 enabled plugin, got %+v", ps)
	}
	// disable then re-discover
	os.WriteFile(filepath.Join(root, "bbpack", ".disabled"), nil, 0o644)
	ps = Discover([]string{root})
	if len(ps) != 1 || ps[0].Enabled {
		t.Fatalf("plugin should be disabled, got %+v", ps)
	}
}
