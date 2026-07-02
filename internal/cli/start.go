package cli

import (
    "fmt"
    "os"
    "os/signal"
    "syscall"

    "remoteshell/remoteshell/internal/app"

    "github.com/spf13/cobra"
)

var devMode bool

var startCmd = &cobra.Command{
    Use:   "start",
    Short: "Start the RemoteShell server",
    Long: `Start the RemoteShell HTTP server and ttyd daemon.

The server will listen on the port specified in config.yaml (default: 8080).
ttyd will listen on localhost only (127.0.0.1) on the ttyd_port (default: 7681).`,
    Run: func(cmd *cobra.Command, args []string) {
        // Check if ttyd exists
        ttydPaths := []string{
            "/usr/local/bin/ttyd",
            "/usr/bin/ttyd",
        }
        ttydFound := false
        for _, path := range ttydPaths {
            if _, err := os.Stat(path); err == nil {
                ttydFound = true
                break
            }
        }
        if !ttydFound {
            fmt.Println("❌ Error: ttyd not found.")
            fmt.Println("Please run install.sh first or install ttyd manually:")
            fmt.Println("  curl -L https://github.com/tsl0922/ttyd/releases/latest/download/ttyd -o /usr/local/bin/ttyd")
            fmt.Println("  chmod +x /usr/local/bin/ttyd")
            os.Exit(1)
        }

        // Create app
        a, err := app.NewApp()
        if err != nil {
            fmt.Printf("❌ Failed to initialize app: %v\n", err)
            os.Exit(1)
        }

        // Handle signals
        sigChan := make(chan os.Signal, 1)
        signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

        go func() {
            <-sigChan
            fmt.Println("\n🛑 Shutting down...")
            if err := a.Stop(); err != nil {
                fmt.Printf("Error during shutdown: %v\n", err)
            }
            os.Exit(0)
        }()

        // Start server
        fmt.Printf("🚀 RemoteShell v%s starting...\n", Version)
        fmt.Printf("📡 Listening on: http://0.0.0.0:%d\n", a.Config.Port)
        fmt.Printf("🔌 ttyd on: 127.0.0.1:%d\n", a.Config.TtydPort)
        fmt.Println("Press Ctrl+C to stop")

        if err := a.Start(devMode); err != nil {
            fmt.Printf("❌ Server error: %v\n", err)
            os.Exit(1)
        }
    },
}

func init() {
    startCmd.Flags().BoolVar(&devMode, "dev", false, "Run in development mode (frontend proxy to Vite)")
}