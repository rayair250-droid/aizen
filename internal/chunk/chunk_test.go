package chunk

import (
	"strings"
	"testing"
)

func TestSplitOverlap(t *testing.T) {
	words := make([]string, 250)
	for i := range words {
		words[i] = "w"
	}
	text := strings.Join(words, " ")
	chunks := Split(text, 100, 20)
	// 250 words, window 100, step 80 -> chunks starting at 0,80,160,240 = 4 chunks
	if len(chunks) != 4 {
		t.Fatalf("got %d chunks, want 4", len(chunks))
	}
	if n := len(strings.Fields(chunks[0])); n != 100 {
		t.Fatalf("first chunk has %d words, want 100", n)
	}
}

func TestSplitShortText(t *testing.T) {
	chunks := Split("just a few words", 100, 20)
	if len(chunks) != 1 {
		t.Fatalf("short text should be one chunk, got %d", len(chunks))
	}
}

func TestSplitEmpty(t *testing.T) {
	if got := Split("   ", 100, 20); len(got) != 0 {
		t.Fatalf("blank text should yield no chunks, got %d", len(got))
	}
}
