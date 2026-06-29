package guard

import "testing"

func TestResultFailed(t *testing.T) {
	r := Result{Name: "leak-scan", Status: FAIL, Findings: []Finding{{File: "a.go", Line: 3, Detail: "secret"}}}
	if !r.Failed() {
		t.Fatal("expected Failed() true for FAIL status")
	}
	ok := Result{Name: "x", Status: OK}
	if ok.Failed() {
		t.Fatal("OK must not be Failed()")
	}
}

func TestExitCode(t *testing.T) {
	if (Result{Status: FAIL}).ExitCode() != 1 {
		t.Fatal("FAIL exit code must be 1")
	}
	if (Result{Status: OK}).ExitCode() != 0 {
		t.Fatal("OK exit code must be 0")
	}
	if (Result{Status: SKIP}).ExitCode() != 0 {
		t.Fatal("SKIP exit code must be 0")
	}
}
