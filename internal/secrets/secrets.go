// Package secrets is a high-PRECISION secret detector for leak-scan: it flags
// only lines that likely contain a real secret VALUE, unlike redact.Scrub (which
// is high-RECALL and used for corpus redaction). It skips env-var references,
// placeholders, and low-entropy/test values to avoid drowning real leaks in noise.
package secrets

import (
	"math"
	"regexp"
	"strings"
)

// strong patterns are real secrets whenever they match (high confidence).
var strong = []struct {
	name string
	re   *regexp.Regexp
}{
	{"PRIVATE_KEY", regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"AWS_KEY", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{"GITHUB_TOKEN", regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`)},
	{"SLACK_TOKEN", regexp.MustCompile(`xox[baprs]-[A-Za-z0-9-]{10,}`)},
	{"OPENAI_KEY", regexp.MustCompile(`\bsk-[A-Za-z0-9]{20,}`)},
	{"DB_URL_CREDS", regexp.MustCompile(`(?i)(postgres|postgresql|mysql|mongodb)://[^\s"':/]+:[^\s"'@/]+@`)},
	{"URL_TOKEN", regexp.MustCompile(`(?i)https?://[^\s"']*[?&](token|key|secret|api[_-]?key|access[_-]?token)=[^\s"'&]+`)},
}

// reference markers: the line READS a secret from env/config or is a placeholder,
// so it does not itself contain a leaked value.
var reference = regexp.MustCompile(`(?i)(os\.environ|os\.getenv|getenv\(|process\.env|environ\[|\$\{|\$\(|<[a-z_]+>|example|changeme|change-me|placeholder|your[-_]|xxx+|dummy|fake|sample|redacted|\.\.\.|getenv|settings\.|config\.|field\(|basesettings)`)

// assign matches a secret-ish key set to a literal value (quoted or bare, as in
// a .env file). The key may be part of a larger identifier (SECRET_KEY, DB_PASSWORD,
// AUTH_TOKEN). Value must be 16+ chars; entropy is checked by the caller.
var assign = regexp.MustCompile(`(?i)\b[\w.]*(password|passwd|pwd|secret|token|apikey|access[_-]?key|private[_-]?key|client[_-]?secret|auth)[\w]*\s*[:=]\s*["']?([^\s"'#]{16,})["']?`)

// shannon returns the Shannon entropy (bits/char) of s.
func shannon(s string) float64 {
	if s == "" {
		return 0
	}
	freq := map[rune]float64{}
	for _, r := range s {
		freq[r]++
	}
	n := float64(len([]rune(s)))
	var h float64
	for _, c := range freq {
		p := c / n
		h -= p * math.Log2(p)
	}
	return h
}

// Detect returns the reasons a line LIKELY holds a real secret value. Empty slice
// means clean. Skips env-var references, placeholders, and low-entropy literals.
func Detect(line string) []string {
	var reasons []string
	for _, s := range strong {
		if s.re.MatchString(line) {
			reasons = append(reasons, s.name)
		}
	}
	if m := assign.FindStringSubmatch(line); m != nil && !reference.MatchString(line) {
		val := m[2]
		if len(val) >= 16 && shannon(val) >= 3.5 {
			reasons = append(reasons, "SECRET_LITERAL:"+strings.ToLower(m[1]))
		}
	}
	return dedup(reasons)
}

func dedup(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
