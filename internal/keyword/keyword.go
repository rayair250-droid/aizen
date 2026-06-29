package keyword

import (
	"bufio"
	"os"
	"sort"
	"strings"
)

type Map struct {
	m map[string]string
}

// New returns the built-in keyword macros.
func New() *Map {
	return &Map{m: map[string]string{
		"scan":   "scan",
		"save":   "backup aizen-backup.tar.gz",
		"status": "engine list",
	}}
}

// LoadFile merges `name = "cmd"` lines from a keywords file (a [section] header
// line is ignored). User entries override built-ins. Missing file is a no-op.
func (km *Map) LoadFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key := strings.TrimSpace(k)
		val := strings.Trim(strings.TrimSpace(v), `"'`)
		if key != "" && val != "" {
			km.m[key] = val
		}
	}
}

// Resolve returns the command string for a keyword.
func (km *Map) Resolve(name string) (string, bool) {
	v, ok := km.m[name]
	return v, ok
}

// Names returns the sorted keyword names.
func (km *Map) Names() []string {
	out := make([]string, 0, len(km.m))
	for k := range km.m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Suggest returns the closest known keyword by simple edit heuristic (prefix /
// single-char difference), or "" if none is close.
func (km *Map) Suggest(name string) string {
	best, bestScore := "", 1<<30
	for k := range km.m {
		d := editDistance(name, k)
		if d < bestScore {
			best, bestScore = k, d
		}
	}
	if bestScore <= 2 {
		return best
	}
	return ""
}

// Merge adds keyword macros from m (e.g. plugin-contributed). Existing
// user-file entries are NOT overridden — plugins fill gaps, user file wins.
func (km *Map) Merge(m map[string]string) {
	for k, v := range m {
		if _, exists := km.m[k]; !exists {
			km.m[k] = v
		}
	}
}

func editDistance(a, b string) int {
	la, lb := len(a), len(b)
	prev := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		cur := make([]int, lb+1)
		cur[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min3(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[lb]
}

func min3(a, b, c int) int {
	if b < a {
		a = b
	}
	if c < a {
		a = c
	}
	return a
}
