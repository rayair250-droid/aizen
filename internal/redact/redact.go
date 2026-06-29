package redact

import "regexp"

type rule struct {
	name string
	re   *regexp.Regexp
}

var rules = []rule{
	{"PRIVATE_KEY", regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`)},
	{"AWS_KEY", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{"BEARER", regexp.MustCompile(`(?i)bearer\s+[A-Za-z0-9._\-]{12,}`)},
	{"API_KEY", regexp.MustCompile(`(?i)\b(sk|pk|ghp|gho|xox[baprs])[-_][A-Za-z0-9]{10,}`)},
	{"PASSWORD", regexp.MustCompile(`(?i)(password|passwd|pwd|mdp|secret)\s*[:=]\s*["']?[^\s"']{6,}["']?`)},
	{"EMAIL", regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)},
	{"PRIVKEY_HEX", regexp.MustCompile(`\b0x[a-fA-F0-9]{64}\b`)},
}

// Scrub replaces secrets/PII with [REDACTED:NAME] markers; returns cleaned text
// and redaction count. Pure regex: always available, never errors.
func Scrub(text string) (string, int) {
	count := 0
	out := text
	for _, r := range rules {
		out = r.re.ReplaceAllStringFunc(out, func(string) string {
			count++
			return "[REDACTED:" + r.name + "]"
		})
	}
	return out, count
}
