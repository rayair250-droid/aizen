package catalog

import "testing"

func TestCatalogHasLadderAndEmbed(t *testing.T) {
	names := map[string]bool{}
	for _, m := range List() {
		names[m.Name] = true
	}
	for _, want := range []string{"qwen2.5-coder:7b", "qwen2.5-coder:14b", "nomic-embed-text"} {
		if !names[want] {
			t.Fatalf("catalog missing %q", want)
		}
	}
}

func TestCatalogEntriesComplete(t *testing.T) {
	for _, m := range List() {
		if m.Name == "" || m.Role == "" || m.License == "" {
			t.Fatalf("incomplete catalog entry: %+v", m)
		}
	}
}
