package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestChatRoundTrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(chatResp{Choices: []choice{{Message: Message{Role: "assistant", Content: "pong"}}}})
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, Model: "test", Timeout: 5 * time.Second, Enabled: true, HTTP: srv.Client()}
	got, err := c.Chat(context.Background(), "sys", "ping")
	if err != nil {
		t.Fatal(err)
	}
	if got != "pong" {
		t.Fatalf("got %q, want pong", got)
	}
}

func TestChatDisabledReturnsErr(t *testing.T) {
	c := &Client{Enabled: false}
	if _, err := c.Chat(context.Background(), "", "x"); err != ErrModelDisabled {
		t.Fatalf("err = %v, want ErrModelDisabled", err)
	}
}

func TestChatUnreachableIsTypedError(t *testing.T) {
	c := &Client{BaseURL: "http://127.0.0.1:1", Model: "t", Timeout: 200 * time.Millisecond, Enabled: true, HTTP: http.DefaultClient}
	_, err := c.Chat(context.Background(), "", "x")
	if err == nil {
		t.Fatal("want error for unreachable endpoint")
	}
	if !IsUnreachable(err) {
		t.Fatalf("want unreachable-classified error, got %v", err)
	}
}

func TestEmbed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embeddings" {
			t.Errorf("path = %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(embedResp{Embedding: []float64{0.1, 0.2, 0.3}})
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, EmbedModel: "nomic-embed-text", Timeout: 5 * time.Second, Enabled: true, HTTP: srv.Client()}
	v, err := c.Embed(context.Background(), "hello")
	if err != nil {
		t.Fatal(err)
	}
	if len(v) != 3 || v[0] != 0.1 {
		t.Fatalf("vec = %v", v)
	}
}
