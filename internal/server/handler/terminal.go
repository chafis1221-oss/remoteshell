package handler

import (
    "encoding/json"
    "net/http"

    "remoteshell/remoteshell/internal/service/ttyd"
)

type TerminalResponse struct {
    Running bool   `json:"running"`
    Error   string `json:"error,omitempty"`
    Port    int    `json:"port,omitempty"`
}

type TerminalStartRequest struct {
    TtydPort int `json:"ttyd_port"`
}

func TerminalStartHandler(manager *ttyd.Manager) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        // Check if already running
        if manager.IsRunning() {
            json.NewEncoder(w).Encode(TerminalResponse{
                Running: true,
                Port:    manager.GetPort(),
            })
            return
        }

        // Start terminal
        if err := manager.Start(); err != nil {
            http.Error(w, "Failed to start terminal: "+err.Error(), http.StatusInternalServerError)
            return
        }

        json.NewEncoder(w).Encode(TerminalResponse{
            Running: true,
            Port:    manager.GetPort(),
        })
    }
}

func TerminalStopHandler(manager *ttyd.Manager) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        if !manager.IsRunning() {
            json.NewEncoder(w).Encode(TerminalResponse{
                Running: false,
                Error:   "Terminal is not running",
            })
            return
        }

        if err := manager.Stop(); err != nil {
            http.Error(w, "Failed to stop terminal: "+err.Error(), http.StatusInternalServerError)
            return
        }

        json.NewEncoder(w).Encode(TerminalResponse{
            Running: false,
        })
    }
}

func TerminalStatusHandler(manager *ttyd.Manager) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        isRunning := manager.IsRunning()
        resp := TerminalResponse{
            Running: isRunning,
        }
        if isRunning {
            resp.Port = manager.GetPort()
        }

        json.NewEncoder(w).Encode(resp)
    }
}