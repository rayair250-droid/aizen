package plugin

import (
	"os"
	"path/filepath"
	"strings"
)

type Plugin struct {
	Name        string
	Description string
	Keywords    map[string]string
	Enabled     bool
	Dir         string
}

// Parse reads a plugin.toml-style manifest: top-level `key = "value"` lines and
// a `[keywords]` section of `name = "cmd"` lines. No TOML dependency.
func Parse(data []byte) Plugin {
	p := Plugin{Keywords: map[string]string{}, Enabled: true}
	section := ""
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.Trim(line, "[]"))
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.Trim(strings.TrimSpace(v), `"'`)
		switch section {
		case "keywords":
			if key != "" && val != "" {
				p.Keywords[key] = val
			}
		default:
			switch strings.ToLower(key) {
			case "name":
				p.Name = val
			case "description":
				p.Description = val
			}
		}
	}
	return p
}

// Discover loads plugins from each root dir. A `.disabled` file marks one off.
func Discover(roots []string) []Plugin {
	var out []Plugin
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			dir := filepath.Join(root, e.Name())
			data, err := os.ReadFile(filepath.Join(dir, "plugin.toml"))
			if err != nil {
				continue
			}
			p := Parse(data)
			if p.Name == "" {
				p.Name = e.Name()
			}
			p.Dir = dir
			if _, err := os.Stat(filepath.Join(dir, ".disabled")); err == nil {
				p.Enabled = false
			}
			out = append(out, p)
		}
	}
	return out
}

// SetEnabled toggles a plugin by writing/removing its `.disabled` marker.
func SetEnabled(dir string, enabled bool) error {
	marker := filepath.Join(dir, ".disabled")
	if enabled {
		err := os.Remove(marker)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.WriteFile(marker, nil, 0o644)
}
