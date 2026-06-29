package redact

import (
	"strings"
	"testing"
)

func TestScrubsSecrets(t *testing.T) {
	cases := []struct{ name, in, gone string }{
		{"email", "contact user@example.com please", "user@example.com"},
		{"aws", "key AKIAIOSFODNN7EXAMPLE here", "AKIAIOSFODNN7EXAMPLE"},
		{"bearer", "Authorization: Bearer sk-abc123DEF456ghi789", "sk-abc123DEF456ghi789"},
		{"privkey", "-----BEGIN PRIVATE KEY-----\nMIIabc\n-----END PRIVATE KEY-----", "MIIabc"},
		{"password", `password="hunter2supersecret"`, "hunter2supersecret"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, n := Scrub(c.in)
			if strings.Contains(out, c.gone) {
				t.Fatalf("secret survived: %q -> %q", c.in, out)
			}
			if n == 0 || !strings.Contains(out, "[REDACTED") {
				t.Fatalf("expected redaction marker, got %q (n=%d)", out, n)
			}
		})
	}
}

func TestKeepsCleanText(t *testing.T) {
	in := "the quick brown fox jumps over the lazy dog"
	if out, n := Scrub(in); out != in || n != 0 {
		t.Fatalf("clean text altered: %q n=%d", out, n)
	}
}
