package main

import (
	"fmt"
	"os"
	"path/filepath"
	"upbin/ulog"
)

var (
	showBoolean bool
	showVerbose bool
)

// parseArgs parses command-line args according to the custom flag rules.
func parseArgs() (path string, err error) {
	args := os.Args[1:]
	if len(args) == 0 || len(args) > 2 {
		return "", fmt.Errorf("Usage: rslink [?, -is, --is, ?v, -?v] <path>")
	}

	// Flag mode
	if args[0] == "?" || args[0] == "-is" || args[0] == "--is" {
		if len(args) != 2 {
			return "", fmt.Errorf("Flag %q requires a <path>", args[0])
		}
		showBoolean = true
		return args[1], nil
	}

	if args[0] == "?v" || args[0] == "-?v" {
		if len(args) != 2 {
			return "", fmt.Errorf("Flag %q requires a <path>", args[0])
		}
		showBoolean = true
		showVerbose = true
		return args[1], nil
	}

	// Invalid combined isv flag
	if args[0] == "--isv" || args[0] == "-isv" {
		return "", fmt.Errorf("Invalid flag: %q", args[0])
	}

	// Normal mode: no special flag
	if len(args) == 1 {
		return args[0], nil
	}

	return "", fmt.Errorf("Invalid flag or too many arguments")
}

func main() {
	path, err := parseArgs()
	if err != nil {
		ulog.LogError(err.Error())
		os.Exit(1)
	}

	path = filepath.Clean(path)

	resolved, isLink, err := ResolvePathWithCheck(path)
	if err != nil {
		ulog.LogError(err.Error())
		os.Exit(1)
	}

	// Absolute path guarantee
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		ulog.LogError(err.Error())
		os.Exit(1)
	}

	if showBoolean {
		if showVerbose {
			fmt.Printf("%s :: %t ==> %s\n", path, isLink, resolved)
		} else {
			fmt.Println(isLink)
		}
		return
	}

	ulog.LogSuccess(fmt.Sprintf("Resolved path: %s", resolved))
}
