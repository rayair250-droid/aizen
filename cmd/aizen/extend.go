package main

import (
	"fmt"
	"os"
	"path/filepath"

	"aizen/internal/plugin"
	"aizen/internal/skill"
	"github.com/spf13/cobra"
)

func skillsDir() string { return filepath.Join(aizenHome(), "skills") }

func pluginRoots() []string {
	home, _ := os.UserHomeDir()
	return []string{
		filepath.Join(aizenHome(), "plugins"),
		filepath.Join(home, ".config", "aizen", "plugins"),
	}
}

var skillCmd = &cobra.Command{Use: "skill", Short: "List/show local skills (~/aizen/skills/<name>/SKILL.md)"}

var skillListCmd = &cobra.Command{
	Use:   "list",
	Short: "List discovered skills",
	RunE: func(cmd *cobra.Command, args []string) error {
		for _, s := range skill.Discover(skillsDir()) {
			fmt.Printf("  %-16s %s\n", s.Name, s.Description)
		}
		return nil
	},
}

var skillShowCmd = &cobra.Command{
	Use:   "show <name>",
	Short: "Print a skill's full content",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		for _, s := range skill.Discover(skillsDir()) {
			if s.Name == args[0] {
				fmt.Printf("# %s\n%s\nwhen: %s\n\n%s\n", s.Name, s.Description, s.WhenToUse, s.Body)
				return nil
			}
		}
		return fmt.Errorf("skill %q not found in %s", args[0], skillsDir())
	},
}

var pluginCmd = &cobra.Command{Use: "plugin", Short: "List/enable/disable plugins"}

var pluginListCmd = &cobra.Command{
	Use:   "list",
	Short: "List discovered plugins (and their keywords)",
	RunE: func(cmd *cobra.Command, args []string) error {
		for _, p := range plugin.Discover(pluginRoots()) {
			state := "enabled"
			if !p.Enabled {
				state = "disabled"
			}
			fmt.Printf("  %-16s [%s] %s\n", p.Name, state, p.Description)
			for k, v := range p.Keywords {
				fmt.Printf("      %s → %s\n", k, v)
			}
		}
		return nil
	},
}

func setPluginState(name string, enabled bool) error {
	for _, p := range plugin.Discover(pluginRoots()) {
		if p.Name == name {
			return plugin.SetEnabled(p.Dir, enabled)
		}
	}
	return fmt.Errorf("plugin %q not found", name)
}

var pluginEnableCmd = &cobra.Command{
	Use:   "enable <name>",
	Short: "Enable a plugin",
	Args:  cobra.ExactArgs(1),
	RunE:  func(cmd *cobra.Command, args []string) error { return setPluginState(args[0], true) },
}

var pluginDisableCmd = &cobra.Command{
	Use:   "disable <name>",
	Short: "Disable a plugin",
	Args:  cobra.ExactArgs(1),
	RunE:  func(cmd *cobra.Command, args []string) error { return setPluginState(args[0], false) },
}

func init() {
	skillCmd.AddCommand(skillListCmd, skillShowCmd)
	pluginCmd.AddCommand(pluginListCmd, pluginEnableCmd, pluginDisableCmd)
	rootCmd.AddCommand(skillCmd, pluginCmd)
}
