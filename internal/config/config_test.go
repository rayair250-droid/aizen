package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaults(t *testing.T) {
	t.Setenv("AIZEN_CONFIG", filepath.Join(t.TempDir(), "noexist"))
	clearLLMEnv(t)
	c := Load()
	if c.LLMBaseURL != "http://localhost:11434/v1" {
		t.Fatalf("baseURL = %q, want ollama default", c.LLMBaseURL)
	}
	if c.LLMModel != "qwen2.5-coder:14b" {
		t.Fatalf("model = %q, want qwen default", c.LLMModel)
	}
}

func TestEnvFileThenRealEnvWins(t *testing.T) {
	dir := t.TempDir()
	envFile := filepath.Join(dir, "env")
	os.WriteFile(envFile, []byte("LLM_MODEL=from-file\nLLM_BASE_URL=http://file:1/v1\n"), 0o600)
	t.Setenv("AIZEN_CONFIG", envFile)
	clearLLMEnv(t)
	if got := Load().LLMModel; got != "from-file" {
		t.Fatalf("model = %q, want from-file", got)
	}
	t.Setenv("LLM_MODEL", "from-env")
	if got := Load().LLMModel; got != "from-env" {
		t.Fatalf("real env must win, got %q", got)
	}
}

func clearLLMEnv(t *testing.T) {
	for _, k := range []string{"LLM_BASE_URL", "LLM_MODEL", "LLM_API_KEY", "LLM_TIMEOUT"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
}
