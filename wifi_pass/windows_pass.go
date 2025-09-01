//go:build windows

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

const (
	QR_WIDTH  = 5 // width of QR (characters in terminal)
	QR_HEIGHT = 5 // height of QR (characters in terminal)
)

type wifiInfo struct {
	SSID string `json:"ssid"`
	Pass string `json:"pass"`
}

// get_all_ssid retrieves all saved Wi-Fi profiles on the system
func get_all_ssid() ([]string, error) {
	ps := `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$profiles = netsh wlan show profiles | 
  Select-String 'All User Profile\s*:\s*(.+)' | 
  ForEach-Object { $_.Matches.Groups[1].Value.Trim() }
$profiles | ConvertTo-Json
`
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get Wi-Fi profiles: %v\n%s", err, string(out))
	}

	var profiles []string
	if err := json.Unmarshal(out, &profiles); err != nil {
		// Handle single profile case (PowerShell returns string instead of array)
		var singleProfile string
		if err := json.Unmarshal(out, &singleProfile); err != nil {
			return nil, fmt.Errorf("failed to parse profiles JSON: %v\nraw: %s", err, string(out))
		}
		profiles = []string{singleProfile}
	}

	return profiles, nil
}

// get_current_ssid retrieves the SSID of the currently connected Wi-Fi network
func get_current_ssid() (string, error) {
	ps := `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$ssid = (netsh wlan show interfaces |
  Where-Object { $_ -match '^\s*SSID\s*:\s*(.+)$' } |
  ForEach-Object { $Matches[1].Trim() } |
  Select-Object -First 1)

if (-not $ssid) { throw "SSID not found (are you connected to Wi-Fi?)" }
$ssid
`
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get current SSID: %v\n%s", err, string(out))
	}

	ssid := strings.TrimSpace(string(out))
	if ssid == "" {
		return "", fmt.Errorf("SSID not found (are you connected to Wi-Fi?)")
	}

	return ssid, nil
}

// get_pass_for retrieves the password for a specific Wi-Fi SSID
func get_pass_for(ssid string) (string, error) {
	ps := fmt.Sprintf(`
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$pass = (netsh wlan show profile name="%s" key=clear |
  Select-String 'Key Content' |
  ForEach-Object { ($_ -split ':',2)[1].Trim() } |
  Select-Object -First 1)
$pass
`, ssid)

	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get password for SSID '%s': %v\n%s", ssid, err, string(out))
	}

	return strings.TrimSpace(string(out)), nil
}

// get_wifi_security_type retrieves the security type for a specific SSID
func get_wifi_security_type(ssid string) (string, error) {
	ps := fmt.Sprintf(`
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$security = (netsh wlan show profile name="%s" |
  Select-String 'Authentication\s*:\s*(.+)' |
  ForEach-Object { $_.Matches.Groups[1].Value.Trim() } |
  Select-Object -First 1)
$security
`, ssid)

	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get security type for SSID '%s': %v", ssid, err)
	}

	return strings.TrimSpace(string(out)), nil
}

// delete_wifi_profile removes a saved Wi-Fi profile
func delete_wifi_profile(ssid string) error {
	ps := fmt.Sprintf(`netsh wlan delete profile name="%s"`, ssid)
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to delete profile '%s': %v\n%s", ssid, err, string(out))
	}
	return nil
}

// export_wifi_profiles exports all Wi-Fi profiles to a specified folder
func export_wifi_profiles(folder string) error {
	ps := fmt.Sprintf(`netsh wlan export profile folder="%s" key=clear`, folder)
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to export profiles: %v\n%s", err, string(out))
	}
	return nil
}

// getWifiPass retrieves current Wi-Fi SSID and password using the modular functions
func getWifiPass() (*wifiInfo, error) {
	ssid, err := get_current_ssid()
	if err != nil {
		return nil, err
	}

	password, err := get_pass_for(ssid)
	if err != nil {
		return nil, err
	}

	return &wifiInfo{
		SSID: ssid,
		Pass: password,
	}, nil
}

// showQR prints QR code in terminal
func showQR(info *wifiInfo) error {
	qrString := fmt.Sprintf("WIFI:T:WPA;S:%s;P:%s;;", info.SSID, info.Pass)
	qr, err := qrcode.New(qrString, qrcode.Medium)
	if err != nil {
		return err
	}

	qr.DisableBorder = false
	ascii := qr.ToSmallString(false)
	fmt.Println(ascii)
	return nil
}

// showAllProfilesWithPasswords displays all saved profiles with their passwords
func showAllProfilesWithPasswords() error {
	profiles, err := get_all_ssid()
	if err != nil {
		return err
	}

	fmt.Printf("Found %d saved Wi-Fi profiles:\n\n", len(profiles))

	for i, profile := range profiles {
		fmt.Printf("SSID:: %s\n", profile)

		password, err := get_pass_for(profile)
		if err != nil {
			fmt.Printf("Pass:: [Error retrieving password: %v]\n", err)
		} else if password == "" {
			fmt.Printf("Pass:: [Empty - run as Administrator for passwords]\n")
		} else {
			fmt.Printf("Pass:: %s\n", password)
		}

		if i < len(profiles)-1 {
			fmt.Println("\n====================")
		}
		fmt.Println()
	}

	return nil
}

// showHelp displays usage information
func showHelp() {
	fmt.Println("Wi-Fi Password Manager")
	fmt.Println("Usage: wifi [option]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -pass          Show only password of current network")
	fmt.Println("  -?             Show all details (SSID, password, QR code)")
	fmt.Println("  -ssid          Show only current SSID")
	fmt.Println("  -qr            Show only QR code")
	fmt.Println("  -all           Show all saved profiles with passwords")
	fmt.Println("  -list          Show only list of saved profile names")
	fmt.Println("  -get <ssid>    Get password for specific SSID")
	fmt.Println("  -delete <ssid> Delete a saved Wi-Fi profile")
	fmt.Println("  -export <path> Export all profiles to specified folder")
	fmt.Println("  -security      Show security type of current network")
	fmt.Println("  -info          Show detailed info about current connection")
	fmt.Println("  -help          Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  wifi -get \"MyNetwork\"")
	fmt.Println("  wifi -delete \"OldNetwork\"")
	fmt.Println("  wifi -export \"C:\\WiFiBackup\"")
}

func main() {
	args := os.Args

	if len(args) < 2 {
		// Default action - show current network details
		info, err := getWifiPass()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defaultAction(info)
		return
	}

	switch args[1] {
	case "-pass":
		info, err := getWifiPass()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("%s\n", info.Pass)
		if info.Pass == "" {
			fmt.Println("(Password empty, try running as Administrator.)")
		}

	case "-?":
		info, err := getWifiPass()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("SSID: %s\n", info.SSID)
		fmt.Printf("Password: %s\n", info.Pass)
		if info.Pass == "" {
			fmt.Println("(Password empty, try running as Administrator.)")
		} else {
			fmt.Println("\nQR Code:")
			if err := showQR(info); err != nil {
				fmt.Println("Failed to generate QR:", err)
			}
		}

	case "-ssid":
		ssid, err := get_current_ssid()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("%s\n", ssid)

	case "-qr":
		info, err := getWifiPass()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		if info.Pass == "" {
			fmt.Println("Cannot generate QR code: Password empty (try running as Administrator)")
			return
		}
		if err := showQR(info); err != nil {
			fmt.Println("Failed to generate QR:", err)
		}

	case "-all":
		if err := showAllProfilesWithPasswords(); err != nil {
			fmt.Println("Error:", err)
		}

	case "-list":
		profiles, err := get_all_ssid()
		if err != nil {
			fmt.Println("Error getting profiles:", err)
			return
		}
		fmt.Println("Saved Wi-Fi profiles:")
		for i, profile := range profiles {
			fmt.Printf("%d. %s\n", i+1, profile)
		}

	case "-get":
		if len(args) < 3 {
			fmt.Println("Usage: wifi -get <ssid>")
			return
		}
		password, err := get_pass_for(args[2])
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		if password == "" {
			fmt.Printf("Password for '%s': [Empty - try running as Administrator]\n", args[2])
		} else {
			fmt.Printf("Password for '%s': %s\n", args[2], password)
		}

	case "-delete":
		if len(args) < 3 {
			fmt.Println("Usage: wifi -delete <ssid>")
			return
		}
		if err := delete_wifi_profile(args[2]); err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("Successfully deleted profile: %s\n", args[2])

	case "-export":
		if len(args) < 3 {
			fmt.Println("Usage: wifi -export <folder_path>")
			return
		}
		if err := export_wifi_profiles(args[2]); err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("Successfully exported profiles to: %s\n", args[2])

	case "-security":
		ssid, err := get_current_ssid()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		security, err := get_wifi_security_type(ssid)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Printf("Security type for '%s': %s\n", ssid, security)

	case "-info":
		info, err := getWifiPass()
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		security, _ := get_wifi_security_type(info.SSID)

		fmt.Printf("Current Wi-Fi Connection Details:\n")
		fmt.Printf("SSID: %s\n", info.SSID)
		fmt.Printf("Password: %s\n", info.Pass)
		fmt.Printf("Security: %s\n", security)
		if info.Pass == "" {
			fmt.Println("(Password empty, try running as Administrator.)")
		}

	case "-help", "--help", "-h":
		showHelp()

	default:
		if strings.HasPrefix(args[1], "-") {
			fmt.Printf("Unknown option: %s\n", args[1])
			fmt.Println("Use 'wifi -help' for usage information.")
		} else {
			// Treat as SSID name for password lookup
			password, err := get_pass_for(args[1])
			if err != nil {
				fmt.Println("Error:", err)
				return
			}
			if password == "" {
				fmt.Printf("Password for '%s': [Empty - try running as Administrator]\n", args[1])
			} else {
				fmt.Printf("Password for '%s': %s\n", args[1], password)
			}
		}
	}
}

func defaultAction(info *wifiInfo) {
	fmt.Printf("SSID: %s\nPassword: %s\n", info.SSID, info.Pass)
	if info.Pass == "" {
		fmt.Println("(Password empty, try running as Administrator.)")
		return
	}

	fmt.Println("\nQR Code:")
	showQR(info)
}
