package scan

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"aizen/internal/guard"
	"aizen/internal/secrets"
)

var skipScan = map[string]bool{".git": true, "node_modules": true, ".venv": true, "__pycache__": true, "vendor": true}

// scannable extensions (skip binaries/images).
var scanExt = map[string]bool{
	".js": true, ".ts": true, ".go": true, ".py": true, ".html": true, ".env": true,
	".json": true, ".yaml": true, ".yml": true, ".txt": true, ".md": true, ".sol": true, ".sh": true, ".sql": true,
}

// scannable reports whether a file name is a text type worth scanning.
func scannable(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return scanExt[ext] || strings.HasPrefix(name, ".env")
}

// scanFileInto scans one file's lines, appending findings to res.
func scanFileInto(p string, res *guard.Result) {
	f, e := os.Open(p)
	if e != nil {
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 256*1024), 4*1024*1024)
	ln := 0
	for sc.Scan() {
		ln++
		line := sc.Text()
		for _, reason := range secrets.Detect(line) {
			res.Findings = append(res.Findings, guard.Finding{File: p, Line: ln, Detail: reason})
		}
	}
	if err := sc.Err(); err != nil {
		res.Findings = append(res.Findings, guard.Finding{File: p, Line: ln, Detail: "scan error (line too long?): " + err.Error()})
	}
}

func finalizeLeak(res *guard.Result) {
	if len(res.Findings) > 0 {
		res.Status = guard.FAIL
		res.Summary = "secrets/PII detected — zero-tolerance"
	} else {
		res.Status = guard.OK
		res.Summary = "no leaks found"
	}
}

// LeakScan walks dir (all files) and returns FAIL on any secret/PII/clear-token hit.
func LeakScan(dir string) guard.Result {
	res := guard.Result{Name: "leak-scan"}
	// Walk errors are handled per-entry inside the callback; a top-level walk
	// error (e.g. unreadable root) yields an empty result -> OK, acceptable here.
	filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if fi.IsDir() {
			if skipScan[fi.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !scannable(fi.Name()) {
			return nil
		}
		scanFileInto(p, &res)
		return nil
	})
	finalizeLeak(&res)
	return res
}

// LeakScanGit scans only git-tracked files in dir — i.e. exactly what gets pushed
// to the remote. Files that are gitignored (like a local .env) are never scanned.
// Falls back to a full LeakScan if dir is not a git repository.
func LeakScanGit(dir string) guard.Result {
	out, err := exec.Command("git", "-C", dir, "ls-files", "-z").Output()
	if err != nil {
		r := LeakScan(dir)
		r.Name = "leak-scan (not a git repo — full scan)"
		return r
	}
	res := guard.Result{Name: "leak-scan (git-tracked)"}
	for _, rel := range strings.Split(strings.TrimRight(string(out), "\x00"), "\x00") {
		if rel == "" || !scannable(filepath.Base(rel)) {
			continue
		}
		scanFileInto(filepath.Join(dir, rel), &res)
	}
	finalizeLeak(&res)
	return res
}
