//go:build windows
// +build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
)

// Your Windows-specific code goes here.

// ===== Symlink Logic =====
func CreateSymlink(target, pointer string) error {

	vlog("Your OS is Windows, trying windows way ...")

	// Try native
	vlog("Trying native symlinking...")
	if err := os.Symlink(target, pointer); err == nil {
		vlogSuc("Native symlink creation succeeded")
		return nil
	}

	// Try PowerShell
	vlogErr("Native symlink creation failed, trying with PowerShell...")
	psCmd := exec.Command("powershell", "-Command",
		fmt.Sprintf(`New-Item -ItemType SymbolicLink -Path '%s' -Target '%s'`, pointer, target))
	if err := psCmd.Run(); err == nil {
		vlogSuc("PowerShell symlink creation succeeded")
		return nil
	}

	// Try cmd
	vlogErr("PowerShell symlink creation failed, trying with cmd...")
	cmdCmd := exec.Command("cmd", "/C", "mklink", "/D", pointer, target)
	if err := cmdCmd.Run(); err == nil {
		vlogSuc("cmd symlink creation succeeded")
		return nil
	}

	vlogErr("All symlink creation methods failed, exiting...")
	return fmt.Errorf("failed to create symlink on Windows")
}
