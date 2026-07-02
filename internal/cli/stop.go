package cli

import (
    "fmt"
    "os"
    "syscall"

    "github.com/spf13/cobra"
)

var stopCmd = &cobra.Command{
    Use:   "stop",
    Short: "Stop the RemoteShell server",
    Long: `Stop the running RemoteShell server by sending SIGTERM to its process.

The server must have been started with 'remoteshell start' or systemd.`,
    Run: func(cmd *cobra.Command, args []string) {
        pidFile := "/var/run/remoteshell.pid"

        data, err := os.ReadFile(pidFile)
        if err != nil {
            if os.IsNotExist(err) {
                fmt.Println("ℹ️  Server is not running (pid file not found)")
                return
            }
            fmt.Printf("❌ Failed to read pid file: %v\n", err)
            os.Exit(1)
        }

        var pid int
        if _, err := fmt.Sscanf(string(data), "%d", &pid); err != nil {
            fmt.Printf("❌ Invalid pid file: %v\n", err)
            os.Exit(1)
        }

        // Check if process exists
        process, err := os.FindProcess(pid)
        if err != nil {
            fmt.Printf("❌ Cannot find process %d: %v\n", pid, err)
            os.Exit(1)
        }

        // Send SIGTERM
        if err := process.Signal(syscall.SIGTERM); err != nil {
            fmt.Printf("❌ Failed to stop server: %v\n", err)
            os.Exit(1)
        }

        // Remove pid file
        if err := os.Remove(pidFile); err != nil {
            fmt.Printf("⚠️  Warning: failed to remove pid file: %v\n", err)
        }

        fmt.Println("✅ Server stopped")
    },
}