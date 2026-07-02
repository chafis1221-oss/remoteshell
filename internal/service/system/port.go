package system

import (
    "fmt"
    "net"
)

func IsPortAvailable(port int) bool {
    ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
    if err != nil {
        return false
    }
    ln.Close()
    return true
}

func GetAvailablePort() (int, error) {
    for port := 8080; port < 9000; port++ {
        if IsPortAvailable(port) {
            return port, nil
        }
    }
    return 0, fmt.Errorf("no free ports found")
}