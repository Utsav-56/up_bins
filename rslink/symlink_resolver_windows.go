//go:build windows
// +build windows

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func ResolvePath(path string) (string, error) {

	// First try Go's own resolver (works for symlinks and most junctions)
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		return resolved, nil
	}

	// Check if it's a junction using PowerShell
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		`(Get-Item -LiteralPath "`+path+`").Target`)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err == nil {
		target := strings.TrimSpace(out.String())
		if target != "" {
			return target, nil
		}
	}

	// If still nothing, return the original path
	return filepath.Abs(path)
}

func ResolvePathWithCheck(path string) (string, bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return path, false, err
	}

	isLink := info.Mode()&os.ModeSymlink != 0
	resolved := path

	if isLink {
		resolved, err = filepath.EvalSymlinks(path)
		if err == nil {
			return resolved, true, nil
		}
	}

	// Check for junction via PowerShell
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		`$t = (Get-Item -LiteralPath "`+path+`").Target; if ($t) { Write-Output $t }`)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err == nil {
		target := strings.TrimSpace(out.String())
		if target != "" {
			return target, true, nil
		}
	}

	// No link/junction found
	return resolved, isLink, nil
}
