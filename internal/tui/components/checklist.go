package components

import (
    "github.com/charmbracelet/lipgloss"
)

type ChecklistItem struct {
    Label    string
    Selected bool
    Disabled bool
    Note     string
}

func RenderChecklist(items []ChecklistItem, focused int) string {
    var s string

    for i, item := range items {
        checkbox := "[ ]"
        if item.Selected {
            checkbox = "[✓]"
        }

        label := item.Label
        if item.Note != "" {
            label += " " + lipgloss.NewStyle().Faint(true).Render("("+item.Note+")")
        }

        style := lipgloss.NewStyle()
        if item.Disabled {
            style = style.Faint(true)
        }
        if i == focused && !item.Disabled {
            style = style.Background(lipgloss.Color("4"))
        }

        s += style.Render(checkbox + " " + label) + "\n"
    }

    return s
}