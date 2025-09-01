package cmd

import (
	"fmt"
	"os"

	"wifi-manager/core"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete <ssid>",
	Short: "Delete a Wi-Fi profile",
	Long:  "Remove a saved Wi-Fi profile from the system",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ssid := args[0]
		if err := core.DeleteProfile(ssid); err != nil {
			fmt.Printf("Error deleting profile '%s': %v\n", ssid, err)
			os.Exit(1)
		}
		fmt.Printf("Successfully deleted profile: %s\n", ssid)
	},
}

var connectCmd = &cobra.Command{
	Use:   "connect <ssid>",
	Short: "Connect to a Wi-Fi network",
	Long:  "Attempt to connect to a specified Wi-Fi network",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		ssid := args[0]
		if err := core.ConnectToNetwork(ssid); err != nil {
			fmt.Printf("Error connecting to '%s': %v\n", ssid, err)
			os.Exit(1)
		}
		fmt.Printf("Attempting to connect to %s...\n", ssid)
	},
}

var exportCmd = &cobra.Command{
	Use:   "export [path]",
	Short: "Export Wi-Fi profiles",
	Long:  "Export all Wi-Fi profiles to a JSON file or system format",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var path string
		if len(args) > 0 {
			path = args[0]
		} else {
			path = "./wifi_profiles"
		}

		jsonExport, _ := cmd.Flags().GetBool("json")
		
		if jsonExport {
			// Export to JSON file
			profiles, err := core.GetAllProfiles()
			if err != nil {
				fmt.Printf("Error getting profiles: %v\n", err)
				os.Exit(1)
			}
			
			// TODO: Implement JSON export to file
			fmt.Printf("Would export %d profiles to %s.json\n", len(profiles), path)
		} else {
			// Export using netsh to folder
			if err := core.ExportProfiles(path); err != nil {
				fmt.Printf("Error exporting profiles: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Successfully exported profiles to: %s\n", path)
		}
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all saved Wi-Fi profiles",
	Long:  "Display a simple list of all saved Wi-Fi profile names",
	Run: func(cmd *cobra.Command, args []string) {
		ssids, err := core.GetAllSSIDs()
		if err != nil {
			fmt.Printf("Error getting profiles: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Saved Wi-Fi profiles (%d):\n", len(ssids))
		for i, ssid := range ssids {
			fmt.Printf("%d. %s\n", i+1, ssid)
		}
	},
}

func init() {
	exportCmd.Flags().BoolP("json", "j", false, "Export to JSON format instead of netsh format")
	
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(connectCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(listCmd)
}
