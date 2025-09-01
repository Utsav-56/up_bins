//go:build windows

package core

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"sync"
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

// GetAllProfiles retrieves detailed information for all Wi-Fi profiles using concurrent processing
func GetAllProfiles() ([]WifiProfile, error) {
	ssids, err := GetAllSSIDs()
	if err != nil {
		return nil, err
	}

	// Use the super-optimized batch version for best performance
	return GetAllProfilesBatch(ssids)
}

// GetAllProfilesBatch - Ultra-optimized version using batch PowerShell operations
func GetAllProfilesBatch(ssids []string) ([]WifiProfile, error) {
	if len(ssids) == 0 {
		return []WifiProfile{}, nil
	}

	// Process in batches to avoid command line length limits
	batchSize := 5
	var allProfiles []WifiProfile
	
	for i := 0; i < len(ssids); i += batchSize {
		end := i + batchSize
		if end > len(ssids) {
			end = len(ssids)
		}
		
		batch := ssids[i:end]
		profiles, err := processBatch(batch)
		if err != nil {
			// Fallback to concurrent processing for this batch
			profiles, _ = GetAllProfilesConcurrent(batch)
		}
		
		allProfiles = append(allProfiles, profiles...)
	}
	
	return allProfiles, nil
}

// processBatch processes a batch of SSIDs in a single PowerShell call
func processBatch(ssids []string) ([]WifiProfile, error) {
	if len(ssids) == 0 {
		return []WifiProfile{}, nil
	}

	// Build PowerShell script to get all profile info in one call
	psScript := `
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$profiles = @()
`
	
	for _, ssid := range ssids {
		psScript += fmt.Sprintf(`
try {
    $profile = @{ssid='%s'; password=''; security=''}
    
    # Get password
    $pass = (netsh wlan show profile name="%s" key=clear 2>$null |
      Select-String 'Key Content' |
      ForEach-Object { ($_ -split ':',2)[1].Trim() } |
      Select-Object -First 1)
    if ($pass) { $profile.password = $pass }
    
    # Get security
    $security = (netsh wlan show profile name="%s" 2>$null |
      Select-String 'Authentication\s*:\s*(.+)' |
      ForEach-Object { $_.Matches.Groups[1].Value.Trim() } |
      Select-Object -First 1)
    if ($security) { $profile.security = $security }
    
    $profiles += $profile
} catch {
    $profiles += @{ssid='%s'; password=''; security=''}
}
`, ssid, ssid, ssid, ssid)
	}
	
	psScript += `
$profiles | ConvertTo-Json
`

	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", psScript)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("batch processing failed: %v", err)
	}

	// Parse the JSON response
	var rawProfiles []map[string]interface{}
	if err := json.Unmarshal(out, &rawProfiles); err != nil {
		// Handle single profile case
		var singleProfile map[string]interface{}
		if err := json.Unmarshal(out, &singleProfile); err != nil {
			return nil, fmt.Errorf("failed to parse batch JSON: %v", err)
		}
		rawProfiles = []map[string]interface{}{singleProfile}
	}

	// Convert to WifiProfile structs
	var profiles []WifiProfile
	for _, raw := range rawProfiles {
		profile := WifiProfile{}
		if ssid, ok := raw["ssid"].(string); ok {
			profile.SSID = ssid
		}
		if password, ok := raw["password"].(string); ok {
			profile.Password = password
		}
		if security, ok := raw["security"].(string); ok {
			profile.Security = security
		}
		profiles = append(profiles, profile)
	}

	return profiles, nil
}

// GetAllProfilesConcurrent fetches profile information concurrently for better performance
func GetAllProfilesConcurrent(ssids []string) ([]WifiProfile, error) {
	if len(ssids) == 0 {
		return []WifiProfile{}, nil
	}

	// Create channels for work distribution and results
	type profileJob struct {
		ssid  string
		index int
	}

	type profileResult struct {
		profile WifiProfile
		index   int
		err     error
	}

	// Create worker pool - use up to 10 workers to avoid overwhelming the system
	maxWorkers := 10
	if len(ssids) < maxWorkers {
		maxWorkers = len(ssids)
	}

	jobs := make(chan profileJob, len(ssids))
	results := make(chan profileResult, len(ssids))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				profile := WifiProfile{SSID: job.ssid}
				
				// Fetch password and security info concurrently for this profile
				var passwordWg sync.WaitGroup
				passwordWg.Add(2)
				
				go func() {
					defer passwordWg.Done()
					if password, err := GetPasswordFor(job.ssid); err == nil {
						profile.Password = password
					}
				}()
				
				go func() {
					defer passwordWg.Done()
					if security, err := GetSecurityType(job.ssid); err == nil {
						profile.Security = security
					}
				}()
				
				passwordWg.Wait()
				
				results <- profileResult{
					profile: profile,
					index:   job.index,
					err:     nil,
				}
			}
		}()
	}

	// Send jobs to workers
	go func() {
		defer close(jobs)
		for i, ssid := range ssids {
			jobs <- profileJob{ssid: ssid, index: i}
		}
	}()

	// Close results channel when all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results and maintain original order
	profiles := make([]WifiProfile, len(ssids))
	for result := range results {
		if result.err != nil {
			// Continue processing even if individual profiles fail
			profiles[result.index] = WifiProfile{SSID: ssids[result.index]}
		} else {
			profiles[result.index] = result.profile
		}
	}

	return profiles, nil
}

// GetAllProfilesSequential - keep the original sequential version as fallback
func GetAllProfilesSequential() ([]WifiProfile, error) {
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
