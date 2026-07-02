package cloudflare

import (
    "strings"
)

// ValidateTokenFormat checks if the token has the correct format
func ValidateTokenFormat(token string) bool {
    // Cloudflare Tunnel tokens typically start with "cf_"
    // This is a basic validation, in production you might want to test the actual connection
    token = strings.TrimSpace(token)
    if token == "" {
        return false
    }
    return strings.HasPrefix(token, "cf_")
}

// ValidateDomain checks if the domain looks valid
func ValidateDomain(domain string) bool {
    domain = strings.TrimSpace(domain)
    if domain == "" {
        return false
    }
    
    // Simple domain validation
    // Check if it contains at least one dot
    if !strings.Contains(domain, ".") {
        return false
    }
    
    // Check if it has valid characters (basic)
    validChars := true
    for _, c := range domain {
        if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || 
             (c >= '0' && c <= '9') || c == '.' || c == '-' || c == '_') {
            validChars = false
            break
        }
    }
    
    return validChars
}

// GetTunnelStatus checks if the tunnel is running
func GetTunnelStatus() (bool, string) {
    // Check if cloudflared service is active
    if _, err := exec.LookPath("cloudflared"); err != nil {
        return false, "cloudflared tidak terinstall"
    }

    cmd := exec.Command("systemctl", "is-active", "cloudflared")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return false, "cloudflared service tidak berjalan"
    }

    status := strings.TrimSpace(string(output))
    if status == "active" {
        return true, "Tunnel aktif ✅"
    }
    
    return false, "Tunnel tidak aktif"
}