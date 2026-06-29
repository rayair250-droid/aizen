package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"aizen/internal/config"
)

var ErrModelDisabled = errors.New("model layer disabled (--no-model)")

type unreachableErr struct{ err error }

func (e *unreachableErr) Error() string { return "llm endpoint unreachable: " + e.err.Error() }
func (e *unreachableErr) Unwrap() error { return e.err }

// IsUnreachable reports whether the endpoint could not be reached (so callers can degrade silently).
func IsUnreachable(err error) bool {
	var u *unreachableErr
	return errors.As(err, &u)
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type choice struct {
	Message Message `json:"message"`
}

type chatResp struct {
	Choices []choice `json:"choices"`
}

type chatReq struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
}

type Client struct {
	BaseURL    string
	Model      string
	EmbedModel string
	APIKey     string
	Timeout    time.Duration
	Enabled    bool
	HTTP       *http.Client
}

func (c *Client) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: c.Timeout}
}

// Chat sends a system+user prompt and returns the assistant text.
func (c *Client) Chat(ctx context.Context, system, user string) (string, error) {
	if !c.Enabled {
		return "", ErrModelDisabled
	}
	msgs := []Message{}
	if system != "" {
		msgs = append(msgs, Message{Role: "system", Content: system})
	}
	msgs = append(msgs, Message{Role: "user", Content: user})

	body, _ := json.Marshal(chatReq{Model: c.Model, Messages: msgs, Stream: false})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return "", &unreachableErr{err}
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusGatewayTimeout {
		return "", &unreachableErr{fmt.Errorf("http %d (model not ready)", resp.StatusCode)}
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("llm http %d", resp.StatusCode)
	}
	var out chatResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", errors.New("llm: empty choices")
	}
	return out.Choices[0].Message.Content, nil
}

type embedReq struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type embedResp struct {
	Embedding []float64 `json:"embedding"`
}

func (c *Client) hostRoot() string {
	return strings.TrimSuffix(c.BaseURL, "/v1")
}

// Embed returns the embedding vector for text via ollama's /api/embeddings.
func (c *Client) Embed(ctx context.Context, text string) ([]float64, error) {
	if !c.Enabled {
		return nil, ErrModelDisabled
	}
	body, _ := json.Marshal(embedReq{Model: c.EmbedModel, Prompt: text})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.hostRoot()+"/api/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, &unreachableErr{err}
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusServiceUnavailable || resp.StatusCode == http.StatusGatewayTimeout {
		return nil, &unreachableErr{fmt.Errorf("http %d (model not ready)", resp.StatusCode)}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embed http %d", resp.StatusCode)
	}
	var out embedResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return out.Embedding, nil
}

// New builds a Client from config. enabled=false (from --no-model) disables all model calls.
func New(cfg *config.Config, enabled bool) *Client {
	d, err := time.ParseDuration(cfg.LLMTimeout)
	if err != nil {
		d = 600 * time.Second
	}
	return &Client{
		BaseURL:    strings.TrimRight(cfg.LLMBaseURL, "/"),
		Model:      cfg.LLMModel,
		EmbedModel: "nomic-embed-text",
		APIKey:     cfg.LLMAPIKey,
		Timeout:    d,
		Enabled:    enabled,
	}
}
