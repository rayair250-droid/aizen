package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"aizen/internal/llm"
	"aizen/internal/projects"
	"aizen/internal/rag"
	"aizen/internal/store"
	"github.com/spf13/cobra"
)

var askProject string

var askCmd = &cobra.Command{
	Use:   "ask <question>",
	Short: "Ask the local model; with --project, retrieve from that project's index",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		question := strings.Join(args, " ")
		c := llmClient(modelEnabled())

		if askProject == "" {
			return askTrivial(c, question) // M1 behaviour
		}
		return askWithRAG(c, question)
	},
}

func askTrivial(c *llm.Client, question string) error {
	ans, err := c.Chat(context.Background(), "You are a concise local assistant.", question)
	if errors.Is(err, llm.ErrModelDisabled) {
		fmt.Println("[--no-model] no answer generated; use --project for retrieval snippets.")
		return nil
	}
	if err != nil && llm.IsUnreachable(err) {
		return fmt.Errorf("local model endpoint unreachable — run `aizen engine setup`: %w", err)
	}
	if err != nil {
		return err
	}
	fmt.Println(ans)
	return nil
}

func askWithRAG(c *llm.Client, question string) error {
	proj, err := projects.Resolve(askProject)
	if err != nil {
		return err
	}
	db, err := store.Open(proj.IndexPath)
	if err != nil {
		return err
	}
	defer db.Close()

	// Ingest on demand: cheap upsert (dedupes on source). Embeds when model is on.
	var emb rag.Embedder
	if modelEnabled() {
		emb = c
	}
	if proj.RepoPath != "" {
		if _, err := rag.Ingest(context.Background(), db, emb, "repo", proj.RepoPath); err != nil {
			return err
		}
	}

	// 5 chunks (not 8): on CPU, a smaller context markedly speeds model generation;
	// retrieval is fast, so the model's prompt size is the real bottleneck.
	hits, err := rag.Recall(context.Background(), db, emb, question, 5)
	if err != nil {
		return err
	}
	if len(hits) == 0 {
		fmt.Println("no relevant context found in index for", proj.Name)
		return nil
	}

	if !modelEnabled() {
		fmt.Printf("[--no-model] top snippets for %q (project %s):\n\n", question, proj.Name)
		for _, h := range hits {
			fmt.Printf("• [%s | %s] %s\n", h.Source, h.Trust, snippet(h.Text))
		}
		return nil
	}

	var ctxBuf strings.Builder
	for _, h := range hits {
		ctxBuf.WriteString("[" + h.Source + " | " + h.SourceType + "/" + h.Trust + "]\n" + h.Text + "\n\n")
	}
	sys := "Answer using ONLY the provided context. Cite sources inline as [source]. " +
		"If the context is insufficient, say so. Prefer high-trust sources."
	ans, err := c.Chat(context.Background(), sys, "Context:\n"+ctxBuf.String()+"\nQuestion: "+question)
	if err != nil && llm.IsUnreachable(err) {
		return fmt.Errorf("model unreachable — run `aizen engine setup`: %w", err)
	}
	if err != nil {
		return err
	}
	fmt.Println(ans)
	return nil
}

func snippet(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 160 {
		return s[:160] + "…"
	}
	return s
}

func init() {
	askCmd.Flags().StringVar(&askProject, "project", "", "retrieve context from this project's index (e.g. general; see projects.conf)")
	rootCmd.AddCommand(askCmd)
}
