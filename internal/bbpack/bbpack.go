package bbpack

import (
	"os"
	"path/filepath"
	"strings"
)

// Learn reads the toolkit's playbooks + quality gates into a single knowledge
// pack string (read-only). Missing files are skipped.
func Learn(toolkit string) string {
	var b strings.Builder
	b.WriteString("# bb-toolkit Knowledge Pack\n\n")
	for _, f := range []string{"PLAYBOOKS.md", "QUALITY_GATES.md", "README.md"} {
		data, err := os.ReadFile(filepath.Join(toolkit, f))
		if err != nil {
			continue
		}
		b.WriteString("## " + f + "\n\n")
		b.Write(data)
		b.WriteString("\n\n")
	}
	return b.String()
}
