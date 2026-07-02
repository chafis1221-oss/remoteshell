package handler

import (
    "encoding/json"
    "net/http"
    "runtime"
)

type SystemInfo struct {
    GoVersion  string `json:"go_version"`
    OS         string `json:"os"`
    Arch       string `json:"arch"`
    NumCPU     int    `json:"num_cpu"`
}

func SystemInfoHandler() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        info := SystemInfo{
            GoVersion: runtime.Version(),
            OS:        runtime.GOOS,
            Arch:      runtime.GOARCH,
            NumCPU:    runtime.NumCPU(),
        }

        json.NewEncoder(w).Encode(info)
    }
}