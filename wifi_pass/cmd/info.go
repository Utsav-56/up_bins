package cmd

import (
	"fmt"
	"os"

	"wifi-manager/core"

	"github.com/spf13/cobra"
)

var passCmd = &cobra.Command{
	Use:   "pass [ssid]",
	Short: "Show password for Wi-Fi network",
	Long:  "Display the password for the current or specified Wi-Fi network",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var ssid string
		var err error

		if len(args) > 0 {
			ssid = args[0]
		} else {
			ssid, err = core.GetCurrentSSID()
			if err != nil {
				fmt.Printf("Error getting current SSID: %v\n", err)
				os.Exit(1)
			}
		}

		password, err := core.GetPasswordFor(ssid)
		if err != nil {
			fmt.Printf("Error getting password for '%s': %v\n", ssid, err)
			os.Exit(1)
		}

		if password == "" {
			fmt.Printf("Password for '%s': [Empty - try running as Administrator]\n", ssid)
		} else {
			fmt.Printf("%s\n", password)
		}
	},
}

var ssidCmd = &cobra.Command{
	Use:   "ssid",
	Short: "Show current SSID",
	Long:  "Display the SSID of the currently connected Wi-Fi network",
	Run: func(cmd *cobra.Command, args []string) {
		ssid, err := core.GetCurrentSSID()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("%s\n", ssid)
	},
}

var qrCmd = &cobra.Command{
	Use:   "qr [ssid]",
	Short: "Show QR code for Wi-Fi network",
	Long:  "Generate and display a QR code for the current or specified Wi-Fi network",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var profile *core.WifiProfile
		var err error

		if len(args) > 0 {
			ssid := args[0]
			password, err := core.GetPasswordFor(ssid)
			if err != nil {
				fmt.Printf("Error getting password for '%s': %v\n", ssid, err)
				os.Exit(1)
			}
			security, _ := core.GetSecurityType(ssid)
			profile = &core.WifiProfile{
				SSID:     ssid,
				Password: password,
				Security: security,
			}
		} else {
			profile, err = core.GetCurrentProfile()
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				os.Exit(1)
			}
		}

		if profile.Password == "" {
			fmt.Println("Cannot generate QR code: Password empty (try running as Administrator)")
			return
		}

		qr, err := core.GenerateQR(profile)
		if err != nil {
			fmt.Printf("Failed to generate QR: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("QR Code for %s:\n%s\n", profile.SSID, qr)
	},
}

func init() {
	rootCmd.AddCommand(passCmd)
	rootCmd.AddCommand(ssidCmd)
	rootCmd.AddCommand(qrCmd)
}
