package shellapi

// Development tools functions for user configs

// GoBuild builds the current project
func GoBuild() (string, error) {
	return RunShell("go", "build", ".")
}

// GoRun runs the current Go project
func GoRun() (string, error) {
	return RunShell("go", "run", ".")
}

// GoTest runs tests with verbose output
func GoTest() (string, error) {
	return RunShell("go", "test", "-v")
}

// GoTestRun runs tests and shows results
func GoTestRun() (string, error) {
	return RunShell("go", "test", "-v", "-run", "./...")
}

// GoInstall installs Go package
func GoInstall(pkg string) (string, error) {
	return RunShell("go", "install", pkg)
}

// GoFmt formats Go code files
func GoFmt() (string, error) {
	return RunShell("go", "fmt", "./...")
}

// GoGet creates or updates Go module dependencies
func GoGet() (string, error) {
	return RunShell("go", "get")
}

// GoTidy cleans up dependencies
func GoTidy() (string, error) {
	return RunShell("go", "mod", "tidy")
}

// GoVet runs go vet on code
func GoVet() (string, error) {
	return RunShell("go", "vet", "./...")
}

// NpmInstall installs npm package
func NpmInstall(pkg string) (string, error) {
	return RunShell("npm", "install", pkg)
}

// NpmRun runs npm scripts
func NpmRun(script string) (string, error) {
	return RunShell("npm", "run", script)
}

// NpmDev runs development server
func NpmDev() (string, error) {
	return RunShell("npm", "dev")
}

// PipInstall installs Python package
func PipInstall(pkg string) (string, error) {
	return RunShell("pip", "install", pkg)
}

// PipInstallUpgrade upgrades Python package
func PipInstallUpgrade(pkg string) (string, error) {
	return RunShell("pip", "install", "--upgrade", pkg)
}

// PipUninstall uninstalls Python package
func PipUninstall(pkg string) (string, error) {
	return RunShell("pip", "uninstall", pkg)
}

// PoetryRun runs poetry commands
func PoetryRun(cmd string) (string, error) {
	return RunShell("poetry", "run", cmd)
}

// PoetryInstall installs with poetry
func PoetryInstall(pkg string) (string, error) {
	return RunShell("poetry", "install", pkg)
}

// YarnInstall installs yarn package
func YarnInstall(pkg string) (string, error) {
	return RunShell("yarn", "add", pkg)
}

// YarnInstallDev installs development dependency
func YarnInstallDev(pkg string) (string, error) {
	return RunShell("yarn", "add", "--dev", pkg)
}

// DockerPs lists running containers
func DockerPs() (string, error) {
	return RunShell("docker", "ps")
}

// DockerImages lists docker images
func DockerImages() (string, error) {
	return RunShell("docker", "images")
}

// DockerLogs shows container logs
func DockerLogs(container string) (string, error) {
	return RunShell("docker", "logs", container)
}

// DockerStop stops a container
func DockerStop(container string) (string, error) {
	return RunShell("docker", "stop", container)
}

// DockerRm removes a container
func DockerRm(container string) (string, error) {
	return RunShell("docker", "rm", "-f", container)
}

// KubectlGet gets Kubernetes resources
func KubectlGet(resource string) (string, error) {
	return RunShell("kubectl", "get", resource)
}

// KubectlPods lists pods
func KubectlPods() (string, error) {
	return RunShell("kubectl", "get", "pods")
}

// KubectlLogs shows pod logs
func KubectlLogs(pod string) (string, error) {
	return RunShell("kubectl", "logs", pod)
}

// KubectlExec executes command in pod
func KubectlExec(pod string, cmd string) (string, error) {
	return RunShell("kubectl", "exec", pod, cmd)
}
