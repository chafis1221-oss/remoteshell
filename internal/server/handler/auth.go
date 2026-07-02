package handler

import (
    "encoding/json"
    "net/http"
    "time"

    "remoteshell/remoteshell/internal/config"
    "remoteshell/remoteshell/internal/util"
)

type LoginRequest struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

type LoginResponse struct {
    Success bool   `json:"success"`
    Error   string `json:"error,omitempty"`
    SetupRequired bool `json:"setup_required,omitempty"`
}

func AuthHandler(cfg *config.Config) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        // Check if users exist
        if len(cfg.Users) == 0 {
            json.NewEncoder(w).Encode(LoginResponse{
                Success: false,
                SetupRequired: true,
                Error: "No users configured. Run 'remoteshell setup'",
            })
            return
        }

        var req LoginRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            http.Error(w, "Invalid request", http.StatusBadRequest)
            return
        }

        // Find user
        var foundUser *config.User
        for _, u := range cfg.Users {
            if u.Username == req.Username {
                foundUser = &u
                break
            }
        }

        if foundUser == nil {
            json.NewEncoder(w).Encode(LoginResponse{
                Success: false,
                Error: "Invalid username or password",
            })
            return
        }

        // Check password
        if !util.CheckPasswordHash(req.Password, foundUser.Password) {
            json.NewEncoder(w).Encode(LoginResponse{
                Success: false,
                Error: "Invalid username or password",
            })
            return
        }

        // Generate token
        token, err := util.GenerateRandomToken()
        if err != nil {
            http.Error(w, "Failed to generate token", http.StatusInternalServerError)
            return
        }

        // Store token in session
        cfg.Session.Tokens[token] = time.Now().Add(24 * time.Hour)

        // Set cookie
        http.SetCookie(w, &http.Cookie{
            Name:     "session_token",
            Value:    token,
            Path:     "/",
            HttpOnly: true,
            Secure:   false, // Set to true in production with HTTPS
            SameSite: http.SameSiteLaxMode,
            MaxAge:   86400, // 24 hours
        })

        json.NewEncoder(w).Encode(LoginResponse{
            Success: true,
        })
    }
}

func LogoutHandler(cfg *config.Config) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        // Get cookie
        cookie, err := r.Cookie("session_token")
        if err == nil {
            // Remove token from session
            delete(cfg.Session.Tokens, cookie.Value)
        }

        // Clear cookie
        http.SetCookie(w, &http.Cookie{
            Name:     "session_token",
            Value:    "",
            Path:     "/",
            HttpOnly: true,
            Secure:   false,
            SameSite: http.SameSiteLaxMode,
            MaxAge:   -1,
        })

        w.WriteHeader(http.StatusOK)
        json.NewEncoder(w).Encode(map[string]bool{"success": true})
    }
}