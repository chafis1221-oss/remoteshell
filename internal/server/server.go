package server

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "time"

    "remoteshell/remoteshell/internal/config"
    "remoteshell/remoteshell/internal/server/router"
    "remoteshell/remoteshell/internal/service/ttyd"
)

type Server struct {
    httpServer  *http.Server
    config      *config.Config
    ttydManager *ttyd.Manager
}

func NewServer(cfg *config.Config, ttydManager *ttyd.Manager) *Server {
    return &Server{
        config:      cfg,
        ttydManager: ttydManager,
    }
}

func (s *Server) Start(addr string, devMode bool) error {
    // Create router
    mux := router.NewRouter(s.config, s.ttydManager)

    // Create HTTP server
    s.httpServer = &http.Server{
        Addr:         addr,
        Handler:      mux,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Start server
    log.Printf("RemoteShell server listening on %s", addr)
    if devMode {
        log.Println("Development mode: serving frontend from Vite dev server")
        // In dev mode, we still serve API from this server
        // Frontend is served by Vite on port 5173
    }

    if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        return fmt.Errorf("server error: %w", err)
    }

    return nil
}

func (s *Server) Stop() error {
    if s.httpServer == nil {
        return nil
    }

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    log.Println("Shutting down HTTP server...")
    if err := s.httpServer.Shutdown(ctx); err != nil {
        return fmt.Errorf("server shutdown error: %w", err)
    }

    log.Println("HTTP server stopped")
    return nil
}