package shellapi

import (
	"strings"
)

// RunShell executes a command and returns command substitution output
//
// This is the primary interface for executing shell commands from gosh config files.
// It returns a command substitution string that gets processed by the gosh evaluator.
//
// Parameters:
//   name - Command name (e.g., "git", "ls", "docker", "npm")
//   args - Command arguments (e.g., "status", "--color=always", "-la")
//
// Usage Examples:
//   shellapi.RunShell("git", "status")
//   shellapi.RunShell("ls", "--color=always")
//   shellapi.RunShell("env", "GIT_COLOR=always", "git", "status")
//   shellapi.RunShell("npm", "install", "package")
//
// Returns: Command substitution string like "$(git status)" 
//          This string gets processed by gosh when the function result is used
//
// Note: This function does NOT execute the command directly.
//       It returns the command substitution syntax that gosh will process
//       when the function result is displayed or assigned to a variable.
func RunShell(name string, args ...string) (string, error) {
	// Build command line from name and args
	cmdline := name
	for _, arg := range args {
		if strings.Contains(arg, " ") || strings.Contains(arg, "\"") {
			cmdline += " \"" + strings.ReplaceAll(arg, "\"", "\\\"") + "\""
		} else {
			cmdline += " " + arg
		}
	}
	
	// Return command substitution that gosh will process
	return "$(" + cmdline + ")", nil
}

// ExecShell executes a command and returns its output directly
//
// Note: This requires direct access to the system, which would require
// the gosh runtime (spawner, environment, etc.). For now, this provides
// the same interface but uses command substitution under the hood.
//
// In the future, this could be implemented with proper system integration
// when gosh provides access to its runtime components.
func ExecShell(name string, args ...string) (string, error) {
	// For now, use the same approach as RunShell
	// In the future, this could execute directly without command substitution
	return RunShell(name, args...)
}

// ShellCmd is an alias for RunShell for convenience
// Provides an alternative name that might be more semantically clear
func ShellCmd(name string, args ...string) (string, error) {
	return RunShell(name, args...)
}


