package websocket

import (
    "fmt"
    "log"
    "net/http"
    "net/url"

    "remoteshell/remoteshell/internal/config"
    "remoteshell/remoteshell/internal/server/middleware"
    "remoteshell/remoteshell/internal/service/ttyd"

    "github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        // Allow all origins for now (can be restricted in production)
        return true
    },
}

func ProxyHandler(cfg *config.Config, ttydManager *ttyd.Manager) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        // Check if terminal is running
        if !ttydManager.IsRunning() {
            http.Error(w, "Terminal is not running", http.StatusServiceUnavailable)
            return
        }

        // Upgrade connection to WebSocket
        clientConn, err := upgrader.Upgrade(w, r, nil)
        if err != nil {
            log.Printf("Failed to upgrade WebSocket: %v", err)
            return
        }
        defer clientConn.Close()

        // Get user from context (set by auth middleware)
        user := middleware.GetUserFromContext(r.Context())
        if user == "" {
            clientConn.WriteMessage(websocket.TextMessage, []byte("Unauthorized"))
            return
        }

        // Connect to ttyd WebSocket
        ttydURL := fmt.Sprintf("ws://127.0.0.1:%d/ws", cfg.TtydPort)
        ttydConn, _, err := websocket.DefaultDialer.Dial(ttydURL, nil)
        if err != nil {
            log.Printf("Failed to connect to ttyd: %v", err)
            clientConn.WriteMessage(websocket.TextMessage, []byte("Failed to connect to terminal"))
            return
        }
        defer ttydConn.Close()

        log.Printf("WebSocket proxy established for user: %s", user)

        // Proxy messages between client and ttyd
        errChan := make(chan error, 2)

        // Client -> ttyd
        go func() {
            for {
                msgType, msg, err := clientConn.ReadMessage()
                if err != nil {
                    errChan <- fmt.Errorf("client read error: %w", err)
                    return
                }
                if err := ttydConn.WriteMessage(msgType, msg); err != nil {
                    errChan <- fmt.Errorf("ttyd write error: %w", err)
                    return
                }
            }
        }()

        // ttyd -> Client
        go func() {
            for {
                msgType, msg, err := ttydConn.ReadMessage()
                if err != nil {
                    errChan <- fmt.Errorf("ttyd read error: %w", err)
                    return
                }
                if err := clientConn.WriteMessage(msgType, msg); err != nil {
                    errChan <- fmt.Errorf("client write error: %w", err)
                    return
                }
            }
        }()

        // Wait for any error
        err = <-errChan
        if err != nil {
            log.Printf("WebSocket proxy ended: %v", err)
        }
    }
}