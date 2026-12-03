package main

import (
	"os"
	"strings"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	const defaultDSN = "host=localhost user=privinux password=privinux dbname=privinux port=5432 sslmode=disable"

	cases := []struct {
		name         string
		env          map[string]string
		wantDatabase string
		wantListen   string
	}{
		{"defaults", nil, defaultDSN, ":8080"},
		{"DATABASE_URL overrides the default", map[string]string{"DATABASE_URL": "host=db user=u dbname=d"}, "host=db user=u dbname=d", ":8080"},
		{"PORT sets the listen port", map[string]string{"PORT": "9090"}, defaultDSN, ":9090"},
		{"LISTEN_ADDR sets host and port", map[string]string{"LISTEN_ADDR": "127.0.0.1:9191"}, defaultDSN, "127.0.0.1:9191"},
		{"LISTEN_ADDR wins over PORT", map[string]string{"LISTEN_ADDR": "127.0.0.1:9191", "PORT": "9090"}, defaultDSN, "127.0.0.1:9191"},
		{"blank values fall back to the defaults", map[string]string{"DATABASE_URL": "  ", "PORT": " ", "LISTEN_ADDR": ""}, defaultDSN, ":8080"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, k := range []string{"DATABASE_URL", "PORT", "LISTEN_ADDR"} {
				t.Setenv(k, "")
			}
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			cfg := loadConfig()
			if cfg.databaseURL != tc.wantDatabase {
				t.Errorf("databaseURL = %q, want %q", cfg.databaseURL, tc.wantDatabase)
			}
			if cfg.listenAddr != tc.wantListen {
				t.Errorf("listenAddr = %q, want %q", cfg.listenAddr, tc.wantListen)
			}
		})
	}
}

// Issue #17: serve and admin must use the same configuration loader. Before this, admin
// carried its own hard-coded DSN with a different password than serve, so the two commands
// could not reach the same database. Neither file may read DATABASE_URL or hard-code a DSN.
func TestServeAndAdminShareOneConfigLoader(t *testing.T) {
	for _, file := range []string{"main.go", "admin.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(src)
		if !strings.Contains(text, "loadConfig()") {
			t.Errorf("%s does not call loadConfig()", file)
		}
		for _, forbidden := range []string{`Getenv("DATABASE_URL")`, "host=localhost", "sslmode="} {
			if strings.Contains(text, forbidden) {
				t.Errorf("%s contains %q: connection settings must come from loadConfig()", file, forbidden)
			}
		}
	}
}
