package session

import (
	"path/filepath"
	"testing"
)

func TestAppendAndEditTruncates(t *testing.T) {
	s := New("test")
	s.Append("user", "first")
	s.Append("assistant", "reply-1")
	s.Append("user", "second")
	s.Append("assistant", "reply-2")
	if len(s.Turns) != 4 {
		t.Fatalf("want 4 turns, got %d", len(s.Turns))
	}
	// Edit turn 0 (the first user message): everything after it is dropped for replay.
	if err := s.EditAt(0, "first-edited"); err != nil {
		t.Fatal(err)
	}
	if len(s.Turns) != 1 {
		t.Fatalf("after editing turn 0, want 1 turn, got %d", len(s.Turns))
	}
	if s.Turns[0].Text != "first-edited" || s.Turns[0].Role != "user" {
		t.Fatalf("edited turn wrong: %+v", s.Turns[0])
	}
}

func TestEditOutOfRange(t *testing.T) {
	s := New("x")
	s.Append("user", "a")
	if err := s.EditAt(5, "z"); err == nil {
		t.Fatal("editing out-of-range index should error")
	}
}

func TestEditNonUserRejected(t *testing.T) {
	s := New("x")
	s.Append("user", "a")
	s.Append("assistant", "b")
	if err := s.EditAt(1, "z"); err == nil {
		t.Fatal("editing an assistant turn should be rejected (only user turns are editable)")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	s := New("sess1")
	s.Append("user", "hello")
	path := filepath.Join(t.TempDir(), "s.json")
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "sess1" || len(got.Turns) != 1 || got.Turns[0].Text != "hello" {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
}
