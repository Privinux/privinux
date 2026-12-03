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

// TestCLIHelperProcess is not a test of its own. runChild re-executes this test binary with
// PRIVINUX_CLI_HELPER=1 so that a privinux command runs exactly as a user would run it,
// including log.Fatal and the process exit code. PRIVINUX_HELPER_ARGS holds the arguments.
func TestCLIHelperProcess(t *testing.T) {
	if os.Getenv("PRIVINUX_CLI_HELPER") != "1" {
		t.Skip("helper process for the command-line tests")
	}
	rootCmd.SetArgs(strings.Fields(os.Getenv("PRIVINUX_HELPER_ARGS")))
	main()
	os.Exit(0)
}

type childResult struct {
	exitCode int
	output   string // stdout and stderr combined
	timedOut bool
}

// runChild runs `privinux <args>` in a child process with the given stdin and environment
// variables. JWT_SECRET and DATABASE_URL from the parent environment are removed, and the
// database is the unreachable one unless env overrides it.
func runChild(t *testing.T, args []string, stdin string, env map[string]string) childResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestCLIHelperProcess$")
	childEnv := make([]string, 0, len(os.Environ())+len(env)+3)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "JWT_SECRET=") || strings.HasPrefix(kv, "DATABASE_URL=") ||
			strings.HasPrefix(kv, "LISTEN_ADDR=") || strings.HasPrefix(kv, "PORT=") {
			continue
		}
		childEnv = append(childEnv, kv)
	}
	childEnv = append(childEnv, "PRIVINUX_CLI_HELPER=1", "PRIVINUX_HELPER_ARGS="+strings.Join(args, " "), "DATABASE_URL="+unreachableDSN)
	for k, v := range env {
		childEnv = append(childEnv, k+"="+v)
	}
	cmd.Env = childEnv
	cmd.Stdin = strings.NewReader(stdin)

	var out bytes.Buffer
	cmd.Stderr = &out
	cmd.Stdout = &out

	err := cmd.Run()
	res := childResult{output: out.String(), timedOut: ctx.Err() != nil}
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		res.exitCode = 0
	case errors.As(err, &exitErr):
		res.exitCode = exitErr.ExitCode()
	default:
		t.Fatalf("could not run the helper process: %v", err)
	}
	return res
}
