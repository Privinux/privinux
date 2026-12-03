// Package config reads the settings every privinux command shares from the environment.
package config

import (
	"os"
	"strings"
)

const (
	// defaultDatabaseURL is the local development database. PostgreSQL is the default; an
	// Oracle Autonomous (Free Tier) DSN such as oracle://user:pass@host:1521/service?sslmode=verify
	// is selected by its oracle:// prefix.
	defaultDatabaseURL = "host=localhost user=privinux password=privinux dbname=privinux port=5432 sslmode=disable"
	defaultListenAddr  = ":8080"
)

// Config is the connection and listen settings shared by every command. serve and admin both
// call Load, so they always reach the same database.
type Config struct {
	DatabaseURL string
	ListenAddr  string
}

// Load reads the environment:
//
//	DATABASE_URL  database connection string (default: the local development database)
//	LISTEN_ADDR   address to listen on, such as 127.0.0.1:8080 (takes precedence over PORT)
//	PORT          port to listen on, all interfaces (default 8080)
//
// Blank values count as unset. JWT_SECRET is not read here: it is validated by serve alone
// (see auth.LoadSecretFromEnv), because commands that never sign tokens do not need it.
func Load() Config {
	cfg := Config{DatabaseURL: defaultDatabaseURL, ListenAddr: defaultListenAddr}
	if v := envValue("DATABASE_URL"); v != "" {
		cfg.DatabaseURL = v
	}
	if v := envValue("LISTEN_ADDR"); v != "" {
		cfg.ListenAddr = v
	} else if v := envValue("PORT"); v != "" {
		cfg.ListenAddr = ":" + v
	}
	return cfg
}

func envValue(key string) string { return strings.TrimSpace(os.Getenv(key)) }
