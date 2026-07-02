package util

import (
    "os"
    "os/exec"
    "syscall"
)

func ExecCommand(name string, args ...string) *exec.Cmd {
    cmd := exec.Command(name, args...)
    // Prevent zombie processes
    cmd.SysProcAttr = &syscall.SysProcAttr{
        Setpgid: true,
    }
    return cmd
}

func ExecCommandWithEnv(name string, env []string, args ...string) *exec.Cmd {
    cmd := ExecCommand(name, args...)
    cmd.Env = append(os.Environ(), env...)
    return cmd
}

func KillProcess(pid int) error {
    process, err := os.FindProcess(pid)
    if err != nil {
        return err
    }
    return process.Kill()
}

func ProcessExists(pid int) bool {
    process, err := os.FindProcess(pid)
    if err != nil {
        return false
    }
    // Signal 0 checks if process exists
    if err := process.Signal(syscall.Signal(0)); err != nil {
        return false
    }
    return true
}