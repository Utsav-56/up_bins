package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"wifi-manager/tui"
)

var allCmd = &cobra.Command{
	Use:   "all",
	Short: "Show all Wi-Fi profiles in interactive table",
	Long:  "Display all saved Wi-Fi profiles in an interactive table with search, QR codes, and management features",
	Run: func(cmd *cobra.Command, args []string) {
		m := tui.InitialModel()
		p := tea.NewProgram(m, tea.WithAltScreen())
		
		if _, err := p.Run(); err != nil {
			fmt.Printf("Error running TUI: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(allCmd)
}
