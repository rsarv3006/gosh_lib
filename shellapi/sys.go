package shellapi

import (
	"os/exec"
	"os"
	"strings"
)

// System information and utilities

// Uptime shows system uptime
func Uptime() (string, error) {
	return RunShell("uptime")
}

// Whoami shows current user
func Whoami() (string, error) {
	return RunShell("whoami")
}

// Date shows current date/time
func Date() (string, error) {
	return RunShell("date")
}

// Hostname shows system hostname
func Hostname() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", err
	}
	return hostname, nil
}

// OS returns kernel name
func OS() (string, error) {
	output, err := exec.Command("uname", "-s").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// Arch returns system architecture
func Arch() (string, error) {
	output, err := exec.Command("uname", "-m").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// Pwd returns working directory
func Pwd() (string, error) {
	wd, err := os.Getwd()
	return wd, err
}

// EnvVar retrieves environment variable
func EnvVar(name string) string {
	return os.Getenv(name)
}

// Getenv returns environment variable with fallback
func Getenv(name, fallback string) string {
	if val := os.Getenv(name); val != "" {
		return val
	}
	return fallback
}

// Export sets environment variable
func ExportEnv(name, value string) string {
	os.Setenv(name, value)
	return name + "=" + value
}

// UnsetEnv removes environment variable
func UnsetEnv(name string) {
	os.Unsetenv(name)
}

// Lsblk lists block devices
func Lsblk() (string, error) {
	return RunShell("lsblk")
}

// Df shows disk usage in human readable format
func Df() (string, error) {
	return RunShell("df", "-h")
}

// Free shows memory usage in human readable format
func Free() (string, error) {
	return RunShell("free", "-h")
}

// Ps lists running processes  
func Ps() (string, error) {
	return RunShell("ps")
}

// Kill terminates a process
func Kill(pid string) (string, error) {
	return RunShell("kill", pid)
}

// KillForce forcefully terminates a process
func KillForce(sig string, pid string) (string, error) {
	return RunShell("kill", sig, pid)
}
