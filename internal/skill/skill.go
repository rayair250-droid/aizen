package skill

import (
	"os"
	"path/filepath"
	"strings"
)

type Skill struct {
	Name        string
	Description string
	WhenToUse   string
	Body        string
	Path        string
}

// Parse reads SKILL.md content: optional `---` front-matter (key: value lines) + body.
func Parse(data []byte) (Skill, error) {
	s := Skill{}
	text := string(data)
	if strings.HasPrefix(text, "---") {
		rest := strings.TrimPrefix(text, "---")
		if idx := strings.Index(rest, "---"); idx >= 0 {
			fm := rest[:idx]
			s.Body = strings.TrimSpace(rest[idx+3:])
			for _, line := range strings.Split(fm, "\n") {
				k, v, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				key := strings.TrimSpace(strings.ToLower(k))
				val := strings.TrimSpace(v)
				switch key {
				case "name":
					s.Name = val
				case "description":
					s.Description = val
				case "when_to_use":
					s.WhenToUse = val
				}
			}
			return s, nil
		}
	}
	s.Body = strings.TrimSpace(text)
	return s, nil
}

// Discover loads every <dir>/<name>/SKILL.md. Missing dir -> empty.
func Discover(dir string) []Skill {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Skill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		p := filepath.Join(dir, e.Name(), "SKILL.md")
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		s, err := Parse(data)
		if err != nil {
			continue
		}
		if s.Name == "" {
			s.Name = e.Name()
		}
		s.Path = p
		out = append(out, s)
	}
	return out
}
