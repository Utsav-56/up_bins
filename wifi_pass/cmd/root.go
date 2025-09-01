package cmd

import (
	"fmt"
	"os"

	"wifi-manager/core"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wifi",
	Short: "Wi-Fi Password Manager",
	Long: `A modern CLI tool for managing Wi-Fi passwords on Windows.
	
Features:
- View all saved Wi-Fi profiles with passwords
- Generate QR codes for easy sharing
- Interactive table interface with search
- Export profiles to JSON
- Connect to networks and manage profiles`,
	Run: func(cmd *cobra.Command, args []string) {
		// Default action - show current network details
		profile, err := core.GetCurrentProfile()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("SSID: %s\nPassword: %s\n", profile.SSID, profile.Password)
		if profile.Password == "" {
			fmt.Println("(Password empty, try running as Administrator.)")
			return
		}

		fmt.Println("\nQR Code:")
		if qr, err := core.GenerateQR(profile); err == nil {
			fmt.Println(qr)
		} else {
			fmt.Printf("Failed to generate QR: %v\n", err)
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	// Add flags
	rootCmd.PersistentFlags().BoolP("version", "v", false, "Show version information")
}
