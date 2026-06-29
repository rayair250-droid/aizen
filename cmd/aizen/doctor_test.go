package main

import "testing"

func TestDoctorRunsAllChecks(t *testing.T) {
	res := runDoctor()
	if len(res) == 0 {
		t.Fatal("doctor returned no checks")
	}
	names := map[string]bool{}
	for _, r := range res {
		names[r.name] = true
		switch r.status {
		case "OK", "WARN", "FAIL":
		default:
			t.Fatalf("check %q has invalid status %q", r.name, r.status)
		}
	}
	for _, want := range []string{"ollama", "models", "swap", "workspace"} {
		if !names[want] {
			t.Fatalf("missing expected check %q (have %v)", want, names)
		}
	}
}
