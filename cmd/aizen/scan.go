package main

import (
	"aizen/internal/guard"
	"aizen/internal/scan"

	"github.com/spf13/cobra"
)

var scanGitOnly bool

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Scan a directory for secrets/PII (zero-tolerance). --git-only scans only tracked files.",
	Long: "scan walks a directory and FAILs on any leaked secret, credential, or token.\n" +
		"With --git-only it scans only git-tracked files — i.e. exactly what gets pushed.",
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := "."
		if len(args) > 0 {
			path = args[0]
		}
		var r guard.Result
		if scanGitOnly {
			r = scan.LeakScanGit(path)
		} else {
			r = scan.LeakScan(path)
		}
		r.Print()
		return exitErr(r.ExitCode())
	},
}

func init() {
	scanCmd.Flags().BoolVar(&scanGitOnly, "git-only", false, "scan only git-tracked files (what gets pushed)")
	scanCmd.SilenceErrors = true
	scanCmd.SilenceUsage = true
	rootCmd.AddCommand(scanCmd)
}
