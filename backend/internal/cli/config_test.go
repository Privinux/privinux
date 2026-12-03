package cli

import (
	"os"
	"strings"
	"testing"
)

// Issue #17: serve and admin must use the same configuration loader. Before this, admin
// carried its own hard-coded DSN with a different password than serve, so the two commands
// could not reach the same database. Neither file may read DATABASE_URL or hard-code a DSN.
func TestServeAndAdminShareOneConfigLoader(t *testing.T) {
	for _, file := range []string{"serve.go", "admin.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(src)
		if !strings.Contains(text, "config.Load()") {
			t.Errorf("%s does not call config.Load()", file)
		}
		for _, forbidden := range []string{`Getenv("DATABASE_URL")`, "host=localhost", "sslmode="} {
			if strings.Contains(text, forbidden) {
				t.Errorf("%s contains %q: connection settings must come from config.Load()", file, forbidden)
			}
		}
	}
}
