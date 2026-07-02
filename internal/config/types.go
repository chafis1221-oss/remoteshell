package config

import "time"

type Config struct {
    Port       int        `yaml:"port"`
    TtydPort   int        `yaml:"ttyd_port"`
    Features   Features   `yaml:"features"`
    Users      []User     `yaml:"users"`
    Cloudflare Cloudflare `yaml:"cloudflare"`
    Session    Session    `yaml:"-"` // not stored, runtime only
}

type Features struct {
    Docker bool `yaml:"docker"`
    Files  bool `yaml:"files"`
}

type User struct {
    Username string `yaml:"username"`
    Password string `yaml:"password"` // bcrypt hash
}

type Cloudflare struct {
    Token  string `yaml:"token"`
    Domain string `yaml:"domain"`
}

type Session struct {
    Tokens map[string]time.Time `yaml:"-"` // token -> expiry
}