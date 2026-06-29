package corpus

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"aizen/internal/store"
)

// mockChatter records what text it receives; always returns NONE so nothing gets stored
// unless raw text leaks through.
type mockChatter struct {
	received []string
}

func (m *mockChatter) Chat(_ context.Context, system, user string) (string, error) {
	m.received = append(m.received, user)
	return "NONE", nil
}

// TestNoRawTurnTextInStore verifies invariant 1: Turn.Text (containing raw PII)
// is redacted before the model sees it, and no raw text ever reaches the store.
func TestNoRawTurnTextInStore(t *testing.T) {
	setupScopes(t)
	secretEmail := "user@example.com"
	secretToken := "Bearer sk-secrettoken12345678"

	turns := []Turn{
		{Role: "user", Text: "send to " + secretEmail + " the token " + secretToken},
		{Role: "assistant", Text: "Ok, I'll contact them."},
	}

	// Override mock to return something that would be stored if it were unredacted
	mc := &mockChatter{}
	realChat := mc.Chat
	_ = realChat

	// Use a chatter that returns a "fact" so we can verify the stored card is clean
	factChatter := &returnsFactChatter{fact: "the user mentioned contacting someone"}

	db, _ := store.Open(filepath.Join(t.TempDir(), "adv.db"))
	defer db.Close()

	cards, err := Distill(context.Background(), factChatter, turns)
	if err != nil {
		t.Fatal(err)
	}

	// Check 1: what did the model receive? Must be redacted.
	for _, received := range factChatter.received {
		if strings.Contains(received, secretEmail) {
			t.Fatalf("CRITICAL: raw email reached model input: %q", received)
		}
		if strings.Contains(received, "sk-secrettoken") {
			t.Fatalf("CRITICAL: raw token reached model input: %q", received)
		}
	}

	// Check 2: what would be stored? Cards must not contain raw PII.
	for _, c := range cards {
		if strings.Contains(c.Text, secretEmail) {
			t.Fatalf("CRITICAL: email in stored card: %q", c.Text)
		}
		if strings.Contains(c.Text, "sk-secrettoken") {
			t.Fatalf("CRITICAL: token in stored card: %q", c.Text)
		}
		// Verify it's not raw turn text at all
		if strings.Contains(c.Text, "user@example.com") {
			t.Fatalf("CRITICAL: raw Turn.Text leaked into card: %q", c.Text)
		}
	}

	// Check 3: actually store and verify DB
	if err := StoreCards(db, cards); err != nil {
		t.Fatal(err)
	}
	all, _ := db.All()
	for _, ch := range all {
		if strings.Contains(ch.Text, secretEmail) {
			t.Fatalf("CRITICAL: email in DB chunk: %q", ch.Text)
		}
		if strings.Contains(ch.Text, "sk-secrettoken") {
			t.Fatalf("CRITICAL: token in DB chunk: %q", ch.Text)
		}
	}
}

type returnsFactChatter struct {
	received []string
	fact     string
}

func (r *returnsFactChatter) Chat(_ context.Context, system, user string) (string, error) {
	r.received = append(r.received, user)
	// Return a fact tagged to the alpha scope (so ScopeTag accepts it)
	return "The widget counter was discussed for project alpha.", nil
}

// TestCrossLeakRejectedAdversarial: a card mixing both scopes must never be stored.
func TestCrossLeakRejectedAdversarial(t *testing.T) {
	setupScopes(t)
	db, _ := store.Open(filepath.Join(t.TempDir(), "cross.db"))
	defer db.Close()

	crossChatter := &crossScopeChatter{}
	turns := []Turn{
		{Role: "user", Text: "discuss both the alpha widget and the beta gadget"},
		{Role: "assistant", Text: "Sure."},
	}

	cards, err := Distill(context.Background(), crossChatter, turns)
	if err != nil {
		t.Fatal(err)
	}

	// No card mixing both scopes should be in output
	for _, c := range cards {
		proj1 := strings.Contains(strings.ToLower(c.Text), "alpha") || strings.Contains(strings.ToLower(c.Text), "widget")
		proj2 := strings.Contains(strings.ToLower(c.Text), "beta") || strings.Contains(strings.ToLower(c.Text), "gadget")
		if proj1 && proj2 {
			t.Fatalf("CRITICAL: cross-scope card reached output: project=%q text=%q", c.Project, c.Text)
		}
	}

	if err := StoreCards(db, cards); err != nil {
		t.Fatal(err)
	}
	all, _ := db.All()
	for _, ch := range all {
		proj1 := strings.Contains(strings.ToLower(ch.Text), "alpha") || strings.Contains(strings.ToLower(ch.Text), "widget")
		proj2 := strings.Contains(strings.ToLower(ch.Text), "beta") || strings.Contains(strings.ToLower(ch.Text), "gadget")
		if proj1 && proj2 {
			t.Fatalf("CRITICAL: cross-scope text in DB: %q", ch.Text)
		}
	}
}

type crossScopeChatter struct{}

func (c *crossScopeChatter) Chat(_ context.Context, system, user string) (string, error) {
	// Simulate model output mixing both project scopes
	return "The alpha widget and the beta gadget were both discussed.", nil
}
