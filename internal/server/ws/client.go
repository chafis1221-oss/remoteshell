package websocket

import (
    "log"
    "net/http"

    "github.com/gorilla/websocket"
)

// Client represents a single WebSocket connection
// Used for future multi-user support
type Client struct {
    Hub    *Hub
    Conn   *websocket.Conn
    Send   chan []byte
    User   string
    Active bool
}

// NewClient creates a new WebSocket client
func NewClient(hub *Hub, conn *websocket.Conn, user string) *Client {
    return &Client{
        Hub:    hub,
        Conn:   conn,
        Send:   make(chan []byte, 256),
        User:   user,
        Active: true,
    }
}

// ReadPump pumps messages from the WebSocket connection to the hub
func (c *Client) ReadPump() {
    defer func() {
        c.Hub.unregister <- c
        c.Conn.Close()
    }()

    // Set read limit
    c.Conn.SetReadLimit(512 * 1024) // 512KB

    for {
        _, message, err := c.Conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                log.Printf("WebSocket read error: %v", err)
            }
            break
        }

        // For v0.01, just echo back or forward to ttyd
        // In actual usage, we don't use this hub for terminal, it's just for future
        c.Hub.broadcast <- message
    }
}

// WritePump pumps messages from the hub to the WebSocket connection
func (c *Client) WritePump() {
    defer c.Conn.Close()

    for {
        select {
        case message, ok := <-c.Send:
            if !ok {
                c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }

            c.Conn.SetWriteDeadline(websocket.DefaultWriteDeadline)
            if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
                return
            }
        }
    }
}

// ServeWebSocket handles WebSocket upgrade requests (kept for future use)
func ServeWebSocket(hub *Hub, w http.ResponseWriter, r *http.Request, user string) error {
    upgrader := websocket.Upgrader{
        CheckOrigin: func(r *http.Request) bool {
            return true
        },
    }

    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        return err
    }

    client := NewClient(hub, conn, user)
    hub.register <- client

    // Start pumps
    go client.WritePump()
    go client.ReadPump()

    return nil
}