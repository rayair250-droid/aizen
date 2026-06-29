package corpus

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
)

type Turn struct {
	Role string
	Text string
}

type rawLine struct {
	Type    string `json:"type"`
	Message struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type contentPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ParseJSONL reads a Claude Code transcript and returns user/assistant text turns.
// Tool calls, tool results, and system/reminder lines are dropped.
func ParseJSONL(path string) ([]Turn, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var turns []Turn
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024) // transcripts have big lines
	for sc.Scan() {
		var rl rawLine
		if err := json.Unmarshal(sc.Bytes(), &rl); err != nil {
			continue // skip malformed lines
		}
		if rl.Type != "user" && rl.Type != "assistant" {
			continue
		}
		text := extractText(rl.Message.Content)
		if strings.TrimSpace(text) == "" {
			continue
		}
		turns = append(turns, Turn{Role: rl.Message.Role, Text: text})
	}
	return turns, sc.Err()
}

// extractText handles both string content and array-of-parts content.
func extractText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	// string form
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	// array-of-parts form
	var parts []contentPart
	if json.Unmarshal(raw, &parts) == nil {
		var b strings.Builder
		for _, p := range parts {
			if p.Type == "text" {
				b.WriteString(p.Text)
				b.WriteString(" ")
			}
		}
		return strings.TrimSpace(b.String())
	}
	return ""
}
