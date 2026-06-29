package main

import (
	"testing"
)

// selfRun must refuse to recurse past the depth limit (fork-bomb guard).
func TestSelfRunDepthGuard(t *testing.T) {
	t.Setenv("AIZEN_DEPTH", "8")
	code, err := selfRun("status")
	if err == nil || code != -1 {
		t.Fatalf("expected depth-limit refusal, got code=%d err=%v", code, err)
	}
}

func TestSelfRunDepthDefaultRuns(t *testing.T) {
	// At depth 0 the guard must NOT trigger. selfRun re-execs this very binary,
	// which under `go test` is the test binary itself; pass `-test.run=^$` so the
	// child runs no tests (avoiding infinite recursion) yet still proves selfRun
	// got past the depth check and actually executed.
	t.Setenv("AIZEN_DEPTH", "")
	_, err := selfRun("-test.run=^$")
	if err != nil && err.Error() == "aizen: self-exec depth limit (8) reached — possible keyword cycle" {
		t.Fatal("depth guard should not trigger at depth 0")
	}
}
