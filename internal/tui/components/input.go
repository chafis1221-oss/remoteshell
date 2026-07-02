package components

import (
    "github.com/charmbracelet/lipgloss"
)

type InputField struct {
    Label    string
    Value    string
    Masked   bool
    Focused  bool
    Error    string
}

func RenderInput(fields []InputField) string {
    var s string

    for _, field := range fields {
        label := field.Label + ": "
        value := field.Value

        if field.Masked && value != "" {
            value = "********"
        }

        style := lipgloss.NewStyle()
        if field.Focused {
            style = style.Background(lipgloss.Color("4"))
        }

        if field.Error != "" {
            s += lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render("❌ "+field.Error) + "\n"
        }

        s += style.Render(label + value) + "\n"
    }

    return s
}