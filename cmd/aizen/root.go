package main

import "github.com/spf13/cobra"

var (
	flagNoModel bool
	flagJSON    bool
)

var rootCmd = &cobra.Command{
	Use:   "aizen",
	Short: "aizen — portable, open-source, Claude-independent workflow toolkit",
	Long: "aizen runs recurring project work on local open-source models.\n" +
		"Proprietary APIs are optional accelerators; nothing critical depends on them.",
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&flagNoModel, "no-model", false, "run deterministic core only; never call a model")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "machine-readable JSON output")
}

// modelEnabled reports whether model calls are allowed this run.
func modelEnabled() bool { return !flagNoModel }

// exitErr converts a non-zero guard exit code into a silent cobra error so the
// process exits non-zero without printing a usage dump.
func exitErr(code int) error {
	if code == 0 {
		return nil
	}
	return &silentExit{code}
}

type silentExit struct{ code int }

func (e *silentExit) Error() string { return "" }
