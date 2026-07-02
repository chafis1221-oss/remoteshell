package ttyd

import (
    "fmt"
    "log"
    "os"
    "os/exec"
    "sync"
    "time"
)

type Manager struct {
    port     int
    cmd      *exec.Cmd
    mu       sync.RWMutex
    running  bool
    pid      int
    stopChan chan struct{}
}

func NewManager(port int) *Manager {
    return &Manager{
        port:     port,
        running:  false,
        stopChan: make(chan struct{}),
    }
}

func (m *Manager) Start() error {
    m.mu.Lock()
    defer m.mu.Unlock()

    if m.running {
        return fmt.Errorf("terminal already running on port %d", m.port)
    }

    // Check if ttyd exists
    ttydPath := "/usr/local/bin/ttyd"
    if _, err := os.Stat(ttydPath); err != nil {
        return fmt.Errorf("ttyd not found at %s, please install first", ttydPath)
    }

    // Build command
    args := []string{
        "-p", fmt.Sprintf("%d", m.port),
        "-W",                 // Allow websocket connections from any origin
        "-B", "127.0.0.1",   // Bind to localhost only
        "-k", "60",           // Keepalive interval
        "bash",               // Shell to run
    }

    cmd := exec.Command(ttydPath, args...)
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    // Start process
    if err := cmd.Start(); err != nil {
        return fmt.Errorf("failed to start ttyd: %w", err)
    }

    m.cmd = cmd
    m.pid = cmd.Process.Pid
    m.running = true

    log.Printf("ttyd started on 127.0.0.1:%d (pid: %d)", m.port, m.pid)

    // Monitor process in background
    go m.monitor()

    return nil
}

func (m *Manager) Stop() error {
    m.mu.Lock()
    defer m.mu.Unlock()

    if !m.running || m.cmd == nil {
        return fmt.Errorf("terminal is not running")
    }

    log.Printf("Stopping ttyd (pid: %d)", m.pid)

    // Kill process
    if err := m.cmd.Process.Kill(); err != nil {
        return fmt.Errorf("failed to kill ttyd: %w", err)
    }

    // Wait for process to exit
    if _, err := m.cmd.Process.Wait(); err != nil {
        log.Printf("ttyd wait error: %v", err)
    }

    m.running = false
    m.cmd = nil
    m.pid = 0

    log.Println("ttyd stopped")
    return nil
}

func (m *Manager) IsRunning() bool {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.running
}

func (m *Manager) GetPort() int {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.port
}

func (m *Manager) GetPID() int {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.pid
}

// monitor checks if the process is still alive
func (m *Manager) monitor() {
    for {
        time.Sleep(5 * time.Second)

        m.mu.RLock()
        if !m.running || m.cmd == nil {
            m.mu.RUnlock()
            return
        }
        m.mu.RUnlock()

        // Check if process is still running
        if err := m.cmd.Process.Signal(os.Signal(nil)); err != nil {
            // Process is dead
            m.mu.Lock()
            m.running = false
            m.cmd = nil
            m.pid = 0
            m.mu.Unlock()
            log.Println("ttyd process died unexpectedly")
            break
        }
    }
}