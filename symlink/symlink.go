package main

import (
	"fmt"
	"os"
	"path/filepath"
	"upbin/ufs"
	"upbin/ulog"
)

var doVerboseLogging bool

func vlog(format string, args ...interface{}) {
	if doVerboseLogging {
		ulog.LogInfo(fmt.Sprintf(format, args...))
	}
}

func vlogSuc(format string, args ...interface{}) {
	if doVerboseLogging {
		ulog.LogSuccess(fmt.Sprintf(format, args...))
	}
}

func vlogErr(format string, args ...interface{}) {
	if doVerboseLogging {
		ulog.LogError(fmt.Sprintf(format, args...))
	}
}

func DetermineLinkAndTarget(a, b string) (link, target string, err error) {
	aExists, err := ufs.Exists(a)
	if err != nil {
		return "", "", err
	}
	bExists, err := ufs.Exists(b)
	if err != nil {
		return "", "", err
	}

	switch {
	case !aExists && !bExists:
		return a, b, nil
	case aExists && !bExists:
		return b, a, nil
	case !aExists && bExists:
		return a, b, nil
	}

	aEmpty, _ := ufs.IsEmpty(a)
	bEmpty, _ := ufs.IsEmpty(b)

	switch {
	case aEmpty && !bEmpty:
		return a, b, nil
	case !aEmpty && bEmpty:
		return b, a, nil
	}

	return "", "", fmt.Errorf("both paths exist and are non-empty, cannot determine link automatically")
}

func parseArgs() (src, dest string, verbose bool, err error) {
	args := os.Args[1:]
	if len(args) < 2 || len(args) > 3 {
		return "", "", false, fmt.Errorf("Usage: symlink [-v] <path1> <path2>")
	}

	switch len(args) {
	case 3:
		if args[0] == "-v" || args[0] == "--verbose" {
			return args[1], args[2], true, nil
		}
		if args[2] == "-v" || args[2] == "--verbose" {
			return args[0], args[1], true, nil
		}
		return "", "", false, fmt.Errorf("Verbose flag must be first or last argument")
	case 2:
		return args[0], args[1], false, nil
	}
	return "", "", false, fmt.Errorf("Unexpected argument pattern")
}

func main() {
	path1, path2, verbose, err := parseArgs()
	if err != nil {
		ulog.LogError(err.Error())
		os.Exit(1)
	}
	doVerboseLogging = verbose

	if path1 == path2 {
		ulog.LogError("Paths must be different")
		os.Exit(1)
	}

	if path1 == "" || path2 == "" {
		ulog.LogError("Paths cannot be empty")
		os.Exit(1)
	}

	path1, path2 = filepath.Clean(path1), filepath.Clean(path2)

	vlog("Path 1: %s", path1)
	vlog("Path 2: %s", path2)

	vlog("Determining link and target...")
	link, target, err := DetermineLinkAndTarget(path1, path2)
	if err != nil {
		ulog.LogError(err.Error())
		os.Exit(1)
	}

	vlog("Link: %s", link)
	vlog("Target: %s", target)

	vlog("Creating symlink...")
	if err := CreateSymlink(target, link); err != nil {
		ulog.LogError(err.Error())
		os.Exit(1)
	}

	ulog.LogSuccess(fmt.Sprintf("Symlink created :: %s <======> %s", target, link))
}
