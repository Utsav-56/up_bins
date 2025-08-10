//go:build !windows
// +build !windows

package main

import (
	"os"
	"runtime"
)

// CreateSymlink creates a symbolic link from oldname to newname.
// This function is only compiled on non-Windows OS.
func CreateSymlink(oldname, newname string) error {

	vlog("Your os is %s , trying unix way ...", runtime.GOOS)
	return os.Symlink(oldname, newname)
}
