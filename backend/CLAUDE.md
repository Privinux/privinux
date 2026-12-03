# Backend (Go)

Go module `github.com/privinux/privinux/backend`, Go version from `go.mod`. Gin for HTTP, GORM for
the database (PostgreSQL in production, in-memory SQLite in tests), Cobra for the CLI.

## Where new code goes

- New endpoint: handler in `internal/api/handlers/<resource>.go`, route in `routes.go`, behind
  `middleware.GinJWTMiddleware()` and, for admin actions, `middleware.RequireAdmin()`.
- Business rules belong in a domain package (`internal/<domain>/`), not in the handler. Handlers
  parse input, call the domain, and write the response. A domain package must not import gin.
- New model: `internal/models/`, and register it in the `AutoMigrate` call in `internal/db/db.go`
  and in the test setups that migrate models. Use UUID primary keys set in `BeforeCreate`.
- New setting: add it to `internal/config` (the only place that reads the environment, except
  `JWT_SECRET`, which `auth.LoadSecretFromEnv` owns), document it in `README.md` and `deploy/k8s/`.
- New command: `internal/cli/<name>.go`, registered in `init()` on `rootCmd` or a parent command.

## Conventions

- Handle every error. Wrap with context: `fmt.Errorf("hashing the password: %w", err)`.
  Compare with `errors.Is`/`errors.As`. Sentinel errors are `errXxx`/`ErrXxx` package variables.
- JSON errors from Gin handlers: `{"error": "message"}` with the right status. Use `apiError`
  in `handlers/profile.go`. A 500 logs the cause with `log.Printf` and returns a generic message.
- Status codes: 400 invalid input, 401 not signed in or bad token, 403 signed in but not allowed,
  404 not found, 409 conflict (duplicate), 500 server fault.
- Multi-step writes that must succeed together go in `db.Transaction(...)`.
- Soft-deleted rows still hold unique values; use `Unscoped()` when checking for duplicates.
- Comments explain constraints the code cannot show. No comments that restate the next line.
- Keep `gofmt`, `go vet` and golangci-lint clean for the code you touch.

## Tests

- Package-level tests next to the code (`foo_test.go`), table-driven where cases vary by input.
- Database: `gorm.Open(sqlite.Open(":memory:"))` with `SetMaxOpenConns(1)` (each connection to
  `:memory:` is a separate empty database), migrate the models you need, assign it to `db.DB`, and
  close it in `t.Cleanup`. See `newTestDB` in `internal/cli/admin_test.go`.
- JWT: packages that sign tokens set a random secret in `TestMain` or `init` with `auth.SetSecret`.
  Never hard-code a secret in a test.
- HTTP: build the router with `handlers.RegisterAPIRoutes` on a `gin.New()` group and drive it with
  `httptest`. See `internal/api/handlers/handlers_test.go`.
- CLI behavior that exits the process (`log.Fatal`) is tested in a child process with `runChild`
  (`internal/cli/child_test.go`). Child processes use an unreachable database, never a real one.
- `go test -race ./...` runs in CI; do not share mutable globals between parallel tests.
