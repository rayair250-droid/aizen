package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"aizen/internal/config"

	"github.com/spf13/cobra"
)

type checkResult struct {
	name, status, detail string
}

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Health check: ollama, models, default model, swap, sandbox, workspace (read-only)",
	RunE: func(cmd *cobra.Command, args []string) error {
		fail := 0
		for _, r := range runDoctor() {
			fmt.Printf(" [%-4s] %-16s %s\n", r.status, r.name, r.detail)
			if r.status == "FAIL" {
				fail++
			}
		}
		if fail > 0 {
			return exitErr(1)
		}
		return nil
	},
}

// runDoctor performs read-only health checks and returns their results.
func runDoctor() []checkResult {
	var out []checkResult
	cfg := config.Load()
	root := strings.TrimSuffix(cfg.LLMBaseURL, "/v1")

	// ollama reachable
	up := false
	if resp, err := (&http.Client{Timeout: 2 * time.Second}).Get(root + "/api/version"); err == nil {
		resp.Body.Close()
		up = true
		out = append(out, checkResult{"ollama", "OK", "reachable at " + cfg.LLMBaseURL})
	} else {
		out = append(out, checkResult{"ollama", "WARN", "not reachable — run `aizen engine setup` (deterministic commands still work)"})
	}

	// models pulled
	pulled := pulledModels()
	if len(pulled) == 0 {
		out = append(out, checkResult{"models", "WARN", "none pulled — `aizen engine pull <tag>`"})
	} else {
		names := make([]string, 0, len(pulled))
		for n := range pulled {
			names = append(names, n)
		}
		out = append(out, checkResult{"models", "OK", strings.Join(names, ", ")})
	}

	// default model is actually pulled (the 404 cause)
	if cfg.LLMModel != "" {
		if pulled[cfg.LLMModel] {
			out = append(out, checkResult{"default-model", "OK", cfg.LLMModel})
		} else {
			st := "WARN"
			if up {
				st = "FAIL" // ollama up but model missing -> chat/ask will 404
			}
			out = append(out, checkResult{"default-model", st, cfg.LLMModel + " set but NOT pulled — `aizen engine pull " + cfg.LLMModel + "`"})
		}
	}

	// swap active
	if data, _ := os.ReadFile("/proc/swaps"); len(strings.Split(strings.TrimSpace(string(data)), "\n")) > 1 {
		out = append(out, checkResult{"swap", "OK", "active"})
	} else {
		out = append(out, checkResult{"swap", "WARN", "no swap — heavy models may OOM your session"})
	}

	// sandbox tools (for bb active runs)
	for _, t := range []string{"bwrap", "unshare", "nft"} {
		if _, err := exec.LookPath(t); err != nil {
			out = append(out, checkResult{"sandbox:" + t, "WARN", "missing — bb active runs need it"})
		} else {
			out = append(out, checkResult{"sandbox:" + t, "OK", "present"})
		}
	}

	// workspace writable (aizen's own dir)
	home := aizenHome()
	probe := filepath.Join(home, ".doctor-probe")
	if err := os.WriteFile(probe, []byte("x"), 0o644); err == nil {
		os.Remove(probe)
		out = append(out, checkResult{"workspace", "OK", home})
	} else {
		out = append(out, checkResult{"workspace", "FAIL", "cannot write " + home})
	}

	return out
}

func init() { rootCmd.AddCommand(doctorCmd) }
