package handler

import (
    "encoding/json"
    "net/http"
)

type DockerResponse struct {
    Active   bool   `json:"active"`
    Message  string `json:"message,omitempty"`
    Placeholder bool `json:"placeholder"`
}

func DockerHandler() http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        // v0.01: Always return placeholder
        json.NewEncoder(w).Encode(DockerResponse{
            Active:   false,
            Message:  "Docker Monitor akan tersedia di v0.02",
            Placeholder: true,
        })
    }
}