package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aizen/internal/corpus"
	"aizen/internal/projects"
	"aizen/internal/store"
	"github.com/spf13/cobra"
)

var (
	corpusSource  string
	corpusProject string
)

var corpusCmd = &cobra.Command{Use: "corpus", Short: "Ingest research PDFs / distill transcripts into a project index"}

var corpusIngestCmd = &cobra.Command{
	Use:   "ingest <path>...",
	Short: "Ingest PDFs (--source pdfs) into --project's index",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if corpusSource != "pdfs" {
			return fmt.Errorf("corpus ingest supports --source pdfs (got %q)", corpusSource)
		}
		proj, err := projects.Resolve(corpusProject)
		if err != nil {
			return err
		}
		db, err := store.Open(proj.IndexPath)
		if err != nil {
			return err
		}
		defer db.Close()

		var emb corpus.Embedder
		if modelEnabled() {
			emb = llmClient(true)
		}
		pdfs := collectPDFs(args)
		n, err := corpus.IngestPDFs(context.Background(), db, emb, pdfs, corpus.PdftotextExtract)
		if err != nil {
			return err
		}
		fmt.Printf("ingested %d chunks from %d PDFs into %s\n", n, len(pdfs), proj.IndexPath)
		return nil
	},
}

var corpusDistillCmd = &cobra.Command{
	Use:   "distill <transcript.jsonl>...",
	Short: "Distill transcripts (--source transcripts) into redacted, scope-tagged cards",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if corpusSource != "transcripts" {
			return fmt.Errorf("corpus distill supports --source transcripts (got %q)", corpusSource)
		}
		if !modelEnabled() {
			return fmt.Errorf("corpus distill needs a model (distillation cannot run with --no-model)")
		}
		cl := llmClient(true)
		total := 0
		for _, path := range args {
			turns, err := corpus.ParseJSONL(path)
			if err != nil {
				fmt.Fprintf(os.Stderr, "skip %s: %v\n", path, err)
				continue
			}
			cards, err := corpus.Distill(context.Background(), cl, turns)
			if err != nil {
				return err
			}
			// Route each card to ITS project's index (scope partition enforced per card).
			byProj := map[string][]corpus.Card{}
			for _, c := range cards {
				byProj[c.Project] = append(byProj[c.Project], c)
			}
			for projName, cs := range byProj {
				p, err := projects.Resolve(projName)
				if err != nil {
					continue
				}
				db, err := store.Open(p.IndexPath)
				if err != nil {
					return err
				}
				if err := corpus.StoreCards(db, cs); err != nil {
					db.Close()
					return err
				}
				db.Close()
				total += len(cs)
			}
		}
		fmt.Printf("distilled %d cards (raw transcript text discarded)\n", total)
		return nil
	},
}

func collectPDFs(args []string) []string {
	var out []string
	for _, a := range args {
		fi, err := os.Stat(a)
		if err != nil {
			continue
		}
		if fi.IsDir() {
			filepath.Walk(a, func(p string, f os.FileInfo, err error) error {
				if err == nil && !f.IsDir() && strings.EqualFold(filepath.Ext(p), ".pdf") {
					out = append(out, p)
				}
				return nil
			})
			continue
		}
		if strings.EqualFold(filepath.Ext(a), ".pdf") {
			out = append(out, a)
		}
	}
	return out
}

func init() {
	corpusCmd.PersistentFlags().StringVar(&corpusSource, "source", "", "pdfs | transcripts")
	corpusCmd.PersistentFlags().StringVar(&corpusProject, "project", "general", "target project index (for ingest)")
	corpusCmd.AddCommand(corpusIngestCmd, corpusDistillCmd)
	rootCmd.AddCommand(corpusCmd)
}
