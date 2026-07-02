package docker

import (
    "os/exec"
    "strings"
)

// IsDockerInstalled checks if docker binary exists in PATH
func IsDockerInstalled() bool {
    _, err := exec.LookPath("docker")
    return err == nil
}

// IsDockerRunning checks if docker daemon is running
func IsDockerRunning() bool {
    cmd := exec.Command("systemctl", "is-active", "docker")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return false
    }
    return strings.TrimSpace(string(output)) == "active"
}

// GetDockerVersion returns the docker version string
func GetDockerVersion() string {
    cmd := exec.Command("docker", "--version")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return "unknown"
    }
    return strings.TrimSpace(string(output))
}