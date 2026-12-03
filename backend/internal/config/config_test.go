package config

import "testing"

func TestLoad(t *testing.T) {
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
			cfg := Load()
			if cfg.DatabaseURL != tc.wantDatabase {
				t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, tc.wantDatabase)
			}
			if cfg.ListenAddr != tc.wantListen {
				t.Errorf("ListenAddr = %q, want %q", cfg.ListenAddr, tc.wantListen)
			}
		})
	}
}
