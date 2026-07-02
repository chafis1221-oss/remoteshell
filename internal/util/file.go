package util

import (
    "os"
    "path/filepath"
)

func FileExists(path string) bool {
    _, err := os.Stat(path)
    return err == nil
}

func EnsureDir(path string) error {
    return os.MkdirAll(path, 0755)
}

func EnsureFile(path string, content string, perm os.FileMode) error {
    dir := filepath.Dir(path)
    if err := EnsureDir(dir); err != nil {
        return err
    }
    return os.WriteFile(path, []byte(content), perm)
}

func ReadFile(path string) (string, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return "", err
    }
    return string(data), nil
}