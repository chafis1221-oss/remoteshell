package system

import (
    "os"
    "runtime"
    "strconv"
    "strings"
)

type SystemInfo struct {
    GoVersion string `json:"go_version"`
    OS        string `json:"os"`
    Arch      string `json:"arch"`
    NumCPU    int    `json:"num_cpu"`
    Hostname  string `json:"hostname"`
}

func GetSystemInfo() (*SystemInfo, error) {
    hostname, err := os.Hostname()
    if err != nil {
        hostname = "unknown"
    }

    return &SystemInfo{
        GoVersion: runtime.Version(),
        OS:        runtime.GOOS,
        Arch:      runtime.GOARCH,
        NumCPU:    runtime.NumCPU(),
        Hostname:  hostname,
    }, nil
}