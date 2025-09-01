//go:build windows

package core

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type WifiProfile struct {
	SSID     string `json:"ssid"`
	Password string `json:"password"`
	Security string `json:"security"`
}

// GetAllSSIDs retrieves all saved Wi-Fi profiles on the system
func GetAllSSIDs() ([]string, error) {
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
		// Handle single profile case
		var singleProfile string
		if err := json.Unmarshal(out, &singleProfile); err != nil {
			return nil, fmt.Errorf("failed to parse profiles JSON: %v\nraw: %s", err, string(out))
		}
		profiles = []string{singleProfile}
	}

	return profiles, nil
}

// GetCurrentSSID retrieves the SSID of the currently connected Wi-Fi network
func GetCurrentSSID() (string, error) {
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

// GetPasswordFor retrieves the password for a specific Wi-Fi SSID
func GetPasswordFor(ssid string) (string, error) {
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

// GetSecurityType retrieves the security type for a specific SSID
func GetSecurityType(ssid string) (string, error) {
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

// DeleteProfile removes a saved Wi-Fi profile
func DeleteProfile(ssid string) error {
	ps := fmt.Sprintf(`netsh wlan delete profile name="%s"`, ssid)
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to delete profile '%s': %v\n%s", ssid, err, string(out))
	}
	return nil
}

// ConnectToNetwork attempts to connect to a specific Wi-Fi network
func ConnectToNetwork(ssid string) error {
	ps := fmt.Sprintf(`netsh wlan connect name="%s"`, ssid)
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to connect to '%s': %v\n%s", ssid, err, string(out))
	}
	return nil
}

// ExportProfiles exports all Wi-Fi profiles to a specified folder
func ExportProfiles(folder string) error {
	ps := fmt.Sprintf(`netsh wlan export profile folder="%s" key=clear`, folder)
	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to export profiles: %v\n%s", err, string(out))
	}
	return nil
}

// GetAllProfiles retrieves detailed information for all Wi-Fi profiles
func GetAllProfiles() ([]WifiProfile, error) {
	ssids, err := GetAllSSIDs()
	if err != nil {
		return nil, err
	}

	var profiles []WifiProfile
	for _, ssid := range ssids {
		password, _ := GetPasswordFor(ssid)
		security, _ := GetSecurityType(ssid)
		
		profiles = append(profiles, WifiProfile{
			SSID:     ssid,
			Password: password,
			Security: security,
		})
	}

	return profiles, nil
}

// GetCurrentProfile retrieves detailed information for the current Wi-Fi connection
func GetCurrentProfile() (*WifiProfile, error) {
	ssid, err := GetCurrentSSID()
	if err != nil {
		return nil, err
	}

	password, err := GetPasswordFor(ssid)
	if err != nil {
		return nil, err
	}

	security, _ := GetSecurityType(ssid)

	return &WifiProfile{
		SSID:     ssid,
		Password: password,
		Security: security,
	}, nil
}
