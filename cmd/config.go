package main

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

// config is the connection and listen settings shared by every command. serve and admin both
// call loadConfig, so they always reach the same database.
type config struct {
	databaseURL string
	listenAddr  string
}

// loadConfig reads the environment:
//
//	DATABASE_URL  database connection string (default: the local development database)
//	LISTEN_ADDR   address to listen on, such as 127.0.0.1:8080 (takes precedence over PORT)
//	PORT          port to listen on, all interfaces (default 8080)
//
// Blank values count as unset. JWT_SECRET is not read here: it is validated by serve alone
// (see auth.LoadSecretFromEnv), because commands that never sign tokens do not need it.
func loadConfig() config {
	cfg := config{databaseURL: defaultDatabaseURL, listenAddr: defaultListenAddr}
	if v := envValue("DATABASE_URL"); v != "" {
		cfg.databaseURL = v
	}
	if v := envValue("LISTEN_ADDR"); v != "" {
		cfg.listenAddr = v
	} else if v := envValue("PORT"); v != "" {
		cfg.listenAddr = ":" + v
	}
	return cfg
}

func envValue(key string) string { return strings.TrimSpace(os.Getenv(key)) }
