package shellapi

// Git operations for user configs

// Git operations for user configs

// GitStatus shows git repository status
func GitStatus() (string, error) {
	return RunShell("git", "status")
}

// GitLog shows recent git commits (compact format)
func GitLog() (string, error) {
	return RunShell("git", "log", "--oneline", "-10")
}

// GitBranch shows current git branch name
func GitBranch() (string, error) {
	return RunShell("git", "branch", "--show-current")
}

// GitDiff shows git diff output
func GitDiff() (string, error) {
	return RunShell("git", "diff")
}

// GitAdd adds files to git staging area
func GitAdd(files ...string) (string, error) {
	if len(files) == 0 {
		return RunShell("git", "add", ".")
	}
	args := append([]string{"add"}, files...)
	return RunShell("git", args...)
}

// GitCommit creates a git commit
func GitCommit(msg string) (string, error) {
	return RunShell("git", "commit", "-m", msg)
}

// QuickCommit does git add and commit in one step
func QuickCommit(msg string) (string, error) {
	if _, err := GitAdd("."); err != nil {
		return "", err
	}
	return GitCommit(msg)
}

// GitPull pulls latest changes from remote
func GitPull() (string, error) {
	return RunShell("git", "pull")
}

// GitPush pushes changes to remote repository
func GitPush() (string, error) {
	return RunShell("git", "push")
}

// GitStashList shows stash list
func GitStashList() (string, error) {
	return RunShell("git", "stash", "list")
}

// GitStashPush creates a stash
func GitStashPush(msg string) (string, error) {
	if msg != "" {
		return RunShell("git", "stash", "push", "-m", msg)
	}
	return RunShell("git", "stash", "push")
}
