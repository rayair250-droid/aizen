package pack

import (
	"strings"
	"testing"
)

func TestRenderContainsSections(t *testing.T) {
	data := Data{
		Project:  "example",
		Repo:     "/repo",
		Tree:     []string{"main.go", "README.md"},
		GitLog:   []string{"abc init"},
		MemLines: []string{"- keep secrets out of the repo"},
		Summary:  "Example is a demo project.",
	}
	out := Render(data)
	for _, must := range []string{"# example", "## Architecture / Tree", "main.go", "## Recent changes", "abc init", "## Memory", "keep secrets out of the repo", "Example is a demo project"} {
		if !strings.Contains(out, must) {
			t.Fatalf("rendered pack missing %q\n---\n%s", must, out)
		}
	}
}
