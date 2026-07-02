package router

import (
    "net/http"

    "remoteshell/remoteshell/internal/config"
    "remoteshell/remoteshell/internal/server/handler"
    "remoteshell/remoteshell/internal/server/middleware"
    "remoteshell/remoteshell/internal/server/websocket"
    "remoteshell/remoteshell/internal/service/ttyd"
    "remoteshell/remoteshell/internal/server/web"
)

func NewRouter(cfg *config.Config, ttydManager *ttyd.Manager) http.Handler {
    // Create a new ServeMux
    mux := http.NewServeMux()

    // API routes
    apiMux := http.NewServeMux()

    // Auth routes
    apiMux.HandleFunc("POST /login", handler.AuthHandler(cfg))
    apiMux.HandleFunc("POST /logout", handler.LogoutHandler(cfg))

    // Setup routes
    apiMux.HandleFunc("GET /setup", handler.SetupHandler(cfg))

    // Terminal routes
    apiMux.HandleFunc("POST /terminal/start", handler.TerminalStartHandler(ttydManager))
    apiMux.HandleFunc("POST /terminal/stop", handler.TerminalStopHandler(ttydManager))
    apiMux.HandleFunc("GET /terminal/status", handler.TerminalStatusHandler(ttydManager))

    // Settings routes
    apiMux.HandleFunc("GET /settings", handler.SettingsGetHandler(cfg))
    apiMux.HandleFunc("POST /settings", handler.SettingsPostHandler(cfg))
    apiMux.HandleFunc("DELETE /settings/user", handler.SettingsDeleteUserHandler(cfg))

    // Docker routes (placeholder for v0.01)
    apiMux.HandleFunc("GET /docker", handler.DockerHandler())

    // System routes
    apiMux.HandleFunc("GET /system/info", handler.SystemInfoHandler())

    // WebSocket route for terminal proxy
    apiMux.HandleFunc("GET /terminal/ws", websocket.ProxyHandler(cfg, ttydManager))

    // Wrap API routes with middleware
    apiHandler := middleware.Logger()(
        middleware.CORS()(
            middleware.AuthMiddleware(cfg)(apiMux),
        ),
    )

    // Mount API routes under /api/
    mux.Handle("/api/", http.StripPrefix("/api", apiHandler))

    // Serve static frontend files
    staticFS := web.StaticFiles()
    mux.Handle("/", staticFS)

    return mux
}