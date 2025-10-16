package shellapi

import (
	"os"
	"reflect"
	"testing"
)

// ===== CORE SHELL FUNCTIONS TESTS =====

func TestRunShell(t *testing.T) {
	tests := []struct {
		name     string
		cmd      string
		args     []string
		wantSub  string
	}{
		{
			name:    "simple command",
			cmd:     "echo",
			args:    []string{"hello"},
			wantSub: "$(echo hello)",
		},
		{
			name:    "command with spaces",
			cmd:     "echo",
			args:    []string{"hello world"},
			wantSub: "$(echo \"hello world\")",
		},
		{
			name:    "command with quotes",
			cmd:     "echo",
			args:    []string{"it's \"quoted\""},
			wantSub: "$(echo \"it's \\\"quoted\\\"\")",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RunShell(tt.cmd, tt.args...)
			if err != nil {
				t.Errorf("RunShell() error = %v", err)
				return
			}
			if got != tt.wantSub {
				t.Errorf("RunShell() = %q, want %q", got, tt.wantSub)
			}
		})
	}
}

func TestExecShell(t *testing.T) {
	got, err := ExecShell("echo", "test")
	if err != nil {
		t.Errorf("ExecShell() error = %v", err)
		return
	}
	expected := "$(echo test)"
	if got != expected {
		t.Errorf("ExecShell() = %q, want %q", got, expected)
	}
}

func TestShellCmd(t *testing.T) {
	got, err := ShellCmd("pwd")
	if err != nil {
		t.Errorf("ShellCmd() error = %v", err)
		return
	}
	expected := "$(pwd)"
	if got != expected {
		t.Errorf("ShellCmd() = %q, want %q", got, expected)
	}
}

// ===== FILE OPERATIONS TESTS =====

func TestLsFunctions(t *testing.T) {
	// Test that all file functions return command substitutions
	testCases := []struct {
		name     string
		fn       func() (string, error)
		expected string
	}{
		{"Ls", Ls, "$(ls)"},
		{"LsColor", LsColor, "$(ls --color=always)"},
		{"LsSortBySize", LsSortBySize, "$(ls -S)"},
		{"Tree", Tree, "$(tree)"},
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
}

func TestFind(t *testing.T) {
	got, err := Find("*.go")
	if err != nil {
		t.Errorf("Find() error = %v", err)
		return
	}
	expected := "$(find . -name *.go)"
	if got != expected {
		t.Errorf("Find() = %q, want %q", got, expected)
	}
}

func TestGrep(t *testing.T) {
	got, err := Grep("func", "*.go")
	if err != nil {
		t.Errorf("Grep() error = %v", err)
		return
	}
	expected := "$(grep func *.go)"
	if got != expected {
		t.Errorf("Grep() = %q, want %q", got, expected)
	}
}

func TestFileOperationsWithArgs(t *testing.T) {
	// Test Cat function
	t.Run("Cat", func(t *testing.T) {
		got, err := Cat("test.go")
		if err != nil {
			t.Errorf("Cat() error = %v", err)
			return
		}
		expected := "$(cat test.go)"
		if got != expected {
			t.Errorf("Cat() = %q, want %q", got, expected)
		}
	})

	// Test Head function
	t.Run("Head", func(t *testing.T) {
		got, err := Head(10, "test.go")
		if err != nil {
			t.Errorf("Head() error = %v", err)
			return
		}
		expected := "$(head -n 10 test.go)"
		if got != expected {
			t.Errorf("Head() = %q, want %q", got, expected)
		}
	})

	// Test Tail function
	t.Run("Tail", func(t *testing.T) {
		got, err := Tail(5, "test.go")
		if err != nil {
			t.Errorf("Tail() error = %v", err)
			return
		}
		expected := "$(tail -n 5 test.go)"
		if got != expected {
			t.Errorf("Tail() = %q, want %q", got, expected)
		}
	})
}

// ===== GIT OPERATIONS TESTS =====

func TestGitFunctions(t *testing.T) {
	testCases := []struct {
		name     string
		fn       func() (string, error)
		expected string
	}{
		{"GitStatus", GitStatus, "$(git status)"},
		{"GitLog", GitLog, "$(git log --oneline -10)"},
		{"GitBranch", GitBranch, "$(git branch -a)"},
		{"GitDiff", GitDiff, "$(git diff)"},
		{"GitPull", GitPull, "$(git pull)"},
		{"GitPush", GitPush, "$(git push)"},
		{"GitStashList", GitStashList, "$(git stash list)"},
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
}

func TestGitAdd(t *testing.T) {
	got, err := GitAdd("main.go", "README.md")
	if err != nil {
		t.Errorf("GitAdd() error = %v", err)
		return
	}
	expected := "$(git add main.go README.md)"
	if got != expected {
		t.Errorf("GitAdd() = %q, want %q", got, expected)
	}
}

func TestGitCommitFunction(t *testing.T) {
	msg := "test commit"
	got, err := GitCommit(msg)
	if err != nil {
		t.Errorf("GitCommit() error = %v", err)
		return
	}
	expected := "$(git commit -m \"" + msg + "\")"
	if got != expected {
		t.Errorf("GitCommit() = %q, want %q", got, expected)
	}
}

func TestQuickCommit(t *testing.T) {
	msg := "quick commit"
	got, err := QuickCommit(msg)
	if err != nil {
		t.Errorf("QuickCommit() error = %v", err)
		return
	}
	// QuickCommit returns a compound command, we just check it's not empty
	if got == "" {
		t.Error("QuickCommit() returned empty string")
	}
}

func TestGitStashPush(t *testing.T) {
	// Test with message
	got, err := GitStashPush("test stash")
	if err != nil {
		t.Errorf("GitStashPush() with message error = %v", err)
		return
	}
	expected := "$(git stash push -m \"test stash\")"
	if got != expected {
		t.Errorf("GitStashPush() with message = %q, want %q", got, expected)
	}

	// Test without message
	got, err = GitStashPush("")
	if err != nil {
		t.Errorf("GitStashPush() without message error = %v", err)
		return
	}
	expected = "$(git stash push)"
	if got != expected {
		t.Errorf("GitStashPush() without message = %q, want %q", got, expected)
	}
}

// ===== DEVELOPMENT TOOLS TESTS =====

func TestGoFunctions(t *testing.T) {
	testCases := []struct {
		name     string
		fn       func() (string, error)
		expected string
	}{
		{"GoBuild", GoBuild, "$(go build)"},
		{"GoRun", GoRun, "$(go run .)"},
		{"GoTest", GoTest, "$(go test ./...)"},
		{"GoTestRun", GoTestRun, "$(go test -v ./...)"},
		{"GoFmt", GoFmt, "$(go fmt ./...)"},
		{"GoGet", GoGet, "$(go get -u ./...)"},
		{"GoTidy", GoTidy, "$(go mod tidy)"},
		{"GoVet", GoVet, "$(go vet ./...)"},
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
}

func TestGoInstall(t *testing.T) {
	got, err := GoInstall("github.com/rsarv3006/gosh")
	if err != nil {
		t.Errorf("GoInstall() error = %v", err)
		return
	}
	expected := "$(go install github.com/rsarv3006/gosh)"
	if got != expected {
		t.Errorf("GoInstall() = %q, want %q", got, expected)
	}
}

func TestPackageManagers(t *testing.T) {
	// Test npm functions
	got, err := NpmInstall("")
	if err != nil {
		t.Errorf("NpmInstall() without package error = %v", err)
		return
	}
	expected := "$(npm install)"
	if got != expected {
		t.Errorf("NpmInstall() without package = %q, want %q", got, expected)
	}

	got, err = NpmInstall("lodash")
	if err != nil {
		t.Errorf("NpmInstall() with package error = %v", err)
		return
	}
	expected = "$(npm install lodash)"
	if got != expected {
		t.Errorf("NpmInstall() with package = %q, want %q", got, expected)
	}

	// Test npm run and dev
	got, err = NpmRun("start")
	if err != nil {
		t.Errorf("NpmRun() error = %v", err)
		return
	}
	expected = "$(npm run start)"
	if got != expected {
		t.Errorf("NpmRun() = %q, want %q", got, expected)
	}

	got, err = NpmDev()
	if err != nil {
		t.Errorf("NpmDev() error = %v", err)
		return
	}
	expected = "$(npm run dev)"
	if got != expected {
		t.Errorf("NpmDev() = %q, want %q", got, expected)
	}
}

func TestDockerFunctions(t *testing.T) {
	testCases := []struct {
		name     string
		fn       func() (string, error)
		expected string
	}{
		{"DockerPs", DockerPs, "$(docker ps)"},
		{"DockerImages", DockerImages, "$(docker images)"},
		{"KubectlPods", KubectlPods, "$(kubectl get pods)"},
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
}

func TestDockerOrKubectlWithArg(t *testing.T) {
	// Test docker logs
	got, err := DockerLogs("container123")
	if err != nil {
		t.Errorf("DockerLogs() error = %v", err)
		return
	}
	expected := "$(docker logs container123)"
	if got != expected {
		t.Errorf("DockerLogs() = %q, want %q", got, expected)
	}

	// Test kubectl get
	got, err = KubectlGet("deployments")
	if err != nil {
		t.Errorf("KubectlGet() error = %v", err)
		return
	}
	expected = "$(kubectl get deployments)"
	if got != expected {
		t.Errorf("KubectlGet() = %q, want %q", got, expected)
	}
}

// ===== SYSTEM OPERATIONS TESTS =====

func TestSystemFunctions(t *testing.T) {
	testCases := []struct {
		name     string
		fn       func() (string, error)
		expected string
	}{
		{"Uptime", Uptime, "$(uptime)"},
		{"Whoami", Whoami, "$(whoami)"},
		{"Date", Date, "$(date)"},
		{"Hostname", Hostname, "$(hostname)"},
		{"OS", OS, "$(uname -s)"},
		{"Arch", Arch, "$(uname -m)"},
		{"Pwd", Pwd, "$(pwd)"},
		{"Lsblk", Lsblk, "$(lsblk)"},
		{"Df", Df, "$(df -h)"},
		{"Free", Free, "$(free -h)"},
		{"Ps", Ps, "$(ps)"},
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
}

func TestEnvVar(t *testing.T) {
	// Set a test environment variable
	testEnv(t, "GOSH_TEST", "test_value", func() {
		got := EnvVar("GOSH_TEST")
		expected := "test_value"
		if got != expected {
			t.Errorf("EnvVar() = %q, want %q", got, expected)
		}
	})
}

func TestEnvVarUnset(t *testing.T) {
	got := EnvVar("GOSH_NONEXISTENT_VAR")
	expected := "" // Should return empty string for unset variable
	if got != expected {
		t.Errorf("EnvVar() for nonexistent variable = %q, want %q", got, expected)
	}
}

func TestKillFunctions(t *testing.T) {
	got, err := Kill("1234")
	if err != nil {
		t.Errorf("Kill() error = %v", err)
		return
	}
	expected := "$(kill 1234)"
	if got != expected {
		t.Errorf("Kill() = %q, want %q", got, expected)
	}

	got, err = KillForce("9", "1234")
	if err != nil {
		t.Errorf("KillForce() error = %v", err)
		return
	}
	expected = "$(kill -9 1234)"
	if got != expected {
		t.Errorf("KillForce() = %q, want %q", got, expected)
	}
}

// ===== PROJECT UTILITIES TESTS =====

func TestMakeFunctions(t *testing.T) {
	testCases := []struct {
		name     string
		fn       func() (string, error)
		expected string
	}{
		{"MakeBuild", MakeBuild, "$(make build)"},
		{"MakeClean", MakeClean, "$(make clean)"},
		{"MakeTest", MakeTest, "$(make test)"},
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
}

func TestMakeTarget(t *testing.T) {
	got, err := MakeTarget("install")
	if err != nil {
		t.Errorf("MakeTarget() error = %v", err)
		return
	}
	expected := "$(make install)"
	if got != expected {
		t.Errorf("MakeTarget() = %q, want %q", got, expected)
	}
}

func TestRunTestsAndBuildAndTest(t *testing.T) {
	got, err := RunTests()
	if err != nil {
		t.Errorf("RunTests() error = %v", err)
		return
	}
	expected := "$(go test -v ./...)"
	if got != expected {
		t.Errorf("RunTests() = %q, want %q", got, expected)
	}

	// BuildAndTest should return GoTest result
	got, err = BuildAndTest()
	if err != nil {
		t.Errorf("BuildAndTest() error = %v", err)
		return
	}
	expected = "$(go test ./...)"
	if got != expected {
		t.Errorf("BuildAndTest() = %q, want %q", got, expected)
	}
}

// ===== TEXT FUNCTIONS TESTS =====

func TestTextFunctions(t *testing.T) {
	// Test echo functions
	got := Echo("hello world")
	expected := "hello world"
	if got != expected {
		t.Errorf("Echo() = %q, want %q", got, expected)
	}

	got = Print("test")
	expected = "test"
	if got != expected {
		t.Errorf("Print() = %q, want %q", got, expected)
	}

	// Test printf
	got, err := Printf("hello %s", "world")
	if err != nil {
		t.Errorf("Printf() error = %v", err)
		return
	}
	expected = "hello world"
	if got != expected {
		t.Errorf("Printf() = %q, want %q", got, expected)
	}
}

// ===== COLOR FUNCTIONS TESTS =====

func TestBasicColors(t *testing.T) {
	testCases := []struct {
		name     string
		fn       func(string) string
		text     string
		expected string
	}{
		{"Red", Red, "test", "\033[31mtest\033[0m"},
		{"Green", Green, "test", "\033[32mtest\033[0m"},
		{"Yellow", Yellow, "test", "\033[33mtest\033[0m"},
		{"Blue", Blue, "test", "\033[34mtest\033[0m"},
		{"Purple", Purple, "test", "\033[35mtest\033[0m"},
		{"Cyan", Cyan, "test", "\033[36mtest\033[0m"},
		{"White", White, "test", "\033[37mtest\033[0m"},
		{"Success", Success, "test", "\033[32mtest\033[0m"},
		{"Error", Error, "test", "\033[31mtest\033[0m"},
		{"Warning", Warning, "test", "\033[33mtest\033[0m"},
		{"Info", Info, "test", "\033[36mtest\033[0m"},
		{"Debug", Debug, "test", "\033[90mtest\033[0m"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.fn(tc.text)
			if got != tc.expected {
				t.Errorf("%s() = %q, want %q", tc.name, got, tc.expected)
			}
		})
	}
}

func TestFormattingColors(t *testing.T) {
	testCases := []struct {
		name     string
		fn       func(string) string
		text     string
		expected string
	}{
		{"Bold", Bold, "test", "\033[1mtest\033[0m"},
		{"Underline", Underline, "test", "\033[4mtest\033[0m"},
		{"Italic", Italic, "test", "\033[3mtest\033[0m"},
		{"Dim", Dim, "test", "\033[2mtest\033[0m"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.fn(tc.text)
			if got != tc.expected {
				t.Errorf("%s() = %q, want %q", tc.name, got, tc.expected)
			}
		})
	}
}

func TestReset(t *testing.T) {
	got := Reset()
	expected := "\033[0m"
	if got != expected {
		t.Errorf("Reset() = %q, want %q", got, expected)
	}
}

func TestColorize(t *testing.T) {
	got := Colorize("test", "\033[33m")
	expected := "\033[33mtest\033[0m"
	if got != expected {
		t.Errorf("Colorize() = %q, want %q", got, expected)
	}
}

func TestIconColors(t *testing.T) {
	testCases := []struct {
		name     string
		fn       func(string) string
		text     string
		expected string
	}{
		{"Ok", Ok, "test", "\033[92m✓\033[0m test"},
		{"Fail", Fail, "test", "\033[91m✗\033[0m test"},
		{"Warn", Warn, "test", "\033[93m⚠\033[0m test"},
		{"Check", Check, "test", "\033[92m✓\033[0m test"},
		{"Cross", Cross, "test", "\033[91m✗\033[0m test"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.fn(tc.text)
			if got != tc.expected {
				t.Errorf("%s() = %q, want %q", tc.name, got, tc.expected)
			}
		})
	}
}

func TestSpecificColors(t *testing.T) {
	got := Highlight("test")
	expected := "\033[43mtest\033[0m"
	if got != expected {
		t.Errorf("Highlight() = %q, want %q", got, expected)
	}
}

// ===== BENCHMARKS =====

func BenchmarkRunShell(b *testing.B) {
	for i := 0; i < b.N; i++ {
		RunShell("echo", "test")
	}
}

func BenchmarkColorFunctions(b *testing.B) {
	b.Run("Red", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			Red("test")
		}
	})
	b.Run("Success", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			Success("test")
		}
	})
}

// ===== HELPER FUNCTIONS =====

// testEnv sets a temporary environment variable for testing
func testEnv(t *testing.T, key, value string, fn func()) {
	// Save original value
	original, exists := os.LookupEnv(key)
	
	// Set test value
	err := os.Setenv(key, value)
	if err != nil {
		t.Fatalf("Failed to set environment variable: %v", err)
	}
	
	// Run test function
	defer func() {
		// Restore original value
		if exists {
			os.Setenv(key, original)
		} else {
			os.Unsetenv(key)
		}
	}()
	
	fn()
}

// verifyCommandSubstitution checks if a string contains command substitution syntax
func verifyCommandSubstitution(t *testing.T, result, expectedCommand string) {
	if !reflect.DeepEqual(result, expectedCommand) {
		t.Errorf("Expected command substitution %q, got %q", expectedCommand, result)
	}
}

// Test that all functions are properly exposed through reflection for yaegi integration
func TestFunctionReflection(t *testing.T) {
	// This test verifies that all functions can be inspected via reflection
	// which is important for yaegi integration
	
	functions := []interface{}{
		RunShell, ExecShell, ShellCmd,
		Ls, LsColor, LsSortBySize, Tree, Find, Grep, Cat, Head, Tail, Touch, MakeDir, RemoveFile,
		GitStatus, GitLog, GitBranch, GitDiff, GitAdd, GitCommit, QuickCommit, GitPull, GitPush, GitStashList, GitStashPush,
		GoBuild, GoRun, GoTest, GoTestRun, GoInstall, GoFmt, GoGet, GoTidy, GoVet,
		NpmInstall, NpmRun, NpmDev, PipInstall, PipInstallUpgrade, PipUninstall,
		PoetryRun, PoetryInstall, YarnInstall, YarnInstallDev,
		DockerPs, DockerImages, DockerLogs, DockerStop, DockerRm, KubectlGet, KubectlPods, KubectlLogs, KubectlExec,
		Uptime, Whoami, Date, Hostname, OS, Arch, Pwd, EnvVar, Lsblk, Df, Free, Ps, Kill, KillForce,
		MakeTarget, MakeBuild, MakeClean, MakeTest, RunTests, BuildAndTest,
		Echo, Print, Printf,
		Colorize, Red, Green, Yellow, Blue, Purple, Cyan, White, Reset, Bold, Underline, Italic, Dim,
		Success, Error, Warning, Info, Debug, Highlight, Ok, Fail, Warn, Check, Cross,
	}
	
	for _, fn := range functions {
		fnValue := reflect.ValueOf(fn)
		if !fnValue.IsValid() || fnValue.Kind() != reflect.Func {
			t.Errorf("Function %v is not a valid function", fnValue)
		}
	}
}
