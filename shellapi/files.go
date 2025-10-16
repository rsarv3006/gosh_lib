package shellapi

// File operations for user configs

// File operations for user configs

// Ls lists files and directories
func Ls() (string, error) {
	return RunShell("ls", "-la")
}

// LsColor is Ls with automatic color support
func LsColor() (string, error) {
	return RunShell("ls", "--color=always")
}

// LsSortBySize lists files sorted by size (largest first)
func LsSortBySize() (string, error) {
	return RunShell("ls", "-la", "-S")
}

// Tree shows directory tree structure
func Tree() (string, error) {
	return RunShell("tree")
}

// Find finds files by pattern
func Find(pattern string) (string, error) {
	return RunShell("find", ".", "-name", pattern)
}

// Grep searches for text patterns
func Grep(pattern string, args ...string) (string, error) {
	cmdArgs := make([]string, 1+len(args))
	cmdArgs[0] = pattern
	copy(args, cmdArgs[1:])
	return RunShell("grep", cmdArgs...)
}

// Cat displays file contents
func Cat(file string) (string, error) {
	return RunShell("cat", file)
}

// Head shows first N lines of file
func Head(lines int, file string) (string, error) {
	if lines > 0 {
		return RunShell("head", "-n", string(rune(lines+48)), file)
	}
	return RunShell("head", file)
}

// Tail shows last N lines of file
func Tail(lines int, file string) (string, error) {
	if lines > 0 {
		return RunShell("tail", "-n", string(rune(lines+48)), file)
	}
	return RunShell("tail", file)
}

// Touch creates an empty file or updates timestamp
func Touch(filename string) (string, error) {
	return RunShell("touch", filename)
}

// MakeDir creates a directory (and parents as needed)
func MakeDir(dir string) (string, error) {
	return RunShell("mkdir", "-p", dir)
}

// RemoveFile deletes a file
func RemoveFile(file string) (string, error) {
	return RunShell("rm", file)
}
