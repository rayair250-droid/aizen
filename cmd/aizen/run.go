package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"aizen/internal/keyword"
	"aizen/internal/orch"
	"aizen/internal/plugin"
	"github.com/spf13/cobra"
)

const maxSelfExecDepth = 8

// selfRun executes one aizen subcommand string by re-invoking this binary.
// Supports "&&" chaining (sequential). Returns the last exit code.
// Guards against keyword-cycle fork-bombs via AIZEN_DEPTH env var.
func selfRun(cmdStr string) (int, error) {
	depth := 0
	if v := os.Getenv("AIZEN_DEPTH"); v != "" {
		fmt.Sscanf(v, "%d", &depth)
	}
	if depth >= maxSelfExecDepth {
		return -1, fmt.Errorf("aizen: self-exec depth limit (%d) reached — possible keyword cycle", maxSelfExecDepth)
	}
	exe, err := os.Executable()
	if err != nil {
		return -1, err
	}
	for _, part := range strings.Split(cmdStr, "&&") {
		fields := strings.Fields(strings.TrimSpace(part))
		if len(fields) == 0 {
			continue
		}
		c := exec.Command(exe, fields...)
		c.Stdout, c.Stderr = os.Stdout, os.Stderr
		c.Env = append(os.Environ(), fmt.Sprintf("AIZEN_DEPTH=%d", depth+1))
		if err := c.Run(); err != nil {
			if ee, ok := err.(*exec.ExitError); ok {
				return ee.ExitCode(), err
			}
			return -1, err
		}
	}
	return 0, nil
}

func loadKeywords() *keyword.Map {
	km := keyword.New()
	home, _ := os.UserHomeDir()
	km.LoadFile(home + "/.config/aizen/keywords.toml")
	for _, p := range plugin.Discover(pluginRoots()) {
		if p.Enabled {
			km.Merge(p.Keywords)
		}
	}
	return km
}

var runFailFast bool

var runCmd = &cobra.Command{
	Use:   "run <cmd>...",
	Short: "Run several aizen subcommands concurrently",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		res := orch.RunConcurrent(args, selfRun, runFailFast, 4)
		bad := 0
		for _, r := range res {
			tag := "ok"
			if r.Err != nil {
				tag = "FAIL"
				bad++
			}
			fmt.Printf("[%s] %s\n", tag, r.Cmd)
		}
		if bad > 0 {
			return exitErr(1)
		}
		return nil
	},
}

var (
	loopEvery   time.Duration
	loopUntilOK bool
	loopMax     int
)

var loopCmd = &cobra.Command{
	Use:   "loop <cmd>",
	Short: "Repeat an aizen subcommand on an interval or until it succeeds",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cmdStr := strings.Join(args, " ")
		run := func() (int, error) {
			code, err := selfRun(cmdStr)
			sleep := loopEvery
			if sleep == 0 && loopUntilOK {
				sleep = 2 * time.Second
			}
			if sleep > 0 {
				time.Sleep(sleep)
			}
			return code, err
		}
		max := loopMax
		if max == 0 && !loopUntilOK {
			max = 1
		}
		orch.Loop(orch.Opts{UntilOK: loopUntilOK, Max: max}, run)
		return nil
	},
}

var keywordCmd = &cobra.Command{Use: "keyword", Short: "List/inspect keyword macros"}

var keywordListCmd = &cobra.Command{
	Use:   "list",
	Short: "Show keyword macros (built-in + user)",
	RunE: func(cmd *cobra.Command, args []string) error {
		km := loadKeywords()
		for _, n := range km.Names() {
			c, _ := km.Resolve(n)
			fmt.Printf("  %-10s → %s\n", n, c)
		}
		return nil
	},
}

func init() {
	runCmd.Flags().BoolVar(&runFailFast, "fail-fast", false, "stop launching after first failure")
	loopCmd.Flags().DurationVar(&loopEvery, "every", 0, "interval between iterations (e.g. 30s)")
	loopCmd.Flags().BoolVar(&loopUntilOK, "until-ok", false, "repeat until the command exits 0")
	loopCmd.Flags().IntVar(&loopMax, "max", 0, "max iterations (0 = unbounded with --until-ok)")
	keywordCmd.AddCommand(keywordListCmd)
	rootCmd.AddCommand(runCmd, loopCmd, keywordCmd)

	// Register keyword macros as top-level commands so `aizen <keyword>` works.
	km := loadKeywords()
	for _, name := range km.Names() {
		n := name
		rootCmd.AddCommand(&cobra.Command{
			Use:                n,
			Short:              "keyword macro",
			Hidden:             true,
			DisableFlagParsing: true,
			RunE: func(cmd *cobra.Command, args []string) error {
				target, _ := km.Resolve(n)
				if len(args) > 0 {
					target += " " + strings.Join(args, " ")
				}
				code, _ := selfRun(target)
				return exitErr(code)
			},
		})
	}
}
