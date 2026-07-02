package cli

import (
    "fmt"
    "os"

    "github.com/spf13/cobra"
)

var (
    Version   = "0.01"
    GitCommit = "unknown"
    BuildTime = "unknown"
)

var rootCmd = &cobra.Command{
    Use:   "remoteshell",
    Short: "RemoteShell - Web-based terminal for Linux",
    Long: `RemoteShell is a lightweight web-based terminal for headless Linux servers.
    
Complete documentation is available at https://github.com/remoteshell/remoteshell`,
    Version: Version,
}

func Execute() error {
    rootCmd.AddCommand(setupCmd)
    rootCmd.AddCommand(startCmd)
    rootCmd.AddCommand(stopCmd)
    rootCmd.AddCommand(versionCmd)

    // Add persistent flags
    rootCmd.PersistentFlags().StringP("config", "c", "/etc/remoteshell/config.yaml", "config file path")

    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        return err
    }
    return nil
}