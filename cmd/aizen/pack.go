package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"aizen/internal/pack"
	"aizen/internal/projects"
	"github.com/spf13/cobra"
)

var packCmd = &cobra.Command{Use: "pack", Short: "Build/manage knowledge packs"}

var packBuildCmd = &cobra.Command{
	Use:   "build <project>",
	Short: "Generate packs/<project>.md from repo + git log + MEMORY.md (+ model summary)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		proj, err := projects.Resolve(args[0])
		if err != nil {
			return err
		}
		if proj.RepoPath == "" {
			return fmt.Errorf("project %q has no single repo to build a pack from", proj.Name)
		}
		d := pack.Data{Project: proj.Name, Repo: proj.RepoPath}
		d.Tree = topLevel(proj.RepoPath)
		d.GitLog = gitLog(proj.RepoPath, 15)
		d.MemLines = memoryLines(proj.Name)

		if modelEnabled() {
			c := llmClient(true)
			raw := strings.Join(d.Tree, "\n") + "\n" + strings.Join(d.GitLog, "\n") + "\n" + strings.Join(d.MemLines, "\n")
			if s, e := c.Chat(context.Background(),
				"Summarize this project in 3-4 sentences for an engineer. Be concrete.", raw); e == nil {
				d.Summary = s
			}
		}

		out := pack.Render(d)
		dst := filepath.Join(aizenHome(), "packs", proj.Name+".md")
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, []byte(out), 0o644); err != nil {
			return err
		}
		fmt.Println("wrote", dst)
		return nil
	},
}

func topLevel(repo string) []string {
	entries, err := os.ReadDir(repo)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		out = append(out, e.Name())
	}
	return out
}

func gitLog(repo string, n int) []string {
	c := exec.Command("git", "-C", repo, "log", "--oneline", fmt.Sprintf("-%d", n))
	b, err := c.Output()
	if err != nil {
		return nil
	}
	return nonEmptyLines(string(b))
}

func memoryLines(project string) []string {
	path := os.Getenv("AIZEN_MEMORY")
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, ".claude", "projects", "-home-urahara", "memory", "MEMORY.md")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	s := bufio.NewScanner(f)
	key := strings.ToLower(project)
	for s.Scan() {
		l := s.Text()
		if strings.Contains(strings.ToLower(l), key) {
			out = append(out, l)
		}
	}
	return out
}

func nonEmptyLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

func init() {
	packCmd.AddCommand(packBuildCmd)
	rootCmd.AddCommand(packCmd)
}
