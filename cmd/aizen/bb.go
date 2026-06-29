package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"aizen/internal/bb"
	"aizen/internal/bbpack"
	"aizen/internal/bbsafe"
	"aizen/internal/sandbox"
	"github.com/spf13/cobra"
)

// toolkitPath points at the user's bug-bounty toolkit. Override with
// AIZEN_BB_TOOLKIT; defaults to ~/aizen/bb-toolkit.
var toolkitPath = bbToolkitPath()

func bbToolkitPath() string {
	if p := os.Getenv("AIZEN_BB_TOOLKIT"); p != "" {
		return p
	}
	return filepath.Join(aizenHome(), "bb-toolkit")
}

var validModule = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

func bbWorkspace() string { return filepath.Join(aizenHome(), "workspace") }

var bbCmd = &cobra.Command{Use: "bb", Short: "Drive the bug-bounty toolkit safely (never modifies it)"}

var bbSafeCheckCmd = &cobra.Command{
	Use:   "safe-check",
	Short: "Verify the bb-toolkit's safety invariants are intact",
	RunE: func(cmd *cobra.Command, args []string) error {
		r := bbsafe.Check(toolkitPath)
		r.Print()
		return exitErr(r.ExitCode())
	},
}

var bbLearnCmd = &cobra.Command{
	Use:   "learn",
	Short: "Build the bb knowledge pack from playbooks + gates (read-only)",
	RunE: func(cmd *cobra.Command, args []string) error {
		pack := bbpack.Learn(toolkitPath)
		dst := filepath.Join(aizenHome(), "packs", "bb-toolkit.md")
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, []byte(pack), 0o644); err != nil {
			return err
		}
		fmt.Println("wrote", dst)
		return nil
	},
}

var bbPlanCmd = &cobra.Command{
	Use:   "plan <objective>",
	Short: "Propose toolkit commands for an objective (executes nothing)",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if !modelEnabled() {
			fmt.Println("[--no-model] plan needs a model; here is the knowledge pack to read instead:")
			fmt.Println(bbpack.Learn(toolkitPath))
			return nil
		}
		c := llmClient(true)
		sys := "You propose bug-bounty toolkit commands. Honor the quality gates: passive recon first, " +
			"scope required, never submit a raw lead. Output a numbered command plan ONLY. Execute nothing."
		out, err := c.Chat(context.Background(), sys, "Toolkit knowledge:\n"+bbpack.Learn(toolkitPath)+"\n\nObjective: "+strings.Join(args, " "))
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	},
}

var (
	bbScope     string
	bbAuthorize bool
	bbDryRun    bool
)

var bbRunCmd = &cobra.Command{
	Use:   "run <module>",
	Short: "Run a toolkit module in the paranoid sandbox (passive auto; active needs --authorize)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		module := args[0]
		if !validModule.MatchString(module) {
			return fmt.Errorf("invalid module name %q: must match [a-zA-Z0-9][a-zA-Z0-9_-]*", module)
		}
		active := bb.IsActive(module)

		// Gate active modules.
		if active {
			if !bbAuthorize {
				return fmt.Errorf("module %q is ACTIVE — re-run with --authorize and a valid --scope", module)
			}
			if bbScope == "" {
				return fmt.Errorf("active module requires --scope <file>")
			}
			hosts, err := bb.ParseScope(bbScope)
			if err != nil {
				return err
			}
			if len(hosts) == 0 {
				return fmt.Errorf("scope resolved to 0 hosts — refusing active run (fail-closed)")
			}
			for _, tool := range []string{"bwrap", "unshare", "nft"} {
				if _, err := exec.LookPath(tool); err != nil {
					return fmt.Errorf("sandbox tool %q missing — refusing active run", tool)
				}
			}
		}

		// L1 snapshot (CoW).
		snap := filepath.Join(bbWorkspace(), "snap-"+module)
		if !strings.HasPrefix(snap, bbWorkspace()+"/") {
			return fmt.Errorf("internal error: snap path %q escaped workspace — refusing", snap)
		}
		_ = os.RemoveAll(snap)
		if err := os.MkdirAll(bbWorkspace(), 0o755); err != nil {
			return fmt.Errorf("workspace init failed: %w", err)
		}
		if err := sandbox.Snapshot(toolkitPath, snap); err != nil {
			return fmt.Errorf("snapshot failed: %w", err)
		}

		// L4 audit.
		_ = bb.Audit(filepath.Join(bbWorkspace(), "audit.log"), bb.AuditEntry{
			Module: module, Active: active, DryRun: bbDryRun || !active, Scope: bbScope, Snapshot: snap,
		})

		if bbDryRun || !bbAuthorize {
			fmt.Printf("[dry-run] module=%s active=%t snapshot=%s\n", module, active, snap)
			fmt.Println("(passive/dry-run: not executing. Pass --authorize for a gated active run.)")
			return nil
		}

		fmt.Printf("[authorized active run] module=%s — would exec toolkit inside bwrap+netns against scope %s\n", module, bbScope)
		fmt.Println("NOTE: live execution wiring is intentionally manual — review the snapshot + audit log, then run the toolkit script yourself inside the prepared sandbox.")
		return nil
	},
}

var bbExplainCmd = &cobra.Command{
	Use:   "explain <out-dir>",
	Short: "Summarize toolkit evidence (leads vs finding_candidates)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		var b strings.Builder
		filepath.Walk(args[0], func(p string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() && strings.HasSuffix(p, ".jsonl") {
				if data, e := os.ReadFile(p); e == nil {
					b.WriteString(p + ":\n" + string(data) + "\n")
				}
			}
			return nil
		})
		if b.Len() == 0 {
			fmt.Println("no evidence (*.jsonl) found in", args[0])
			return nil
		}
		if !modelEnabled() {
			fmt.Println(b.String())
			return nil
		}
		c := llmClient(true)
		out, err := c.Chat(context.Background(),
			"Classify each evidence row as lead vs finding_candidate per the quality gates. Summarize in French. Promote nothing.", b.String())
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	},
}

func init() {
	bbRunCmd.Flags().StringVar(&bbScope, "scope", "", "scope file (host allowlist) — required for active modules")
	bbRunCmd.Flags().BoolVar(&bbAuthorize, "authorize", false, "authorize an active module run (gated)")
	bbRunCmd.Flags().BoolVar(&bbDryRun, "dry-run", false, "force dry-run (no execution)")
	for _, c := range []*cobra.Command{bbCmd, bbSafeCheckCmd, bbLearnCmd, bbPlanCmd, bbRunCmd, bbExplainCmd} {
		c.SilenceErrors = true
		c.SilenceUsage = true
	}
	bbCmd.AddCommand(bbSafeCheckCmd, bbLearnCmd, bbPlanCmd, bbRunCmd, bbExplainCmd)
	rootCmd.AddCommand(bbCmd)
}
