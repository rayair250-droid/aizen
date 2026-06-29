package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	LLMBaseURL   string
	LLMModel     string
	LLMDeepModel string // optional bigger model used with --deep
	LLMAPIKey    string
	LLMTimeout   string
}

const (
	defaultBaseURL = "http://localhost:11434/v1"
	defaultModel   = "qwen2.5-coder:14b"
	defaultTimeout = "600s"
)

// Path returns the env-file path: $AIZEN_CONFIG, else ~/.config/aizen/env.
func Path() string {
	if p := os.Getenv("AIZEN_CONFIG"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "aizen", "env")
}

// Load builds config from defaults, then the env file, then real env vars (highest precedence).
func Load() *Config {
	c := &Config{LLMBaseURL: defaultBaseURL, LLMModel: defaultModel, LLMTimeout: defaultTimeout}
	loadFile(c, Path())
	applyEnv(c)
	return c
}

func loadFile(c *Config, path string) {
	f, err := os.Open(path)
	if err != nil {
		return // missing file is fine — defaults stand
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		set(c, strings.TrimSpace(k), strings.TrimSpace(v))
	}
}

func applyEnv(c *Config) {
	for _, k := range []string{"LLM_BASE_URL", "LLM_MODEL", "LLM_DEEP_MODEL", "LLM_API_KEY", "LLM_TIMEOUT"} {
		if v := os.Getenv(k); v != "" {
			set(c, k, v)
		}
	}
}

func set(c *Config, k, v string) {
	switch k {
	case "LLM_BASE_URL":
		c.LLMBaseURL = v
	case "LLM_MODEL":
		c.LLMModel = v
	case "LLM_DEEP_MODEL":
		c.LLMDeepModel = v
	case "LLM_API_KEY":
		c.LLMAPIKey = v
	case "LLM_TIMEOUT":
		c.LLMTimeout = v
	}
}
