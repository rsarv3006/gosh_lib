# GoshLib - Shell API Library for User Configurations

This library provides pre-built functions that make it easy to write shell-based configurations for gosh without writing raw command strings.

## Installation

Add to your gosh project:
```go
require github.com/rsarv3006/gosh_lib v0.1.0
```

## Quick Usage

In your `~/.config/gosh/config.go`:

```go
import "github.com/rsarv3006/gosh_lib/shellapi"

func init() {
    fmt.Println("🚀 Gosh ready!")
}

// Git operations - simple, clean interfaces
func gs() (string, error) {
    return shellapi.GitStatus()
}

func QuickStatus() (string, error) {
    return shellapi.SuccessMsg("Status", shellapi.GitStatus())
}

func ListFiles() (string, error) {
    return shellapi.LsColor()
}

// File operations
func ProjectInfo() (string, error) {
    return shellapi.SuccessMsg("Project", shellapi.Tree())
}

// Development workflow
func DevBuild() (string, error) {
    if err := shellapi.GoBuild(); err != nil {
        return shellapi.ErrorMsg("Build Failed", err.Error())
    }
    return shellapi.SuccessMsg("Built", "Ready to run")
}

// System info
func SystemInfo() (string, error) {
    info := shellapi.InfoMsg("System", 
        shellapi.Bold("Arch: ") + shellapi.Arch() +
        shellapi.Bold("Uptime: ") + shellapi.Uptime() +
        shellapi.Bold("User: ") + shellapi.Whoami())
    return info
}
```

## Available Functions

### 📁 File Operations
- `Ls()` - Colorized file listing
- `LsColor()` - Always colored ls output  
- `LsSortBySize()` - Files sorted by size
- `Tree()` - Directory tree structure
- `Find(pattern)` - Find files by pattern
- `Grep(pattern, args...)` - Search for patterns
- `Cat(file)` - Display file contents
- `Head(n, file)` - First N lines of file
- `Tail(n, file)` - Last N lines of file
- `Touch(filename)` - Create/update file timestamp
- `MakeDir(dir)` - Create directory
- `RemoveFile(file)` - Delete file
- `RemoveDir(dir)` - Delete directory
- `FileExists(path)` - Check if file exists
- `IsDirectory(path)` - Check if path is directory

### 🔧 Git Operations  
- `GitStatus()` - Repository status
- `GitLog()` - Recent commits
- `GitBranch()` - Current branch name
- `GitDiff()` - Git diff output
- `GitAdd(files...)` - Add files to staging
- `GitCommit(msg)` - Create commit
- `QuickCommit(msg)` - Add all and commit
- `GitPull()` - Pull latest
- `GitPush()` - Push to remote
- `GitStashList()` - List stashes
- `GitStashPush(msg)` - Create stash

### 🛠 Development Tools
- `GoBuild()` - Build Go project
- `GoRun()` - Run Go project
- `GoTest()` - Run tests
- `GoTestRun()` - Build and test
- `GoInstall(pkg)` - Install Go package
- `GoFmt()` - Format Go files
- `GoGet()` - Get dependencies
- `GoTidy()` - Clean dependencies
- `GoVet()` - Run go vet

- `NpmInstall(pkg)` - Install npm package
- `NpmRun(script)` - Run npm script
- `NpmDev()` - Start dev server
- `PipInstall(pkg)` - Install Python package
- `PipInstallUpgrade(pkg)` - Upgrade Python package
- `PipUninstall(pkg)` - Uninstall Python package
- `PoetryRun(cmd)` - Run poetry command
- `PoetryInstall(pkg)` - Install with poetry
- `YarnInstall(pkg)` - Install yarn package
- `YarnInstallDev(pkg)` - Install dev deps
- `DockerPs()` - List images
- `DockerImages()` - List images  
- `DockerLogs(container)` - Container logs
- `DockerStop(container)` - Stop container
- `DockerRm(container)` - Remove container
- `KubectlGet(resource)` - Get Kubernetes resource
- `KubectlPods()` - List PODs
- `KubectlLogs(pod)` - Show pod logs
- `KubectlExec(pod, cmd)` - Exec command in pod

### 💻 System Information
- `Uptime()` - System uptime
- `Whoami()` - Current user  
- `Date()` - Current date/time
- `Hostname()` - System hostname
- `OS()` - Kernel name
- `Arch()` - System architecture
- `Pwd()` - Working directory
- `EnvVar(name)` - Environment variable
- `Getenv(name, fallback)` - Env var with fallback
- `ExportEnv(name, value)` - Set environment
- `UnsetEnv(name)` - Unset environment
- `Lsblk()` - List block devices
- `Df()` - Disk usage
- `Free()` - Memory usage
- `Ps()` - Running processes
- `Kill(pid)` - Terminate process
- `KillForce(sig, pid)` - Force terminate

### 🎨 Formatting & Display
- `Red(str)` - Red text
- `Green(str)` - Green text  
- `Blue(str)` - Blue text
- `Yellow(str)` - Yellow text
- `Purple(str)` - Magenta text
- `Cyan(str)` - Cyan text
- `White(str)` - White text
- `Reset()` - Reset formatting
- `Bold(str)` - Bold text
- `Underline(str)` - Underlined text
- `Italic(str)` - Italic text
- `Dim(str)` - Dim/faded text

- `Success(str)` - Green checkmark
- `Error(str)` - Red cross
- `Warning(str)` - Yellow triangle
- `Info(str)` - Blue info circle
- `Debug(str)` - Cyan bullet
- `Highlight(str)` - Cyan highlight
- `Question(str)` - Blue question
- `Bullet(str)` - Cyan bullet point
- `Arrow(str)` → Right arrow
- `LeftArrow(str)` - Left arrow
- `Diamond(str)` - Purple diamond
- `Circle(str)` - Blue circle
- `Star(str)` - Yellow star
- `Plus(str)` - Green plus
- `Minus(str)` - Red minus
- `Equals(str)` - Yellow equal
- `NotEqual(str)` - Yellow not equal

### 💡 Status & Messaging
- `Check(str)` - Green checkmark
- `Cross(str)` - Red cross mark
- `SuccessMsg(str)` - Success message
- `ErrorMsg(msg)` - Error message
- `WarnMsg(label, msg)` - Warning with label
- `InfoMsg(label, msg)` - Info with label
- `DebugMsg(label, msg)` - Debug message
- `IconMsg(icon, message)` - Message with icon

### 🗂 Project Helpers
- `MakeTarget(target)` - Run make target
- `MakeBuild()` - Build project
- `MakeClean()` - Clean project
- `MakeTest()` - Run tests
- `RunTests()` - Build and test
- `BuildAndTest()` - Build and test in one command
- `CreateProjectDir(name)` - Create project directory
- `TouchFile(filename)` - Touch file
- `MakeDir(dir)` - Create directory
- `RemoveFile(file)` - Delete file
- `RemoveDir(dir)` - Delete directory
- `FileExists(path)` - Check file existence
- `IsDirectory(path)` - Check if directory
- `JoinPaths(parts...)` - Join paths safely
- `Basename(path)` - Get filename only
- `Dirname(path)` - Get directory only
- `ExpandUserHome(path)` - Expand ~ to home dir
- `GetScriptDir()` - Get script directory

## Why Use This Instead of Raw RunShell?

**Before (the old way):**
```go
func gs() (string, error) {
    // User has to know shell commands and environment variables
    return RunShell("env", "GIT_COLOR=always", "git", "status")
}
```

**After (the new way):**
```go
func gs() (string, error) {
    // Simple, readable, Go-native
    return GitStatus()  // No shell shenanigans needed
}

func git() (string, error) {
    return RunShell("git") // Fallback to raw shell if needed
}
```

## Benefits

✅ **Simpler config files** - No complex string building
✅ **Better IDE support** - Full autocompletion and type checking  
✅ **Consistent naming** - GitStatus() vs shellapi.RunShell("git", "status")
✅ **Error reduction** - Less chance of typo-related bugs
✅ **Documentation** - Good GoDoc comments in IDE
✅ **Discoverable** - Users can explore available functions

## Migration Strategy

**For existing configs:**
```go
// Keep working (no changes needed)
func gs() (string, error) {
    return RunShell("env", "GIT_COLOR=always", "git", "status")
}
```

**For new configs:**
```go
import "github.com/rsarv3006/gosh_lib/shellapi"

func gs() (string, error) {
    return shellapi.GitStatus()
}
```

**Both approaches will work - pick whichever you prefer! 🎯
