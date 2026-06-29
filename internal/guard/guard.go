package guard

import "fmt"

type Status string

const (
	OK   Status = "OK"
	FAIL Status = "FAIL"
	SKIP Status = "SKIP"
)

type Finding struct {
	File   string
	Line   int
	Detail string
}

type Result struct {
	Name     string
	Status   Status
	Findings []Finding
	Summary  string
}

// Failed reports whether the guard verdict is FAIL.
func (r Result) Failed() bool { return r.Status == FAIL }

// ExitCode is 1 on FAIL, else 0 (OK/SKIP are non-blocking).
func (r Result) ExitCode() int {
	if r.Status == FAIL {
		return 1
	}
	return 0
}

// Print writes a human verdict line + findings to stdout.
func (r Result) Print() {
	fmt.Printf("[%s] %s", r.Status, r.Name)
	if r.Summary != "" {
		fmt.Printf(" — %s", r.Summary)
	}
	fmt.Println()
	for _, f := range r.Findings {
		if f.Line > 0 {
			fmt.Printf("  %s:%d  %s\n", f.File, f.Line, f.Detail)
		} else {
			fmt.Printf("  %s  %s\n", f.File, f.Detail)
		}
	}
}
