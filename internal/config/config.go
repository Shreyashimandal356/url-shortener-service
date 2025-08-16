package config

import (
    "log"
    "os"
)

type Config struct {
    Port        string
    BaseURL     string
    DatabaseURL string
    HashSalt    string
}

func getenv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}

func Load() *Config {
    cfg := &Config{
        Port:        getenv("PORT", "8080"),
        BaseURL:     getenv("BASE_URL", "http://localhost:8080"),
        DatabaseURL: getenv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/shortener?sslmode=disable"),
        HashSalt:    getenv("HASH_SALT", "changeme"),
    }
    if cfg.HashSalt == "changeme" {
        log.Println("[WARN] HASH_SALT is using default value; set HASH_SALT for better privacy of analytics.")
    }
    return cfg
}
