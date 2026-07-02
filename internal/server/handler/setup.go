package handler

import (
    "encoding/json"
    "net/http"

    "remoteshell/remoteshell/internal/config"
)

type SetupStatus struct {
    SetupRequired bool `json:"setup_required"`
    HasUsers      bool `json:"has_users"`
}

func SetupHandler(cfg *config.Config) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodGet {
            // Check if setup is required
            hasUsers := len(cfg.Users) > 0
            json.NewEncoder(w).Encode(SetupStatus{
                SetupRequired: !hasUsers,
                HasUsers:      hasUsers,
            })
            return
        }

        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}