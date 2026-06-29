package bb

import (
	"bufio"
	"os"
	"strings"
)

// ParseScope reads a scope file (one host per line, '#' comments) into a host
// list. Leading "*." wildcards are kept as the bare domain. Fail-closed: a file
// with no real hosts returns an empty slice (callers must refuse active runs).
func ParseScope(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var hosts []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "*.")
		hosts = append(hosts, line)
	}
	return hosts, sc.Err()
}
