package config

import "time"

func DefaultConfig() *Config {
    return &Config{
        Port:     8080,
        TtydPort: 7681,
        Features: Features{
            Docker: false,
            Files:  false,
        },
        Users: []User{},
        Cloudflare: Cloudflare{
            Token:  "",
            Domain: "",
        },
        Session: Session{
            Tokens: make(map[string]time.Time),
        },
    }
}