package corpus

import (
	"os"
	"path/filepath"
	"testing"
)

// setupScopes writes a scopes.conf with two example scopes and points
// AIZEN_HOME at it, so ScopeTag has keywords to match against.
func setupScopes(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("AIZEN_HOME", home)
	conf := "alpha: alpha, widget\nbeta: beta, gadget\n"
	if err := os.WriteFile(filepath.Join(home, "scopes.conf"), []byte(conf), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScopeTagAssigns(t *testing.T) {
	setupScopes(t)
	c, ok := ScopeTag("the widget counter for project alpha")
	if !ok || c != "alpha" {
		t.Fatalf("got %q ok=%v, want alpha", c, ok)
	}
	c, ok = ScopeTag("the beta gadget proof")
	if !ok || c != "beta" {
		t.Fatalf("got %q ok=%v, want beta", c, ok)
	}
}

func TestCrossLeakRejected(t *testing.T) {
	setupScopes(t)
	// Mentions BOTH scopes -> ambiguous/cross-scope -> rejected.
	if _, ok := ScopeTag("the alpha widget and the beta gadget together"); ok {
		t.Fatal("a card mixing alpha and beta scopes must be rejected")
	}
}

func TestScopeTagUnknown(t *testing.T) {
	setupScopes(t)
	if _, ok := ScopeTag("the weather is nice today"); ok {
		t.Fatal("non-project text should not be tagged")
	}
}
