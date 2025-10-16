package shellapi

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Project and build helpers for user configs

// MakeTarget runs a make target
func MakeTarget(target string) (string, error) {
	return RunShell("make", target)
}

// MakeBuild builds the project
func MakeBuild() (string, error) {
	return MakeTarget("build") 
}

// MakeClean cleans the project
func MakeClean() (string, error) {
	return MakeTarget("clean")
}

// MakeTest runs tests
func MakeTest() (string, error) {
	return MakeTarget("test")
}

// RunTests runs tests automatically (build + test)
func RunTests() (string, error) {
	if _, err := MakeBuild(); err != nil {
		return "", err
	}
	return MakeTest()
}

// BuildAndTest builds and tests in one sequence
func BuildAndTest() (string, error) {
	if _, err := MakeBuild(); err != nil {
		return "", err
	}
	if _, err := MakeTest(); err != nil {
		return "", err
	}
	return "built and tested successfully", nil
}

// Project structure helpers
func CreateProjectDir(name string) (string, error) {
	if _, err := MakeDir(name); err != nil {
		return "", err
	}
	return fmt.Sprintf("Created project directory: %s", name), nil
}

// TouchFile creates an empty file or updates timestamp
func TouchFile(filename string) (string, error) {
	return RunShell("touch", filename)
}



// RemoveDir removes a directory
func RemoveDir(dir string) (string, error) {
	return RunShell("rm", "-r", dir)
}

// Check if file exists
func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil
}

// IsDirectory checks if path is a directory
func IsDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// JoinPaths safely joins multiple path components
func JoinPaths(parts ...string) string {
	return filepath.Join(parts...)
}

// Basename returns filename without directory
func Basename(path string) string {
	return filepath.Base(path)
}

// Dirname returns directory without filename
func Dirname(path string) string {
	return filepath.Dir(path)
}

// ExpandUserHome expands ~ to user's home directory
func ExpandUserHome(path string) string {
	if strings.HasPrefix(path, "~/") {
	home := os.Getenv("HOME")
		return filepath.Join(home, path[2:])
	}
	return path
}

// GetScriptDir returns directory where script is located
func GetScriptDir() string {
	path := os.Args[0]
	return filepath.Dir(path)
}
