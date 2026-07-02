package main

import (
    "os"

    "remoteshell/remoteshell/internal/cli"
)

func main() {
    if err := cli.Execute(); err != nil {
        os.Exit(1)
    }
}