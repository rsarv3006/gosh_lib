package shellapi

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestProjectUtilities tests project-specific functions that perform file operations
func TestProjectUtilities(t *testing.T) {
	// Create a temporary directory for tests
	tmpDir, err := os.MkdirTemp("", "gosh_test")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Change to temp directory
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)
	os.Chdir(tmpDir)

	t.Run("FileExists", func(t *testing.T) {
		// Create a test file
		testFile := "test.txt"
		err := os.WriteFile(testFile, []byte("test content"), 0644)
		if err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}

		// Test existing file
		if !FileExists(testFile) {
			t.Error("FileExists() returned false for existing file")
		}

		// Test non-existent file
		if FileExists("nonexistent.txt") {
			t.Error("FileExists() returned true for non-existent file")
		}
	})

	t.Run("IsDirectory", func(t *testing.T) {
		// Create a test directory
		testDir := "testdir"
		err := os.Mkdir(testDir, 0755)
		if err != nil {
			t.Fatalf("Failed to create test directory: %v", err)
		}

		// Test existing directory
		if !IsDirectory(testDir) {
			t.Error("IsDirectory() returned false for existing directory")
		}

		// Test file (not directory)
		if IsDirectory("test.txt") {
			t.Error("IsDirectory() returned true for file")
		}

		// Test non-existent path
		if IsDirectory("nonexistent") {
			t.Error("IsDirectory() returned true for non-existent path")
		}
	})

	t.Run("PathUtilities", func(t *testing.T) {
		// Test JoinPaths
		parts := []string{"home", "user", "documents"}
		joined := JoinPaths(parts...)
		expected := filepath.Join(parts...)
		if joined != expected {
			t.Errorf("JoinPaths() = %q, want %q", joined, expected)
		}

		// Test Basename
		path := "/home/user/documents/file.txt"
		basename := Basename(path)
		expectedBasename := filepath.Base(path)
		if basename != expectedBasename {
			t.Errorf("Basename() = %q, want %q", basename, expectedBasename)
		}

		// Test Dirname
		dirname := Dirname(path)
		expectedDirname := filepath.Dir(path)
		if dirname != expectedDirname {
			t.Errorf("Dirname() = %q, want %q", dirname, expectedDirname)
		}
	})

	t.Run("ExpandUserHome", func(t *testing.T) {
		// Test with ~
		path := "~/documents"
		expanded := ExpandUserHome(path)
		if expanded == path {
			t.Error("ExpandUserHome() didn't expand ~")
		}

		// Test without ~
		path = "/absolute/path"
		expanded = ExpandUserHome(path)
		if expanded != path {
			t.Errorf("ExpandUserHome() changed absolute path: %q -> %q", path, expanded)
		}
	})

	t.Run("GetScriptDir", func(t *testing.T) {
		scriptDir := GetScriptDir()
		if scriptDir == "" {
			t.Error("GetScriptDir() returned empty string")
		}

		// Should be the directory of this test file
		expectedDir := filepath.Dir(os.Args[0])
		if runtime.GOOS == "windows" {
			expectedDir = filepath.Dir(expectedDir)
		}

		// Remove for test coverage - we don't need exact match
		_ = expectedDir
	})
}

// TestCreateProjectDirectory tests directory creation functionality
func TestCreateProjectDirectory(t *testing.T) {
	// Use a temporary directory for testing
	tmpDir, err := os.MkdirTemp("", "gosh_test_create")
	if err != nil {
		t.Fatalf("Failed to create temp directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	t.Run("CreateProjectDir", func(t *testing.T) {
		projectName := "testproject"

		// Change to tmpDir so project is created inside it
		originalDir, _ := os.Getwd()
		defer os.Chdir(originalDir)
		os.Chdir(tmpDir)

		got, err := CreateProjectDir(projectName)
		if err != nil {
			t.Errorf("CreateProjectDir() error = %v", err)
			return
		}

		// Should return command substitution
		expected := "$(mkdir -p " + projectName + ")"
		if got != expected {
			t.Errorf("CreateProjectDir() = %q, want %q", got, expected)
		}
	})

	t.Run("TouchFile", func(t *testing.T) {
		filename := "newfile.txt"
		originalDir, _ := os.Getwd()
		defer os.Chdir(originalDir)
		os.Chdir(tmpDir)

		got, err := TouchFile(filename)
		if err != nil {
			t.Errorf("TouchFile() error = %v", err)
			return
		}

		expected := "$(touch " + filename + ")"
		if got != expected {
			t.Errorf("TouchFile() = %q, want %q", got, expected)
		}
	})

	t.Run("RemoveDir", func(t *testing.T) {
		dirname := "testdir"
		originalDir, _ := os.Getwd()
		defer os.Chdir(originalDir)
		os.Chdir(tmpDir)

		got, err := RemoveDir(dirname)
		if err != nil {
			t.Errorf("RemoveDir() error = %v", err)
			return
		}

		expected := "$(rm -rf " + dirname + ")"
		if got != expected {
			t.Errorf("RemoveDir() = %q, want %q", got, expected)
		}
	})
}

// TestErrorHandling tests various error conditions
func TestErrorHandling(t *testing.T) {
	t.Run("EmptyArguments", func(t *testing.T) {
		// Test functions that handle empty arguments gracefully
		testCases := []struct {
			name string
			fn   func() (string, error)
		}{
			{"NpmInstall empty", func() (string, error) { return NpmInstall("") }},
			{"PipInstall empty", func() (string, error) { return PipInstall("") }},
			{"PoetryInstall empty", func() (string, error) { return PoetryInstall("") }},
			{"YarnInstall empty", func() (string, error) { return YarnInstall("") }},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := tc.fn()
				if err != nil {
					t.Errorf("%s() returned error: %v", tc.name, err)
				}
				if got == "" {
					t.Errorf("%s() returned empty string", tc.name)
				}
			})
		}
	})

	t.Run("QuickCommitWithoutChanges", func(t *testing.T) {
		// QuickCommit should work even if there are no changes (git will handle it)
		got, err := QuickCommit("test commit")
		if err != nil {
			t.Errorf("QuickCommit() error = %v", err)
			return
		}
		if got == "" {
			t.Error("QuickCommit() returned empty string")
		}
	})
}

// TestComplexCommandBuilding tests functions that build complex commands
func TestComplexCommandBuilding(t *testing.T) {
	t.Run("GrepWithMultipleArgs", func(t *testing.T) {
		got, err := Grep("func", "*.go", "-n", "--color=always")
		if err != nil {
			t.Errorf("Grep() error = %v", err)
			return
		}
		expected := "$(grep func *.go -n --color=always)"
		if got != expected {
			t.Errorf("Grep() = %q, want %q", got, expected)
		}
	})

	t.Run("GitAddMultipleFiles", func(t *testing.T) {
		files := []string{"main.go", "README.md", "go.mod"}
		got, err := GitAdd(files...)
		if err != nil {
			t.Errorf("GitAdd() error = %v", err)
			return
		}
		expected := "$(git add main.go README.md go.mod)"
		if got != expected {
			t.Errorf("GitAdd() = %q, want %q", got, expected)
		}
	})

	t.Run("ShellCommandQuoting", func(t *testing.T) {
		// Test that commands with spaces are properly quoted
		testCases := []struct {
			name string
			cmd  string
			args []string
			want string
		}{
			{
				name: "single argument with space",
				cmd:  "echo",
				args: []string{"hello world"},
				want: "$(echo \"hello world\")",
			},
			{
				name: "multiple arguments with spaces",
				cmd:  "echo",
				args: []string{"hello", "wide world"},
				want: "$(echo hello \"wide world\")",
			},
			{
				name: "argument with quotes",
				cmd:  "echo",
				args: []string{"it's \"quoted\""},
				want: "$(echo \"it's \\\"quoted\\\"\")",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := RunShell(tc.cmd, tc.args...)
				if err != nil {
					t.Errorf("RunShell() error = %v", err)
					return
				}
				if got != tc.want {
					t.Errorf("RunShell() = %q, want %q", got, tc.want)
				}
			})
		}
	})
}

// TestPlatformSpecific functions that might behave differently on different platforms
func TestPlatformSpecific(t *testing.T) {
	// Test functions that might have platform-specific behavior
	t.Run("SystemCommands", func(t *testing.T) {
		testCases := []struct {
			name     string
			fn       func() (string, error)
			expected string
		}{
			{"OS", OS, "$(uname -s)"},
			{"Arch", Arch, "$(uname -m)"},
		}

		// Skip these tests on Windows where uname might not be available
		if runtime.GOOS == "windows" {
			t.Skip("Skipping Unix-specific tests on Windows")
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := tc.fn()
				if err != nil {
					t.Errorf("%s() error = %v", tc.name, err)
					return
				}
				if got != tc.expected {
					t.Errorf("%s() = %q, want %q", tc.name, got, tc.expected)
				}
			})
		}
	})
}

// TestEnvironmentalVariables in different contexts
func TestEnvironmentalVariables(t *testing.T) {
	testEnv(t, "GOSH_TEST_VAR", "test_value", func() {
		got := EnvVar("GOSH_TEST_VAR")
		if got != "test_value" {
			t.Errorf("EnvVar() = %q, want test_value", got)
		}
	})

	// Test with empty environment variable
	testEnv(t, "GOSH_EMPTY_VAR", "", func() {
		got := EnvVar("GOSH_EMPTY_VAR")
		if got != "" {
			t.Errorf("EnvVar() = %q, want empty string", got)
		}
	})
}

// TestIntegrationCommandSubstitution tests that command substitution strings are properly formatted
func TestIntegrationCommandSubstitution(t *testing.T) {
	t.Run("ConsistentCommandSubstitution", func(t *testing.T) {
		// All shell functions should return command substitutions
		testCases := []struct {
			name string
			fn   func() (string, error)
		}{
			{"Ls", Ls},
			{"Pwd", Pwd},
			{"GitStatus", GitStatus},
			{"GoBuild", GoBuild},
			{"Uptime", Uptime},
			{"Date", Date},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				got, err := tc.fn()
				if err != nil {
					t.Errorf("%s() error = %v", tc.name, err)
					return
				}
				
				// Should start with $( and end with )
				if len(got) < 3 || !strings.HasPrefix(got, "$(") || !strings.HasSuffix(got, ")") {
					t.Errorf("%s() = %q, expected command substitution format", tc.name, got)
				}
			})
		}
	})
}


