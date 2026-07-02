package config

import (
    "fmt"
    "net"
)

func ValidateConfig(cfg *Config) error {
    // Check ports are valid
    if cfg.Port < 1 || cfg.Port > 65535 {
        return fmt.Errorf("port %d is invalid (must be 1-65535)", cfg.Port)
    }
    if cfg.TtydPort < 1 || cfg.TtydPort > 65535 {
        return fmt.Errorf("ttyd_port %d is invalid (must be 1-65535)", cfg.TtydPort)
    }

    // Check ports not in use
    if err := checkPort(cfg.Port); err != nil {
        return fmt.Errorf("port %d is already in use: %w", cfg.Port, err)
    }
    if err := checkPort(cfg.TtydPort); err != nil {
        return fmt.Errorf("ttyd_port %d is already in use: %w", cfg.TtydPort, err)
    }

    // Check ports don't conflict
    if cfg.Port == cfg.TtydPort {
        return fmt.Errorf("port and ttyd_port cannot be the same")
    }

    // Validate users
    if len(cfg.Users) == 0 {
        return fmt.Errorf("no users configured, run 'remoteshell setup'")
    }

    for _, u := range cfg.Users {
        if u.Username == "" {
            return fmt.Errorf("user has empty username")
        }
        if u.Password == "" {
            return fmt.Errorf("user %s has empty password", u.Username)
        }
    }

    return nil
}

func checkPort(port int) error {
    ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
    if err != nil {
        return err
    }
    ln.Close()
    return nil
}