package bb

import "testing"

func TestClassify(t *testing.T) {
	for _, m := range []string{"subs", "urls", "tech", "takeover"} {
		if IsActive(m) {
			t.Fatalf("%s should be passive", m)
		}
	}
	for _, m := range []string{"nuclei", "xss", "sqli", "dalfox", "crlf", "ferox", "dirscan"} {
		if !IsActive(m) {
			t.Fatalf("%s should be active", m)
		}
	}
}

func TestUnknownModuleIsActive(t *testing.T) {
	// Fail-safe: unknown modules are treated as active (require authorization).
	if !IsActive("mystery-module") {
		t.Fatal("unknown module must default to active (safe side)")
	}
}
