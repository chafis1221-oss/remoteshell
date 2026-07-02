package config

import (
    "os"
    "time"

    "gopkg.in/yaml.v3"
)

const DefaultPath = "/etc/remoteshell/config.yaml"

func LoadConfig(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }

    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }

    // Init session map
    cfg.Session.Tokens = make(map[string]time.Time)

    return &cfg, nil
}