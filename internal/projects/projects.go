package projects

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Project struct {
	Name      string
	RepoPath  string // read-only source repo
	IndexPath string // ~/aizen/index/<name>.db
}

// builtin catch-all scopes. Each project gets its own index DB; nothing
// cross-references another's. Users register their own projects with source
// repos via a projects.conf file (see loadConf) rather than editing code.
var builtin = map[string]string{
	"general": "", // catch-all, no single repo
	"science": "", // dedicated knowledge base for science papers/data
	"profile": "", // dedicated knowledge base for profile-related data
}

func arkHome() string {
	if h := os.Getenv("AIZEN_HOME"); h != "" {
		return h
	}
	wd, _ := os.Getwd()
	return wd
}

// loadConf returns the full project registry: built-ins plus any user mappings
// from <AIZEN_HOME>/projects.conf (lines of the form `name = /path`; blank lines
// and `#` comments ignored). User entries may add new names or override paths.
func loadConf() map[string]string {
	reg := make(map[string]string, len(builtin))
	for k, v := range builtin {
		reg[k] = v
	}
	f, err := os.Open(filepath.Join(arkHome(), "projects.conf"))
	if err != nil {
		return reg
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		name := strings.TrimSpace(k)
		if name != "" {
			reg[name] = strings.TrimSpace(v)
		}
	}
	return reg
}

// Resolve returns the Project for name, or an error if unknown.
func Resolve(name string) (*Project, error) {
	reg := loadConf()
	repo, ok := reg[name]
	if !ok {
		return nil, fmt.Errorf("unknown project %q (known: %s)", name, strings.Join(listNames(reg), ", "))
	}
	return &Project{
		Name:      name,
		RepoPath:  repo,
		IndexPath: filepath.Join(arkHome(), "index", name+".db"),
	}, nil
}

// List returns the known project names (built-ins plus configured ones).
func List() []string {
	return listNames(loadConf())
}

func listNames(reg map[string]string) []string {
	out := make([]string, 0, len(reg))
	for k := range reg {
		out = append(out, k)
	}
	return out
}
