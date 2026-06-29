package catalog

type Model struct {
	Name    string // ollama tag
	Role    string
	License string
	Pulled  bool // filled by the command from `ollama list`
}

var models = []Model{
	{Name: "nomic-embed-text", Role: "embeddings (RAG)", License: "Apache-2.0"},
	{Name: "qwen2.5-coder:7b", Role: "fast code/keywords", License: "Apache-2.0"},
	{Name: "qwen2.5-coder:14b", Role: "balanced default", License: "Apache-2.0"},
	{Name: "qwen2.5:32b", Role: "deep batch (--deep)", License: "Apache-2.0"},
	{Name: "qwen3.6-coder", Role: "upgrade: best OSS coder", License: "Apache-2.0"},
	{Name: "gemma4", Role: "upgrade: reasoning+vision (Google)", License: "Gemma Terms (verify)"},
	{Name: "glm4-flash", Role: "alt: agentic 30B MoE", License: "Apache-2.0"},
}

// List returns the curated catalog (copy).
func List() []Model {
	out := make([]Model, len(models))
	copy(out, models)
	return out
}
