package bbpack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLearnBuildsPack(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "PLAYBOOKS.md"), []byte("# Playbooks\n## IDOR\nsteps"), 0o644)
	os.WriteFile(filepath.Join(root, "QUALITY_GATES.md"), []byte("# Gates\nno raw lead"), 0o644)
	pack := Learn(root)
	for _, must := range []string{"IDOR", "Gates", "no raw lead"} {
		if !strings.Contains(pack, must) {
			t.Fatalf("pack missing %q:\n%s", must, pack)
		}
	}
}
