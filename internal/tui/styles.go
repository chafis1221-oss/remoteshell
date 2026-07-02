package tui

import (
    "github.com/charmbracelet/lipgloss"
)

var (
    TitleStyle = lipgloss.NewStyle().
        Bold(true).
        Foreground(lipgloss.Color("6")).
        MarginBottom(1)

    SuccessStyle = lipgloss.NewStyle().
        Foreground(lipgloss.Color("2")).
        Bold(true)

    ErrorStyle = lipgloss.NewStyle().
        Foreground(lipgloss.Color("1")).
        Bold(true)

    WarningStyle = lipgloss.NewStyle().
        Foreground(lipgloss.Color("3"))

    DimStyle = lipgloss.NewStyle().
        Faint(true)

    CheckedStyle = lipgloss.NewStyle().
        Foreground(lipgloss.Color("2"))

    UncheckedStyle = lipgloss.NewStyle().
        Foreground(lipgloss.Color("7"))

    DisabledStyle = lipgloss.NewStyle().
        Faint(true)

    FocusedStyle = lipgloss.NewStyle().
        Background(lipgloss.Color("4")).
        Foreground(lipgloss.Color("15"))

    BorderStyle = lipgloss.NewStyle().
        Border(lipgloss.RoundedBorder()).
        BorderForeground(lipgloss.Color("4")).
        Padding(1, 2)
)