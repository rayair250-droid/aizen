package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"aizen/internal/backup"
	"github.com/spf13/cobra"
)

var gpgRecipient string

func aizenHome() string {
	if h := os.Getenv("AIZEN_HOME"); h != "" {
		return h
	}
	wd, _ := os.Getwd()
	return wd
}

var backupCmd = &cobra.Command{
	Use:   "backup <out.tar.gz>",
	Short: "Bundle aizen's learned state (packs, index, config) into an archive",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		home := aizenHome()
		var sources []string
		for _, d := range []string{"packs", "index"} {
			p := filepath.Join(home, d)
			if _, err := os.Stat(p); err == nil {
				sources = append(sources, p)
			}
		}
		if len(sources) == 0 {
			return fmt.Errorf("nothing to back up yet (no packs/ or index/ under %s)", home)
		}
		archive := args[0]
		if err := backup.Create(sources, archive); err != nil {
			return err
		}
		if gpgRecipient != "" {
			enc := exec.Command("gpg", "--yes", "--encrypt", "--recipient", gpgRecipient, archive)
			enc.Stdout, enc.Stderr = os.Stdout, os.Stderr
			if err := enc.Run(); err != nil {
				return fmt.Errorf("gpg encrypt failed: %w", err)
			}
			os.Remove(archive)
			fmt.Printf("backup written: %s.gpg (encrypted)\n", archive)
			return nil
		}
		fmt.Printf("backup written: %s (UNENCRYPTED — pass --gpg <recipient> to encrypt)\n", archive)
		return nil
	},
}

var restoreCmd = &cobra.Command{
	Use:   "restore <archive.tar.gz> <dest-dir>",
	Short: "Restore an aizen backup archive into dest-dir",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		return backup.Extract(args[0], args[1])
	},
}

func init() {
	backupCmd.Flags().StringVar(&gpgRecipient, "gpg", "", "GPG recipient to encrypt the archive (recommended)")
	rootCmd.AddCommand(backupCmd, restoreCmd)
}
