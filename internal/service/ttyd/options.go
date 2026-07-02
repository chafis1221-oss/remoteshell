package ttyd

import (
    "fmt"
)

// BuildArgs returns the command line arguments for ttyd
func BuildArgs(port int, bindAddr string) []string {
    args := []string{
        "-p", fmt.Sprintf("%d", port),
        "-W",                 // Allow websocket connections from any origin
        "-B", bindAddr,       // Bind to specific address
        "-k", "60",           // Keepalive interval in seconds
        "-t", "600",          // Idle timeout
        "-m", "100",          // Max connections
    }

    // In v0.01, we don't use authentication flags (-c)
    // because we proxy through our own auth middleware
    
    // Add shell
    args = append(args, "bash")

    return args
}