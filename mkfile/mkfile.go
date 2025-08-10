package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"upbin/ufs"
)

type Config struct {
	BaseDir           string
	Ext               string
	Content           string
	Files             []string
	ExcludeFiles      map[string]bool
	ExcludeExtensions map[string]bool
	ExcludeDirs       map[string]bool
}

func parseArgs() (*Config, error) {
	args := os.Args[1:]
	if len(args) == 0 {
		return nil, fmt.Errorf("Usage: mkfile [files...] [--base <dir>] [--ext <ext>] [--content <string>] [--exclude <file>] [--excludeExtensions <ext>] [--excludedir <dir>]")
	}

	cfg := &Config{
		ExcludeFiles:      make(map[string]bool),
		ExcludeExtensions: make(map[string]bool),
		ExcludeDirs:       make(map[string]bool),
	}

	i := 0
	for i < len(args) {
		switch args[i] {
		case "--base":
			i++
			cfg.BaseDir = args[i]
		case "--ext":
			i++
			cfg.Ext = args[i]
			if !strings.HasPrefix(cfg.Ext, ".") {
				cfg.Ext = "." + cfg.Ext
			}
		case "--content":
			i++
			cfg.Content = args[i]
		case "--exclude", "-e":
			i++
			cfg.ExcludeFiles[filepath.Clean(args[i])] = true
		case "--excludeExtensions", "-eext":
			i++
			ext := args[i]
			if !strings.HasPrefix(ext, ".") {
				ext = "." + ext
			}
			cfg.ExcludeExtensions[ext] = true
		case "--excludedir", "-exdir":
			i++
			cfg.ExcludeDirs[filepath.Clean(args[i])] = true
		default:
			cfg.Files = append(cfg.Files, args[i])
		}
		i++
	}

	if len(cfg.Files) == 0 {
		return nil, fmt.Errorf("No files specified")
	}
	return cfg, nil
}

func ensureDirExists(path string) error {
	return os.MkdirAll(path, os.ModePerm)
}

func createFile(path string, content string, cfg *Config) error {
	// Ensure parent dir exists
	if err := ensureDirExists(filepath.Dir(path)); err != nil {
		return err
	}

	// Create or open file
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			return err
		}
	} else {
		// If exists, just append content (optional: skip overwrite)
		if content != "" {
			f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0644)
			if err != nil {
				return err
			}
			defer f.Close()
			if _, err := f.WriteString(content); err != nil {
				return err
			}
		}
	}
	return nil
}

func shouldAddContent(path string, cfg *Config) bool {
	if cfg.Content == "" {
		return false
	}
	name := filepath.Base(path)
	ext := filepath.Ext(path)
	dir := filepath.Dir(path)

	if cfg.ExcludeFiles[name] {
		return false
	}
	if cfg.ExcludeExtensions[ext] {
		return false
	}
	for exdir := range cfg.ExcludeDirs {
		if strings.HasPrefix(filepath.Clean(dir), filepath.Clean(exdir)) {
			return false
		}
	}
	return true
}

func main() {
	cfg, err := parseArgs()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	for _, f := range cfg.Files {
		path := f

		exists, err := ufs.Exists(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed: %s (%v)\n", path, err)
			continue
		}

		if exists {
			fmt.Printf("Exists: %s\n", path)
			continue
		}

		if cfg.BaseDir != "" {
			path = filepath.Join(cfg.BaseDir, f)
		}
		if cfg.Ext != "" && filepath.Ext(path) == "" {
			path += cfg.Ext
		}
		path = filepath.Clean(path)

		content := ""
		if shouldAddContent(path, cfg) {
			content = cfg.Content
		}

		if err := createFile(path, content, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Failed: %s (%v)\n", path, err)
			continue
		}
		fmt.Printf("Created: %s\n", path)
	}
}
