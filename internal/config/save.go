package config

import (
    "os"

    "gopkg.in/yaml.v3"
)

func SaveConfig(cfg *Config, path string) error {
    data, err := yaml.Marshal(cfg)
    if err != nil {
        return err
    }

    return os.WriteFile(path, data, 0644)
}