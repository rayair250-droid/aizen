package corpus

import (
	"bufio"
	"context"
	"os"
	"path/filepath"
	"strings"

	"aizen/internal/redact"
	"aizen/internal/store"
)

type Card struct {
	Project    string
	Kind       string // decision | fact | rationale | risk
	Text       string
	Provenance string // always "transcript_distilled"
	Trust      string // "low" by default
}

// loadScopes reads scope→keywords from <home>/scopes.conf where home is
// $AIZEN_HOME or the cwd. Each line is `scopename: kw1, kw2, kw3`. Blank lines
// and `#` comments are ignored. A missing file yields an empty map.
func loadScopes() map[string][]string {
	out := map[string][]string{}
	home := os.Getenv("AIZEN_HOME")
	if home == "" {
		home, _ = os.Getwd()
	}
	f, err := os.Open(filepath.Join(home, "scopes.conf"))
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, rest, ok := strings.Cut(line, ":")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			continue
		}
		var kws []string
		for _, kw := range strings.Split(rest, ",") {
			if kw = strings.TrimSpace(strings.ToLower(kw)); kw != "" {
				kws = append(kws, kw)
			}
		}
		if len(kws) > 0 {
			out[name] = kws
		}
	}
	return out
}

// ScopeTag returns the single project a text belongs to. If it matches zero or
// more than one scope (cross-scope leak), it returns ok=false and the text must
// NOT be indexed.
func ScopeTag(text string) (string, bool) {
	low := strings.ToLower(text)
	var matched []string
	for proj, kws := range loadScopes() {
		for _, kw := range kws {
			if strings.Contains(low, kw) {
				matched = append(matched, proj)
				break
			}
		}
	}
	if len(matched) != 1 {
		return "", false // zero (no scope) or >1 (cross-scope) -> reject
	}
	return matched[0], true
}

// Distill turns transcript turns into redacted, scope-tagged cards via the model.
// Raw turns are not retained. Requires a working model (returns error if cl==nil).
func Distill(ctx context.Context, cl Chatter, turns []Turn) ([]Card, error) {
	if cl == nil {
		return nil, errNoModel
	}
	var cards []Card
	for _, seg := range segment(turns) {
		clean, _ := redact.Scrub(seg) // mandatory floor BEFORE the model sees it
		summary, err := cl.Chat(ctx,
			"Extract ONE durable fact or decision from this conversation segment as a single sentence. "+
				"If there is nothing durable, reply exactly NONE.", clean)
		if err != nil {
			return cards, err
		}
		summary = strings.TrimSpace(summary)
		if summary == "" || summary == "NONE" {
			continue
		}
		summary, _ = redact.Scrub(summary) // scrub the model output too
		proj, ok := ScopeTag(summary)
		if !ok {
			continue // no scope or cross-scope -> drop
		}
		cards = append(cards, Card{Project: proj, Kind: "fact", Text: summary, Provenance: "transcript_distilled", Trust: "low"})
	}
	return cards, nil
}

// Chatter is the subset of llm.Client that Distill needs.
type Chatter interface {
	Chat(ctx context.Context, system, user string) (string, error)
}

var errNoModel = errString("corpus distill requires a model (cannot run with --no-model)")

type errString string

func (e errString) Error() string { return string(e) }

// segment groups turns into ~6-turn windows so each card summarises a coherent slice.
func segment(turns []Turn) []string {
	const win = 6
	var segs []string
	for i := 0; i < len(turns); i += win {
		end := i + win
		if end > len(turns) {
			end = len(turns)
		}
		var b strings.Builder
		for _, t := range turns[i:end] {
			b.WriteString(t.Role)
			b.WriteString(": ")
			b.WriteString(t.Text)
			b.WriteString("\n")
		}
		segs = append(segs, b.String())
	}
	return segs
}

// StoreCards indexes cards (only cards, never raw turns) into the project DB.
func StoreCards(db *store.DB, cards []Card) error {
	for i, c := range cards {
		src := "card:" + c.Project + ":" + itoa(i)
		if err := db.Upsert(store.Chunk{Source: src, SourceType: c.Provenance, Trust: c.Trust, Text: c.Text}); err != nil {
			return err
		}
	}
	return nil
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [20]byte
	pos := len(b)
	for i > 0 {
		pos--
		b[pos] = byte('0' + i%10)
		i /= 10
	}
	return string(b[pos:])
}
