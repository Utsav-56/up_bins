package ufs

import (
	"io"
	"os"
	"path/filepath"
)

// ===== File Helpers =====
func Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func IsEmpty(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if info.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return false, err
		}
		return len(entries) == 0, nil
	}
	return info.Size() == 0, nil
}

func IsDir(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return info.IsDir(), nil
}

// GetDir returns the parent directory's absolute path
func GetDir(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.Dir(abs), nil
}

// Mkall creates all directories in the given path
func Mkall(path string) error {
	return os.MkdirAll(path, os.ModePerm)
}

// Mkfile creates all parent directories and then creates the file
func Mkfile(path string) (*os.File, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return nil, err
	}
	return os.Create(path)
}

// Abs returns the absolute path
func Abs(path string) (string, error) {
	return filepath.Abs(path)
}

// Move moves a file or directory from src to dst
func Move(src, dst string) error {
	return os.Rename(src, dst)
}

// Copy copies a file from src to dst
func Copy(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := Mkfile(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
