package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

const version = "v1.0.0"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Long:  "Display the current version of the Wi-Fi Password Manager",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Wi-Fi Password Manager %s\n", version)
		fmt.Println("A modern CLI tool for managing Wi-Fi passwords on Windows")
		fmt.Println("Built with ❤️ using Go, Cobra, and Bubble Tea")
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
