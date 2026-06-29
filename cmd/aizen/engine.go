package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"aizen/internal/catalog"

	"github.com/spf13/cobra"
)

var engineMinimal bool

var engineCmd = &cobra.Command{Use: "engine", Short: "Manage the local model engine (ollama)"}

var engineSetupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Install ollama and pull the OSS model ladder (idempotent)",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := writeDefaultEnv(engineMinimal); err != nil {
			return err
		}
		// engine/ lives next to the repo root; resolve relative to the binary's source tree or CWD.
		script := findScript("engine/install-ollama.sh")
		if script == "" {
			return fmt.Errorf("install script not found; run from the aizen repo or `make install` first")
		}
		c := exec.Command("bash", script)
		c.Stdout, c.Stderr, c.Stdin = os.Stdout, os.Stderr, os.Stdin
		if engineMinimal {
			c.Env = append(os.Environ(), "AIZEN_MINIMAL=1")
		}
		return c.Run()
	},
}

func findScript(rel string) string {
	for _, base := range []string{".", os.Getenv("AIZEN_HOME")} {
		if base == "" {
			continue
		}
		p := filepath.Join(base, rel)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func writeDefaultEnv(minimal bool) error {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".config", "aizen")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, "env")
	if _, err := os.Stat(path); err == nil {
		return nil // never clobber an existing config
	}
	model := "qwen2.5-coder:14b"
	if minimal {
		model = "qwen2.5-coder:7b"
	}
	content := "LLM_BASE_URL=http://localhost:11434/v1\nLLM_MODEL=" + model + "\nLLM_TIMEOUT=600s\n"
	return os.WriteFile(path, []byte(content), 0o600)
}

var engineListCmd = &cobra.Command{
	Use:   "list",
	Short: "Show the curated OSS model catalog (pulled vs available)",
	RunE: func(cmd *cobra.Command, args []string) error {
		pulled := pulledModels()
		for _, m := range catalog.List() {
			mark := " "
			if pulled[m.Name] {
				mark = "✓"
			}
			fmt.Printf(" [%s] %-22s %-28s %s\n", mark, m.Name, m.Role, m.License)
		}
		return nil
	},
}

var enginePullCmd = &cobra.Command{
	Use:   "pull <model-tag>",
	Short: "Pull any ollama model by tag (e.g. gemma3, qwen2.5-coder:14b, deepseek-r1)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if _, err := exec.LookPath("ollama"); err != nil {
			return fmt.Errorf("ollama not installed — run `aizen engine setup` first")
		}
		c := exec.Command("ollama", "pull", args[0])
		c.Stdout, c.Stderr, c.Stdin = os.Stdout, os.Stderr, os.Stdin
		return c.Run()
	},
}

var engineUseCmd = &cobra.Command{
	Use:   "use <model-tag>",
	Short: "Set the default model aizen uses (updates ~/.config/aizen/env)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return setModel(args[0])
	},
}

var engineUseDeepCmd = &cobra.Command{
	Use:   "use-deep <model-tag>",
	Short: "Set the deep model used with --deep (e.g. qwen2.5:32b) — updates ~/.config/aizen/env",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := setEnvKey("LLM_DEEP_MODEL", args[0]); err != nil {
			return err
		}
		fmt.Printf("aizen --deep now uses: %s\n", args[0])
		return nil
	},
}

func setModel(model string) error {
	if err := setEnvKey("LLM_MODEL", model); err != nil {
		return err
	}
	fmt.Printf("aizen now uses model: %s\n", model)
	return nil
}

// setEnvKey writes/updates KEY=value in ~/.config/aizen/env, preserving other lines.
func setEnvKey(key, value string) error {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".config", "aizen")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, "env")
	var lines []string
	found, hasBase := false, false
	if data, err := os.ReadFile(path); err == nil {
		for _, l := range strings.Split(string(data), "\n") {
			t := strings.TrimSpace(l)
			if t == "" {
				continue
			}
			if strings.HasPrefix(t, key+"=") {
				lines = append(lines, key+"="+value)
				found = true
				continue
			}
			if strings.HasPrefix(t, "LLM_BASE_URL=") {
				hasBase = true
			}
			lines = append(lines, l)
		}
	}
	if !hasBase {
		lines = append([]string{"LLM_BASE_URL=http://localhost:11434/v1"}, lines...)
	}
	if !found {
		lines = append(lines, key+"="+value)
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600)
}

// pulledModels best-effort parses `ollama list`; empty map if ollama absent.
func pulledModels() map[string]bool {
	out := map[string]bool{}
	b, err := exec.Command("ollama", "list").Output()
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(b), "\n")[1:] {
		f := strings.Fields(line)
		if len(f) > 0 {
			out[f[0]] = true
		}
	}
	return out
}

func init() {
	engineSetupCmd.Flags().BoolVar(&engineMinimal, "minimal", false, "only pull 7b + embeddings, set 7b as default model")
	engineCmd.AddCommand(engineSetupCmd)
	engineCmd.AddCommand(engineListCmd)
	engineCmd.AddCommand(enginePullCmd)
	engineCmd.AddCommand(engineUseCmd)
	engineCmd.AddCommand(engineUseDeepCmd)
	rootCmd.AddCommand(engineCmd)
}
