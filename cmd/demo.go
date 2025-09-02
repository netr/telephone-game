package cmd

import (
	"fmt"

	"github.com/netr/telephone-game/internal/tui"
	"github.com/spf13/cobra"
)

// demoCmd represents the demo command
var demoCmd = &cobra.Command{
	Use:   "demo",
	Short: "Run a demo of the TUI interface",
	Long: `Run a demonstration of the terminal user interface using BubbleTea, 
Lipgloss, and Harmonica to showcase the interactive capabilities.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting Telephone Game Demo...")
		return tui.RunDemo()
	},
}

func init() {
	rootCmd.AddCommand(demoCmd)
}
