package cmd

import (
	"fmt"
	"os"

	"wifi-manager/core"

	"github.com/spf13/cobra"
)

var currentCmd = &cobra.Command{
	Use:   "current",
	Short: "Show current Wi-Fi connection details",
	Long:  "Display detailed information about the currently connected Wi-Fi network",
	Run: func(cmd *cobra.Command, args []string) {
		profile, err := core.GetCurrentProfile()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Current Wi-Fi Connection:\n")
		fmt.Printf("SSID: %s\n", profile.SSID)
		fmt.Printf("Password: %s\n", profile.Password)
		fmt.Printf("Security: %s\n", profile.Security)
		
		if profile.Password == "" {
			fmt.Println("(Password empty, try running as Administrator.)")
		}
	},
}

func init() {
	rootCmd.AddCommand(currentCmd)
}
