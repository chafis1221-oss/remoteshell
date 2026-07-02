package handler

import (
    "encoding/json"
    "net/http"

    "remoteshell/remoteshell/internal/config"
    "remoteshell/remoteshell/internal/service/cloudflare"
    "remoteshell/remoteshell/internal/util"
)

type SettingsResponse struct {
    Port         int    `json:"port"`
    TtydPort     int    `json:"ttyd_port"`
    DockerActive bool   `json:"docker_active"`
    FilesActive  bool   `json:"files_active"`
    CloudflareToken string `json:"cloudflare_token,omitempty"`
    CloudflareDomain string `json:"cloudflare_domain,omitempty"`
    Username     string `json:"username"`
}

type UpdateSettingsRequest struct {
    NewPassword    string `json:"new_password,omitempty"`
    DockerEnabled  *bool  `json:"docker_enabled,omitempty"`
    FilesEnabled   *bool  `json:"files_enabled,omitempty"`
    CloudflareToken string `json:"cloudflare_token,omitempty"`
    CloudflareDomain string `json:"cloudflare_domain,omitempty"`
}

func SettingsGetHandler(cfg *config.Config) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        // Get current admin username
        username := ""
        for _, u := range cfg.Users {
            if u.Username == "admin" {
                username = u.Username
                break
            }
        }

        resp := SettingsResponse{
            Port:         cfg.Port,
            TtydPort:     cfg.TtydPort,
            DockerActive: cfg.Features.Docker,
            FilesActive:  cfg.Features.Files,
            CloudflareToken: cfg.Cloudflare.Token,
            CloudflareDomain: cfg.Cloudflare.Domain,
            Username:     username,
        }

        json.NewEncoder(w).Encode(resp)
    }
}

func SettingsPostHandler(cfg *config.Config) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        var req UpdateSettingsRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, "Invalid request", http.StatusBadRequest)
            return
        }

        // Update password if provided
        if req.NewPassword != "" {
            hashed, err := util.HashPassword(req.NewPassword)
            if err != nil {
                http.Error(w, "Failed to hash password", http.StatusInternalServerError)
                return
            }

            // Update admin user
            found := false
            for i, u := range cfg.Users {
                if u.Username == "admin" {
                    cfg.Users[i].Password = hashed
                    found = true
                    break
                }
            }
            if !found {
                cfg.Users = append(cfg.Users, config.User{
                    Username: "admin",
                    Password: hashed,
                })
            }
        }

        // Update features
        if req.DockerEnabled != nil {
            cfg.Features.Docker = *req.DockerEnabled
        }
        if req.FilesEnabled != nil {
            cfg.Features.Files = *req.FilesEnabled
        }

        // Update Cloudflare
        if req.CloudflareToken != "" {
            cfg.Cloudflare.Token = req.CloudflareToken
        }
        if req.CloudflareDomain != "" {
            cfg.Cloudflare.Domain = req.CloudflareDomain
        }

        // Save config
        if err := config.SaveConfig(cfg, config.DefaultPath); err != nil {
            http.Error(w, "Failed to save config", http.StatusInternalServerError)
            return
        }

        // Restart cloudflared if token changed
        if req.CloudflareToken != "" {
            if err := cloudflare.RestartTunnel(); err != nil {
                // Non-critical error, just log
                json.NewEncoder(w).Encode(map[string]interface{}{
                    "success": true,
                    "warning": "Config saved but failed to restart tunnel: " + err.Error(),
                })
                return
            }
        }

        json.NewEncoder(w).Encode(map[string]bool{"success": true})
    }
}

func SettingsDeleteUserHandler(cfg *config.Config) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodDelete {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        // Remove admin user
        newUsers := []config.User{}
        for _, u := range cfg.Users {
            if u.Username != "admin" {
                newUsers = append(newUsers, u)
            }
        }
        cfg.Users = newUsers

        // Save config
        if err := config.SaveConfig(cfg, config.DefaultPath); err != nil {
            http.Error(w, "Failed to save config", http.StatusInternalServerError)
            return
        }

        json.NewEncoder(w).Encode(map[string]bool{"success": true})
    }
}