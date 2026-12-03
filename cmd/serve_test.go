package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// unreachableDSN points at a closed local port so no test ever depends on, or touches, a
// real database. A process that gets as far as the database fails with "Failed to connect".
const unreachableDSN = "host=127.0.0.1 port=1 user=x password=x dbname=x sslmode=disable connect_timeout=2"

// TestServeHelperProcess is not a test of its own. The tests below re-execute this test
// binary with PRIVINUX_SERVE_HELPER=1 so that `privinux serve` runs exactly as a user would
// run it, including log.Fatal and the process exit code.
func TestServeHelperProcess(t *testing.T) {
	if os.Getenv("PRIVINUX_SERVE_HELPER") != "1" {
		t.Skip("helper process for the serve tests")
	}
	rootCmd.SetArgs([]string{"serve"})
	main()
	os.Exit(0)
}

type serveResult struct {
	exitCode int
	stderr   string
	timedOut bool
}

// runServe starts `privinux serve` with JWT_SECRET set to secret (or unset when secret is
// nil) and a database that cannot be reached.
func runServe(t *testing.T, secret *string) serveResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestServeHelperProcess$")
	env := make([]string, 0, len(os.Environ())+3)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "JWT_SECRET=") || strings.HasPrefix(kv, "DATABASE_URL=") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "PRIVINUX_SERVE_HELPER=1", "DATABASE_URL="+unreachableDSN)
	if secret != nil {
		env = append(env, "JWT_SECRET="+*secret)
	}
	cmd.Env = env

	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = &stderr

	err := cmd.Run()
	res := serveResult{stderr: stderr.String(), timedOut: ctx.Err() != nil}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		res.exitCode = 0
	case errors.As(err, &exitErr):
		res.exitCode = exitErr.ExitCode()
	default:
		t.Fatalf("could not run the serve helper process: %v", err)
	}
	return res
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
				t.Fatalf("server kept running with an unusable JWT_SECRET\n%s", res.stderr)
			}
			if res.exitCode == 0 {
				t.Fatalf("serve exited successfully with an unusable JWT_SECRET\n%s", res.stderr)
			}
			if !strings.Contains(res.stderr, "JWT_SECRET") {
				t.Fatalf("error does not tell the operator about JWT_SECRET:\n%s", res.stderr)
			}
			if strings.Contains(res.stderr, "Failed to connect to database") {
				t.Fatalf("serve reached the database before validating JWT_SECRET:\n%s", res.stderr)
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
		t.Fatalf("serve did not stop on the unreachable database\n%s", res.stderr)
	}
	if !strings.Contains(res.stderr, "Failed to connect to database") {
		t.Fatalf("expected serve to reach the database step with a strong secret:\n%s", res.stderr)
	}
	if strings.Contains(res.stderr, "JWT_SECRET") {
		t.Fatalf("a strong secret was rejected:\n%s", res.stderr)
	}
}
