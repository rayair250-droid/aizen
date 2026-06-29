package main

import "testing"

func TestBBRunRejectsPathInjection(t *testing.T) {
	for _, bad := range []string{"X/../../../", "../etc", "a/b", "x..y", ".."} {
		if validModule.MatchString(bad) {
			t.Fatalf("module name %q must be rejected by validModule", bad)
		}
	}
	for _, ok := range []string{"subs", "nuclei", "xss", "ferox-2", "tech_v2"} {
		if !validModule.MatchString(ok) {
			t.Fatalf("valid module %q wrongly rejected", ok)
		}
	}
}
