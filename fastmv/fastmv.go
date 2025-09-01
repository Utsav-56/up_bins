package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"upbin/ulog"
)

var verbose = true

func usage() {
	fmt.Println(`fastmv - Fast concurrent file mover with cross-device support
Usage:
  fastmv [-s] <source> <destination>
  fastmv <source> <destination> [-s]

Options:
  -s    Silent mode (disable verbose logging)
  -h, -? Show this help message

Notes:
- Moves files/directories recursively
- Uses fast rename if on same drive, else falls back to copy+delete
- Prints total elapsed time`)
}

func parseArgs() (src, dst string, err error) {
	args := os.Args[1:]
	if len(args) == 1 && (args[0] == "-h" || args[0] == "-?") {
		usage()
		os.Exit(0)
	}

	if len(args) < 2 || len(args) > 3 {
		return "", "", fmt.Errorf("invalid usage")
	}

	// Handle silent flag
	if args[0] == "-s" {
		verbose = false
		args = args[1:]
	} else if args[len(args)-1] == "-s" {
		verbose = false
		args = args[:len(args)-1]
	}

	if len(args) != 2 {
		return "", "", fmt.Errorf("source and destination must be specified")
	}

	return filepath.Clean(args[0]), filepath.Clean(args[1]), nil
}

func isSameDrive(src, dst string) bool {
	if runtime.GOOS != "windows" {
		return true
	}
	srcDrive := strings.ToUpper(filepath.VolumeName(src))
	dstDrive := strings.ToUpper(filepath.VolumeName(dst))
	return srcDrive == dstDrive
}

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	if err := os.MkdirAll(filepath.Dir(dst), os.ModePerm); err != nil {
		return err
	}

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return err
	}

	// Copy permissions
	info, err := srcFile.Stat()
	if err == nil {
		os.Chmod(dst, info.Mode())
	}

	return nil
}

func movePath(src, dst string, sameDrive bool) error {
	if verbose {
		ulog.LogWarning(fmt.Sprintf("moving %s into %s", src, dst))
	}

	if sameDrive {
		// Fast rename path
		if err := os.MkdirAll(filepath.Dir(dst), os.ModePerm); err != nil {
			return err
		}
		if err := os.Rename(src, dst); err == nil {
			if verbose {
				ulog.LogSuccess(fmt.Sprintf("success moving %s", dst))
			}
			return nil
		} else {
			// Rename failed on same drive (rare), fallback to copy+delete
			if verbose {
				ulog.LogWarning(fmt.Sprintf("rename failed on same drive, fallback to copy+delete: %v", err))
			}
		}
	}

	// Cross-drive or fallback copy+delete
	if err := copyFile(src, dst); err != nil {
		return fmt.Errorf("copy failed: %w", err)
	}
	if err := os.RemoveAll(src); err != nil {
		return fmt.Errorf("remove source failed: %w", err)
	}

	if verbose {
		ulog.LogSuccess(fmt.Sprintf("success moving %s", dst))
	}
	return nil
}

func main() {
	start := time.Now()

	src, dst, err := parseArgs()
	if err != nil {
		ulog.LogError(err.Error())
		os.Exit(1)
	}

	if _, err := os.Stat(src); err != nil {
		ulog.LogError(fmt.Sprintf("source not found: %v", err))
		os.Exit(1)
	}

	// Always move src as a subfolder into dst
	dstInfo, err := os.Stat(dst)
	if err != nil {
		ulog.LogError(fmt.Sprintf("destination not found: %v", err))
		os.Exit(1)
	}
	if !dstInfo.IsDir() {
		ulog.LogError("destination must be a directory")
		os.Exit(1)
	}

	finalDst := filepath.Join(dst, filepath.Base(src))
	// If final destination already exists, warn and exit
	if _, err := os.Stat(finalDst); err == nil {
		ulog.LogError(fmt.Sprintf("destination %s already exists", finalDst))
		os.Exit(1)
	}

	sameDrive := isSameDrive(src, dst)
	if sameDrive {
		// Just rename the folder or file
		if verbose {
			ulog.LogSuccess("Source and destination are on the same drive, using fast rename.")
		}
		if err := os.Rename(src, finalDst); err != nil {
			ulog.LogError(fmt.Sprintf("rename failed: %v", err))
			os.Exit(1)
		}
		fmt.Printf("Time taken: %v\n", time.Since(start))
		return
	}

	// If not same drive, do recursive copy+delete
	if verbose {
		ulog.LogWarning("Source and destination are on different drives, copy+delete fallback will be used")
	}

	// Directory move: walk source, create dirs in finalDst, move files concurrently
	var moveJobs []struct {
		src string
		dst string
	}

	err = filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		targetPath := filepath.Join(finalDst, rel)

		if info.IsDir() {
			// Create directory at destination
			if err := os.MkdirAll(targetPath, os.ModePerm); err != nil {
				return err
			}
		} else {
			moveJobs = append(moveJobs, struct {
				src string
				dst string
			}{path, targetPath})
		}
		return nil
	})
	if err != nil {
		ulog.LogError(fmt.Sprintf("error walking source: %v", err))
		os.Exit(1)
	}

	workerCount := runtime.NumCPU() * 3
	jobsChan := make(chan struct {
		src string
		dst string
	}, len(moveJobs))

	var wg sync.WaitGroup
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobsChan {
				if err := movePath(job.src, job.dst, false); err != nil {
					ulog.LogError(fmt.Sprintf("failed to move %s: %v", job.src, err))
				}
			}
		}()
	}

	for _, job := range moveJobs {
		jobsChan <- job
	}
	close(jobsChan)
	wg.Wait()

	// Remove the source directory after all moves
	if err := os.RemoveAll(src); err != nil {
		ulog.LogError(fmt.Sprintf("failed to remove source directory %s: %v", src, err))
	}

	fmt.Printf("Time taken: %v\n", time.Since(start))
}
