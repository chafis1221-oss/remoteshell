package cloudflare

import (
    "fmt"
    "os/exec"
    "strings"
)

func RestartTunnel() error {
    // Check if cloudflared exists
    if _, err := exec.LookPath("cloudflared"); err != nil {
        return fmt.Errorf("cloudflared not installed")
    }

    // Restart service
    cmd := exec.Command("systemctl", "restart", "cloudflared")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return fmt.Errorf("failed to restart cloudflared: %s - %w", string(output), err)
    }

    return nil
}

func ValidateToken(token string) bool {
    // Basic validation: check if starts with cf_
    return strings.HasPrefix(token, "cf_")
}