//go:build !windows
// +build !windows

package main

import (
	"os"
	"path/filepath"
)

func ResolvePath(path string) (string, error) {
	// EvalSymlinks will:
	// - Return target if path is a symlink
	// - Return original path if not a symlink
	return filepath.EvalSymlinks(path)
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
		if err != nil {
			return path, isLink, err
		}
	}
	return resolved, isLink, nil
}
