package pack

import "strings"

type Data struct {
	Project  string
	Repo     string
	Tree     []string
	GitLog   []string
	MemLines []string
	Summary  string // model-written, or "" under --no-model
}

// Render produces the markdown knowledge pack. Deterministic; no model needed.
func Render(d Data) string {
	var b strings.Builder
	b.WriteString("# " + d.Project + "\n\n")
	b.WriteString("Repo: `" + d.Repo + "`\n\n")
	if d.Summary != "" {
		b.WriteString("## Summary\n\n" + d.Summary + "\n\n")
	}
	b.WriteString("## Architecture / Tree\n\n")
	for _, t := range d.Tree {
		b.WriteString("- " + t + "\n")
	}
	b.WriteString("\n## Recent changes\n\n")
	for _, g := range d.GitLog {
		b.WriteString("- " + g + "\n")
	}
	b.WriteString("\n## Memory\n\n")
	for _, m := range d.MemLines {
		line := strings.TrimPrefix(strings.TrimSpace(m), "- ")
		b.WriteString("- " + line + "\n")
	}
	return b.String()
}
