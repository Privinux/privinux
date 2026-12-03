package main

import (
	"strings"
	"testing"
)

// runServe starts `privinux serve` with JWT_SECRET set to secret (or unset when secret is
// nil) and a database that cannot be reached.
func runServe(t *testing.T, secret *string) childResult {
	t.Helper()
	env := map[string]string{}
	if secret != nil {
		env["JWT_SECRET"] = *secret
	}
	return runChild(t, []string{"serve"}, "", env)
}

// Issue #8: `privinux serve` must fail fast with a clear error when JWT_SECRET is missing or
// weak, and it must do so before it touches the database.
func TestServeRefusesToStartWithoutAUsableJWTSecret(t *testing.T) {
	short := "too-short"
	weak := strings.Repeat("a", 64)
	placeholder := "dev-secret-change-in-production-"
	empty := ""

	cases := []struct {
		name   string
		secret *string
	}{
		{"JWT_SECRET unset", nil},
		{"JWT_SECRET empty", &empty},
		{"JWT_SECRET shorter than 32 bytes", &short},
		{"JWT_SECRET is one repeated character", &weak},
		{"JWT_SECRET is the old placeholder", &placeholder},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := runServe(t, tc.secret)
			if res.timedOut {
				t.Fatalf("server kept running with an unusable JWT_SECRET\n%s", res.output)
			}
			if res.exitCode == 0 {
				t.Fatalf("serve exited successfully with an unusable JWT_SECRET\n%s", res.output)
			}
			if !strings.Contains(res.output, "JWT_SECRET") {
				t.Fatalf("error does not tell the operator about JWT_SECRET:\n%s", res.output)
			}
			if strings.Contains(res.output, "Failed to connect to database") {
				t.Fatalf("serve reached the database before validating JWT_SECRET:\n%s", res.output)
			}
		})
	}
}

// A good secret must not be rejected: serve gets past secret validation and only then fails
// because the (deliberately unreachable) database is down.
func TestServeAcceptsAStrongJWTSecret(t *testing.T) {
	strong := "k3Qm9vXr2LpZ8nTd5YwB7cHfJ1sA4gUe6oIyNxMtRaVbCzDq"
	res := runServe(t, &strong)
	if res.timedOut {
		t.Fatalf("serve did not stop on the unreachable database\n%s", res.output)
	}
	if !strings.Contains(res.output, "Failed to connect to database") {
		t.Fatalf("expected serve to reach the database step with a strong secret:\n%s", res.output)
	}
	if strings.Contains(res.output, "JWT_SECRET") {
		t.Fatalf("a strong secret was rejected:\n%s", res.output)
	}
}
