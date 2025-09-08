package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"revio/internal/git"
	"revio/internal/ui"
)

const version = "v0.1 alpha"

var rootCmd = &cobra.Command{
	Use:   "revio",
	Short: "Interactive Git CLI tool with modern TUI",
	Long:  "RevioCLI is an interactive Git CLI tool that provides a modern, app-like interface for Git operations.",
	Run: func(cmd *cobra.Command, args []string) {
		ui.ShowBanner(version)
		ui.ShowCommands()
	},
}

var versionCmd = &cobra.Command{
	Use:   "v",
	Short: "Show version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version)
	},
}

var gitStatusCmd = &cobra.Command{
	Use:   "git.status",
	Short: "Show Git repository status",
	Run: func(cmd *cobra.Command, args []string) {
		git.ShowStatus()
	},
}

var gitSaveCmd = &cobra.Command{
	Use:   "git.save",
	Short: "Save changes with interactive commit",
	Run: func(cmd *cobra.Command, args []string) {
		git.SaveChanges()
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(gitStatusCmd)
	rootCmd.AddCommand(gitSaveCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}