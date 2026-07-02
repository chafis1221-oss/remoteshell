package ttyd

import (
    "fmt"
    "os"
)

type TtydProcess struct {
    PID  int
    Port int
}

func NewTtydProcess(pid int, port int) *TtydProcess {
    return &TtydProcess{
        PID:  pid,
        Port: port,
    }
}

func (p *TtydProcess) Kill() error {
    process, err := os.FindProcess(p.PID)
    if err != nil {
        return fmt.Errorf("process not found: %w", err)
    }

    if err := process.Kill(); err != nil {
        return fmt.Errorf("failed to kill process: %w", err)
    }

    return nil
}

func (p *TtydProcess) IsRunning() bool {
    process, err := os.FindProcess(p.PID)
    if err != nil {
        return false
    }

    // Signal 0 checks if process exists
    if err := process.Signal(os.Signal(nil)); err != nil {
        return false
    }

    return true
}