package memsync

import (
	"os"
	"regexp"
	"strings"
)

type Issue struct {
	Line int
	Path string
}

// pathRe matches absolute or ./-relative file paths with an extension.
var pathRe = regexp.MustCompile(`(/[\w.\-/]+|\b\.?/[\w.\-/]+)\.\w{1,6}\b`)

// Stale returns referenced file paths (one issue per line) that do not exist on disk.
func Stale(lines []string) []Issue {
	var out []Issue
	for i, l := range lines {
		for _, loc := range pathRe.FindAllStringIndex(l, -1) {
			m := l[loc[0]:loc[1]]
			// Skip matches that are part of a URL (contain :// or are
			// the authority/path component immediately after ://).
			if strings.Contains(m, "://") {
				continue
			}
			if loc[0] > 0 && l[loc[0]-1] == ':' {
				continue
			}
			if _, err := os.Stat(m); os.IsNotExist(err) {
				out = append(out, Issue{Line: i + 1, Path: m})
			}
		}
	}
	return out
}
