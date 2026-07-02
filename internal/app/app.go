package app

import (
    "fmt"
    "os"
    "path/filepath"

    "remoteshell/remoteshell/internal/config"
    "remoteshell/remoteshell/internal/server"
    "remoteshell/remoteshell/internal/service/ttyd"
)

type App struct {
    Config      *config.Config
    Server      *server.Server
    TtydManager *ttyd.Manager
}

func NewApp() (*App, error) {
    // Load config
    cfg, err := config.LoadConfig(config.DefaultPath)
    if err != nil {
        // If config doesn't exist, create default
        if os.IsNotExist(err) {
            cfg = config.DefaultConfig()
            // Save default config
            if err := config.EnsureConfigDir(); err != nil {
                return nil, fmt.Errorf("failed to create config dir: %w", err)
            }
            if err := config.SaveConfig(cfg, config.DefaultPath); err != nil {
                return nil, fmt.Errorf("failed to save default config: %w", err)
            }
        } else {
            return nil, fmt.Errorf("failed to load config: %w", err)
        }
    }

    // Validate config
    if err := config.ValidateConfig(cfg); err != nil {
        return nil, fmt.Errorf("invalid config: %w", err)
    }

    // Create ttyd manager
    ttydManager := ttyd.NewManager(cfg.TtydPort)

    // Create server
    srv := server.NewServer(cfg, ttydManager)

    return &App{
        Config:      cfg,
        Server:      srv,
        TtydManager: ttydManager,
    }, nil
}

func (a *App) Start(devMode bool) error {
    // Write PID file
    pidFile := "/var/run/remoteshell.pid"
    if err := os.WriteFile(pidFile, []byte(fmt.Sprintf("%d", os.Getpid())), 0644); err != nil {
        return fmt.Errorf("failed to write PID file: %w", err)
    }
    defer os.Remove(pidFile)

    // Start server
    addr := fmt.Sprintf(":%d", a.Config.Port)
    return a.Server.Start(addr, devMode)
}

func (a *App) Stop() error {
    // Stop ttyd if running
    if a.TtydManager.IsRunning() {
        if err := a.TtydManager.Stop(); err != nil {
            return fmt.Errorf("failed to stop ttyd: %w", err)
        }
    }
    return nil
}