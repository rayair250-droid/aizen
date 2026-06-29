package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"aizen/internal/aitell"
	"aizen/internal/llm"
	"aizen/internal/memsync"
	"github.com/spf13/cobra"
)

var modelCmd = &cobra.Command{Use: "model", Short: "Writing/assistance commands (deterministic core + optional model)"}

var humanizeCmd = &cobra.Command{
	Use:   "humanize <file>",
	Short: "Flag AI-writing tells; with a model, rewrite shorter/plainer (you edit by hand)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		data, err := os.ReadFile(args[0])
		if err != nil {
			return err
		}
		text := string(data)
		r := aitell.Score(text)
		fmt.Printf("AI-tell score: %d\n", r.Score)
		for _, t := range r.Tells {
			fmt.Printf("  - %s ×%d\n", t.Name, t.Count)
		}
		if !modelEnabled() {
			fmt.Println("[--no-model] detector only. Shorten and simplify by hand using the tells above.")
			return nil
		}
		c := llmClient(true)
		sys := "Rewrite the user's text shorter, plainer, doubt-first. Remove em-dashes, hedging openers, " +
			"boilerplate politeness, and tricolons. Keep it concrete and first-person. Output only the rewrite."
		out, err := c.Chat(context.Background(), sys, text)
		if err != nil && llm.IsUnreachable(err) {
			return fmt.Errorf("model unreachable — run `aizen engine setup`: %w", err)
		}
		if err != nil {
			return err
		}
		fmt.Println("\n--- suggested rewrite (edit by hand before sending) ---")
		fmt.Println(out)
		return nil
	},
}

var commitMsgCmd = &cobra.Command{
	Use:   "commit-msg",
	Short: "Generate a commit message from the staged diff",
	RunE: func(cmd *cobra.Command, args []string) error {
		diff, err := gitOutput("diff", "--cached")
		if err != nil {
			return err
		}
		if strings.TrimSpace(diff) == "" {
			return fmt.Errorf("no staged changes")
		}
		if !modelEnabled() {
			files, _ := gitOutput("diff", "--cached", "--name-only")
			fmt.Printf("chore: update %s\n", strings.Join(strings.Fields(files), ", "))
			return nil
		}
		c := llmClient(true)
		sys := "Write a concise Conventional Commits message (type: summary, then optional body) for this staged diff. Output only the message."
		out, err := c.Chat(context.Background(), sys, truncate(diff, 8000))
		if err != nil {
			return modelErr(err)
		}
		fmt.Println(strings.TrimSpace(out))
		return nil
	},
}

var changelogSince string

var changelogCmd = &cobra.Command{
	Use:   "changelog",
	Short: "Group git log into a human changelog",
	RunE: func(cmd *cobra.Command, args []string) error {
		logArgs := []string{"log", "--oneline"}
		if changelogSince != "" {
			logArgs = []string{"log", "--oneline", changelogSince + "..HEAD"}
		}
		logOut, err := gitOutput(logArgs...)
		if err != nil {
			return err
		}
		if !modelEnabled() {
			if strings.TrimSpace(logOut) == "" {
				fmt.Println("## Changes\n\n(no commits)")
				return nil
			}
			fmt.Println("## Changes")
			fmt.Println()
			for _, l := range strings.Split(strings.TrimSpace(logOut), "\n") {
				fmt.Println("- " + l)
			}
			return nil
		}
		c := llmClient(true)
		out, err := c.Chat(context.Background(), "Turn these commits into a grouped human changelog (Features/Fixes/Other). Output markdown only.", logOut)
		if err != nil {
			return modelErr(err)
		}
		fmt.Println(out)
		return nil
	},
}

var memoryFile string

var memorySyncCmd = &cobra.Command{
	Use:   "memory-sync",
	Short: "Report MEMORY.md pointers to files that no longer exist",
	RunE: func(cmd *cobra.Command, args []string) error {
		path := memoryFile
		if path == "" {
			path = os.Getenv("AIZEN_MEMORY")
		}
		if path == "" {
			home, _ := os.UserHomeDir()
			path = home + "/.claude/projects/-home-urahara/memory/MEMORY.md"
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		var lines []string
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
		issues := memsync.Stale(lines)
		if len(issues) == 0 {
			fmt.Println("[OK] no stale file pointers in", path)
			return nil
		}
		fmt.Printf("[STALE] %d pointer(s) to missing files in %s:\n", len(issues), path)
		for _, is := range issues {
			fmt.Printf("  line %d: %s\n", is.Line, is.Path)
		}
		return nil
	},
}

func init() {
	changelogCmd.Flags().StringVar(&changelogSince, "since", "", "git ref to start from (e.g. a tag)")
	memorySyncCmd.Flags().StringVar(&memoryFile, "file", "", "path to MEMORY.md (default: env AIZEN_MEMORY or Claude memory)")
	modelCmd.AddCommand(humanizeCmd, commitMsgCmd, changelogCmd, memorySyncCmd)
	rootCmd.AddCommand(modelCmd)
}

// --- helpers ---

func gitOutput(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	return string(out), err
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

func modelErr(err error) error {
	if llm.IsUnreachable(err) {
		return fmt.Errorf("model unreachable — run `aizen engine setup`: %w", err)
	}
	return err
}
