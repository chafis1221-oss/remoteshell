package tui

import (
    "fmt"
    "os"

    "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/lipgloss"
)

type SetupResult struct {
    AdminUser        User
    Features         Features
    CloudflareToken  string
    CloudflareDomain string
}

type User struct {
    Username string
    Password string
}

type Features struct {
    Docker bool
    Files  bool
}

func RunSetup(cfg interface{}, resetAdmin bool) (*SetupResult, error) {
    // Initialize model
    model := NewSetupModel(cfg, resetAdmin)

    // Run program
    p := tea.NewProgram(model, tea.WithAltScreen())
    finalModel, err := p.Run()
    if err != nil {
        return nil, err
    }

    m, ok := finalModel.(*SetupModel)
    if !ok {
        return nil, fmt.Errorf("unexpected model type")
    }

    if m.cancelled {
        return nil, fmt.Errorf("setup cancelled")
    }

    return &SetupResult{
        AdminUser: User{
            Username: m.username,
            Password: m.password,
        },
        Features: Features{
            Docker: m.dockerEnabled,
            Files:  m.filesEnabled,
        },
        CloudflareToken:  m.cfToken,
        CloudflareDomain: m.cfDomain,
    }, nil
}

type SetupModel struct {
    // State
    currentStep int
    cancelled   bool

    // Checklist
    terminalEnabled bool
    dockerEnabled   bool
    filesEnabled    bool
    dockerDetected  bool

    // User input
    username   string
    password   string
    confirmPwd string

    // Cloudflare
    cfToken  string
    cfDomain string

    // Config for detecting existing settings
    existingCfg interface{}
    resetAdmin  bool

    // UI state
    focused   int
    inputMode bool
}

func NewSetupModel(cfg interface{}, resetAdmin bool) *SetupModel {
    m := &SetupModel{
        currentStep:     0,
        terminalEnabled: true,
        dockerEnabled:   false,
        filesEnabled:    false,
        username:        "admin",
        existingCfg:     cfg,
        resetAdmin:      resetAdmin,
        focused:         0,
    }

    // Auto-detect docker
    m.dockerDetected = checkDockerInstalled()
    if m.dockerDetected {
        m.dockerEnabled = true
    }

    return m
}

func (m *SetupModel) Init() tea.Cmd {
    return nil
}

func (m *SetupModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        switch msg.String() {
        case "ctrl+c", "q":
            m.cancelled = true
            return m, tea.Quit

        case "enter":
            if m.inputMode {
                return m, nil
            }
            if m.currentStep == 0 {
                m.currentStep = 1
            } else if m.currentStep == 1 {
                m.currentStep = 2
            } else if m.currentStep == 2 {
                // Validate and finish
                if m.validate() {
                    return m, tea.Quit
                }
            }

        case "up", "down":
            if m.inputMode {
                return m, nil
            }
            // Navigate checklist
            if m.currentStep == 0 {
                if msg.String() == "down" {
                    m.focused = min(m.focused+1, 2)
                } else if msg.String() == "up" {
                    m.focused = max(m.focused-1, 0)
                }
            }

        case "space":
            if m.inputMode {
                return m, nil
            }
            // Toggle checkbox
            if m.currentStep == 0 {
                switch m.focused {
                case 0:
                    // Terminal always enabled
                case 1:
                    if !m.dockerDetected {
                        m.dockerEnabled = !m.dockerEnabled
                    }
                case 2:
                    m.filesEnabled = !m.filesEnabled
                }
            }

        default:
            // Handle input fields
            if m.inputMode {
                switch m.currentStep {
                case 1:
                    m.handleUserInput(msg.String())
                case 2:
                    m.handleCFInput(msg.String())
                }
            }
        }
    }

    return m, nil
}

func (m *SetupModel) View() string {
    switch m.currentStep {
    case 0:
        return m.renderChecklist()
    case 1:
        return m.renderUserInput()
    case 2:
        return m.renderCloudflare()
    default:
        return "Setup complete!"
    }
}

func (m *SetupModel) renderChecklist() string {
    var s string

    s += lipgloss.NewStyle().Bold(true).Render("📦 RemoteShell Setup - Fitur\n")
    s += "\n"

    // Terminal
    checkbox := "[✓]"
    label := "Terminal - core"
    if m.terminalEnabled {
        s += lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Render(checkbox + " " + label + " (wajib)\n")
    }

    // Docker
    checkbox = "[ ]"
    label = "Docker Monitor"
    if m.dockerEnabled {
        checkbox = "[✓]"
    }
    if m.dockerDetected {
        label += " (Sudah terinstall)"
    }
    if m.focused == 1 {
        s += lipgloss.NewStyle().Background(lipgloss.Color("4")).Render(checkbox + " " + label + "\n")
    } else {
        s += checkbox + " " + label + "\n"
    }

    // File Manager
    checkbox = "[ ]"
    label = "File Manager"
    if m.filesEnabled {
        checkbox = "[✓]"
    }
    if m.focused == 2 {
        s += lipgloss.NewStyle().Background(lipgloss.Color("4")).Render(checkbox + " " + label + "\n")
    } else {
        s += checkbox + " " + label + "\n"
    }

    s += "\n"
    s += lipgloss.NewStyle().Faint(true).Render("⬆/⬇ navigasi, [SPACE] toggle, [ENTER] lanjut\n")
    s += lipgloss.NewStyle().Faint(true).Render("[q] keluar")

    return s
}

func (m *SetupModel) renderUserInput() string {
    var s string

    s += lipgloss.NewStyle().Bold(true).Render("👤 Buat User Admin\n")
    s += "\n"

    // Username
    s += "Username: "
    if m.username == "" {
        s += "admin"
    } else {
        s += m.username
    }
    s += "\n"

    // Password
    s += "Password: "
    if m.password != "" {
        s += "********"
    }
    s += "\n"

    // Confirm password
    s += "Konfirmasi: "
    if m.confirmPwd != "" {
        s += "********"
    }
    s += "\n"

    s += "\n"
    if m.password != "" && m.confirmPwd != "" && m.password != m.confirmPwd {
        s += lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render("❌ Password tidak cocok!\n")
    } else if m.password != "" && len(m.password) < 6 {
        s += lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Render("⚠️  Password minimal 6 karakter\n")
    }

    s += "\n"
    s += lipgloss.NewStyle().Faint(true).Render("[ENTER] lanjut, [q] keluar")

    return s
}

func (m *SetupModel) renderCloudflare() string {
    var s string

    s += lipgloss.NewStyle().Bold(true).Render("☁️  Cloudflare Tunnel (Opsional)\n")
    s += "\n"

    s += "Token: "
    if m.cfToken != "" {
        s += m.cfToken
    }
    s += "\n"

    s += "Domain: "
    if m.cfDomain != "" {
        s += m.cfDomain
    }
    s += "\n"

    s += "\n"
    s += lipgloss.NewStyle().Faint(true).Render("Kosongkan untuk skip\n")
    s += lipgloss.NewStyle().Faint(true).Render("[ENTER] selesai, [q] keluar")

    return s
}

func (m *SetupModel) validate() bool {
    if m.username == "" {
        m.username = "admin"
    }
    if m.password == "" || len(m.password) < 6 {
        return false
    }
    if m.password != m.confirmPwd {
        return false
    }
    return true
}

func (m *SetupModel) handleUserInput(key string) {
    // Simple input handling - akan diimplementasikan lebih baik dengan textinput
    // Untuk sekarang, kita skip karena butuh komponen textinput dari bubbletea
}

func (m *SetupModel) handleCFInput(key string) {
    // Sama seperti di atas
}

func checkDockerInstalled() bool {
    // Cek apakah docker ada di PATH
    _, err := os.Stat("/usr/bin/docker")
    if err != nil {
        _, err = os.Stat("/usr/local/bin/docker")
    }
    return err == nil
}

func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}

func max(a, b int) int {
    if a > b {
        return a
    }
    return b
}