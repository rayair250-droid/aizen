package main

import (
	"aizen/internal/config"
	"aizen/internal/llm"
)

// flagDeep routes model calls to the configured deep model (heavy/quality tasks).
var flagDeep bool

// llmClient builds an LLM client, switching to the deep model when --deep is set
// and LLM_DEEP_MODEL is configured (e.g. qwen2.5:32b). Otherwise uses the default.
func llmClient(enabled bool) *llm.Client {
	cfg := config.Load()
	if flagDeep && cfg.LLMDeepModel != "" {
		cfg.LLMModel = cfg.LLMDeepModel
	}
	return llm.New(cfg, enabled)
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagDeep, "deep", false,
		"route model calls to the deep model (set it via `aizen engine use-deep <tag>`)")
}
