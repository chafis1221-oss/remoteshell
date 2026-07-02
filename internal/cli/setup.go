package cli

import (
    "fmt"
    "os"

    "remoteshell/remoteshell/internal/config"
    "remoteshell/remoteshell/internal/tui"
    "remoteshell/remoteshell/internal/util"

    "github.com/spf13/cobra"
)

var resetAdmin bool

var setupCmd = &cobra.Command{
    Use:   "setup",
    Short: "Run the first-time setup wizard",
    Long: `Run interactive setup wizard to configure RemoteShell.
    
This will create or update /etc/remoteshell/config.yaml with:
  - Admin username/password (bcrypt hashed)
  - Optional features (Docker, File Manager)
  - Cloudflare Tunnel token (optional)

Use --reset-admin to only reset admin user without changing other settings.`,
    Run: func(cmd *cobra.Command, args []string) {
        // Get config path from flag
        configPath, _ := cmd.Flags().GetString("config")

        // Load existing config if any
        var cfg *config.Config
        var err error
        if _, err := os.Stat(configPath); err == nil {
            cfg, err = config.LoadConfig(configPath)
            if err != nil {
                fmt.Printf("Warning: failed to load existing config, starting fresh: %v\n", err)
                cfg = config.DefaultConfig()
            }
        } else {
            cfg = config.DefaultConfig()
            // Ensure config directory exists
            if err := config.EnsureConfigDir(); err != nil {
                fmt.Printf("Failed to create config dir: %v\n", err)
                os.Exit(1)
            }
        }

        // Run TUI
        result, err := tui.RunSetup(cfg, resetAdmin)
        if err != nil {
            fmt.Printf("Setup failed: %v\n", err)
            os.Exit(1)
        }

        // Update config from result
        if resetAdmin {
            // Only replace admin user, keep other settings
            found := false
            for i, u := range cfg.Users {
                if u.Username == "admin" {
                    cfg.Users[i] = result.AdminUser
                    found = true
                    break
                }
            }
            if !found {
                cfg.Users = append(cfg.Users, result.AdminUser)
            }
        } else {
            cfg.Users = []config.User{result.AdminUser}
            cfg.Features.Docker = result.Features.Docker
            cfg.Features.Files = result.Features.Files
            cfg.Cloudflare.Token = result.CloudflareToken
            cfg.Cloudflare.Domain = result.CloudflareDomain
        }

        // Save config
        if err := config.SaveConfig(cfg, configPath); err != nil {
            fmt.Printf("Failed to save config: %v\n", err)
            os.Exit(1)
        }

        fmt.Println("\n✅ Setup completed successfully!")
        fmt.Printf("Config saved to: %s\n", configPath)
        fmt.Println("\nStart the service with: systemctl start remoteshell")
        fmt.Println("Or run manually: remoteshell start")
    },
}

func init() {
    setupCmd.Flags().BoolVar(&resetAdmin, "reset-admin", false, "Only reset admin user, keep other settings")
}