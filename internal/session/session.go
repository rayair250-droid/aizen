package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Turn struct {
	Role string `json:"role"` // user | assistant
	Text string `json:"text"`
}

type Session struct {
	ID    string `json:"id"`
	Turns []Turn `json:"turns"`
}

// New creates an empty session.
func New(id string) *Session { return &Session{ID: id} }

// Append adds a turn.
func (s *Session) Append(role, text string) {
	s.Turns = append(s.Turns, Turn{Role: role, Text: text})
}

// EditAt replaces user turn i's text and TRUNCATES all turns after it (they must
// be recomputed by the caller via replay). Only user turns are editable.
func (s *Session) EditAt(i int, text string) error {
	if i < 0 || i >= len(s.Turns) {
		return fmt.Errorf("turn %d out of range (have %d)", i, len(s.Turns))
	}
	if s.Turns[i].Role != "user" {
		return fmt.Errorf("turn %d is a %s turn; only user turns are editable", i, s.Turns[i].Role)
	}
	s.Turns[i].Text = text
	s.Turns = s.Turns[:i+1]
	return nil
}

// LastUserIndex returns the index of the most recent user turn, or -1.
func (s *Session) LastUserIndex() int {
	for i := len(s.Turns) - 1; i >= 0; i-- {
		if s.Turns[i].Role == "user" {
			return i
		}
	}
	return -1
}

// Save writes the session as JSON (creating parent dirs).
func (s *Session) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// Load reads a session JSON file.
func Load(path string) (*Session, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Session
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}
