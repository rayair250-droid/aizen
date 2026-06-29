package aitell

import (
	"regexp"
	"strings"
)

type Tell struct {
	Name  string
	Count int
}

type Result struct {
	Score int
	Tells []Tell
}

var patterns = []struct {
	name string
	re   *regexp.Regexp
}{
	{"em-dash", regexp.MustCompile(`—`)},
	{"hedging-opener", regexp.MustCompile(`(?i)\b(furthermore|moreover|additionally|it is important to note|it's worth noting)\b`)},
	{"delve/nuance", regexp.MustCompile(`(?i)\b(delve|nuance|nuanced|intricate|realm|tapestry|landscape)\b`)},
	{"boilerplate-polite", regexp.MustCompile(`(?i)\b(i would be happy to|feel free to|i hope this helps|certainly|of course)\b`)},
	{"tricolon", regexp.MustCompile(`\b\w+,\s+\w+,\s+and\s+\w+\b`)},
}

// Score counts stylistic AI-writing tells. Higher = more "AI-sounding". Deterministic.
func Score(text string) Result {
	r := Result{}
	for _, p := range patterns {
		n := len(p.re.FindAllString(text, -1))
		if n > 0 {
			r.Tells = append(r.Tells, Tell{Name: p.name, Count: n})
			r.Score += n
		}
	}
	// length penalty: very long single paragraphs read as AI.
	if words := len(strings.Fields(text)); words > 120 {
		r.Score++
		r.Tells = append(r.Tells, Tell{Name: "long-paragraph", Count: 1})
	}
	return r
}
