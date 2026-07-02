package middleware

import (
    "context"
    "net/http"
    "time"

    "remoteshell/remoteshell/internal/config"
)

type contextKey string

const UserContextKey contextKey = "user"

func AuthMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Skip auth for login and setup endpoints
            if r.URL.Path == "/api/login" || 
               r.URL.Path == "/api/logout" ||
               r.URL.Path == "/api/setup" {
                next.ServeHTTP(w, r)
                return
            }

            // Check if users exist
            if len(cfg.Users) == 0 {
                http.Error(w, `{"error":"setup_required","message":"No users configured"}`, http.StatusUnauthorized)
                return
            }

            // Get cookie
            cookie, err := r.Cookie("session_token")
            if err != nil {
                http.Error(w, `{"error":"unauthorized","message":"No session token"}`, http.StatusUnauthorized)
                return
            }

            // Validate token
            expiry, exists := cfg.Session.Tokens[cookie.Value]
            if !exists {
                http.Error(w, `{"error":"unauthorized","message":"Invalid session"}`, http.StatusUnauthorized)
                return
            }

            // Check expiry
            if time.Now().After(expiry) {
                delete(cfg.Session.Tokens, cookie.Value)
                http.Error(w, `{"error":"unauthorized","message":"Session expired"}`, http.StatusUnauthorized)
                return
            }

            // Refresh expiry
            cfg.Session.Tokens[cookie.Value] = time.Now().Add(24 * time.Hour)

            // Get username from config (single user mode, use first user)
            var username string
            if len(cfg.Users) > 0 {
                username = cfg.Users[0].Username
            }

            // Add user to context
            ctx := context.WithValue(r.Context(), UserContextKey, username)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

func GetUserFromContext(ctx context.Context) string {
    user, ok := ctx.Value(UserContextKey).(string)
    if !ok {
        return ""
    }
    return user
}