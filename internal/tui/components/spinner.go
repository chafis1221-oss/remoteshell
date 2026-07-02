package components

import (
    "fmt"
    "time"
)

type Spinner struct {
    frames  []string
    current int
    done    bool
}

func NewSpinner() *Spinner {
    return &Spinner{
        frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
    }
}

func (s *Spinner) Next() string {
    if s.done {
        return "✓"
    }
    frame := s.frames[s.current]
    s.current = (s.current + 1) % len(s.frames)
    return frame
}

func (s *Spinner) Done() {
    s.done = true
}

func (s *Spinner) Reset() {
    s.current = 0
    s.done = false
}

// SpinnerWithText returns a spinner with text
func SpinnerWithText(text string, done bool) string {
    spinner := NewSpinner()
    if done {
        spinner.Done()
        return fmt.Sprintf("%s %s", spinner.Next(), text)
    }
    return fmt.Sprintf("%s %s", spinner.Next(), text)
}