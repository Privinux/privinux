# Privinux

Self-hosted identity and access management (IAM) and privileged access management (PAM) for Linux:
users, roles, MFA, SSH certificates, audit, and PAM/NSS modules for Linux hosts. It is a security
product, so a security bug is the worst kind of bug here. Licensed under BSL 1.1 (see `LICENSE`).

More context: `docs/PROJECT_STATUS.md` (what works, known gaps), `PRODUCT.md` (users and scope),
`DESIGN.md` (UI source of truth). `backend/CLAUDE.md` and `frontend/CLAUDE.md` hold the rules for
each side and load when you work there.

## Where things go

```
backend/                Go API server (module github.com/privinux/privinux/backend). Serves /api only.
  cmd/privinux/         main.go only. Calls cli.Main(). No logic here.
  internal/cli/         Cobra commands: serve, admin create-user.
  internal/config/      The only place that reads environment settings (DATABASE_URL, LISTEN_ADDR, PORT).
  internal/api/         HTTP layer: handlers/ (one file per resource, routes.go) and middleware/.
  internal/<domain>/    Business logic per domain: auth, audit, sshca. New domains (mfa, rbac, ...) go here.
  internal/models/      GORM models shared by all domains.
  internal/db/          Database connection and migrations.
frontend/               React 19 + React Router 8 SPA. Talks to the backend only through /api.
host/pam/, host/nss/    C modules installed on Linux machines. Not part of either container.
deploy/k8s/             Kubernetes manifests.
docs/                   Project status, UI templates, architecture notes.
.github/                CI/CD workflows, Dependabot, PR template.
```

Dependency direction: `cli` and `api` call domain packages; domain packages never import `api`,
`cli` or gin. Nothing in `backend/` imports `frontend/` or the reverse; `/api` is the only contract.
Do not create `utils`, `helpers` or `common` packages. Do not add top-level folders without asking.

## Commands

Backend (run from `backend/`):
- Build: `go build ./...`. Binary: `go build -o privinux ./cmd/privinux`
- Test all: `go test ./...`. One test: `go test ./internal/cli -run TestCreateUser -count=1`
- Vet: `go vet ./...` and `go vet -tags oracle ./internal/db`
- Format: `gofmt -w .` (CI fails on unformatted code)
- Lint (CI blocks on any finding): `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...`.
  `.golangci.yml` holds a baseline of old findings (issue #52); never add rules to it for new code.
- Run: `JWT_SECRET="$(openssl rand -base64 48)" ./privinux serve` (needs PostgreSQL on localhost:5432)

Frontend (run from `frontend/`): `npm ci`, `npm run dev` (port 5173, proxies /api to :8080),
`npm run typecheck`, `npm test`, `npm run build`.

Before you push, every command your change touches must pass locally. CI (`.github/workflows/ci.yml`)
runs all of them plus a race-detector run, a container build and the PAM/NSS compile.

## Security guardrails (non-negotiable)

- Fail closed. Missing or invalid configuration stops the server; never fall back to a default
  secret, key, password or "allow". No placeholder secrets in code, tests, docs or manifests.
- Authorization is checked on the server for every request, from the database, never from token
  claims or the client. The UI hiding something is not access control.
- Never log or return secrets, password hashes, tokens, TOTP seeds or private keys.
- Passwords: bcrypt via `internal/auth`. Tokens: `auth.GenerateJWT` / `auth.ValidateJWT` only.
- Read passwords from stdin or a request body, never from command-line arguments.
- Every security-relevant action (login, role change, cert issue, admin action) writes an audit entry.
- A new required setting must be documented in `README.md` and added to `deploy/k8s/` in the same PR.
- Think about existing installs: will this change lock someone out, break a running deployment, or
  need a migration? If yes, handle it in the same PR or stop and ask.

## Tests

- Write tests from the issue's requirements before the fix, and watch them fail first.
- Never weaken, skip or delete a test to make it pass. If a test is wrong, say why in the PR.
- Prove the tests guard the change: temporarily revert or break the fix and confirm a test fails.
  Mention this check in the PR.
- Backend tests use in-memory SQLite (`github.com/glebarez/sqlite`) and never need a real database
  or network. Frontend tests use Node's built-in runner (`node --test`).
- Cover the unhappy paths: unauthenticated (401), forbidden (403), invalid input (400), conflicts,
  and database failure (500 without leaking details).

## Working on an issue

Use the `/work-on-issue` skill (`.claude/skills/work-on-issue/SKILL.md`); it is the full procedure.
The short version:

1. Read the whole issue, its comments and linked issues. List every requirement, including the
   frontend and docs parts. Ask before starting if anything is ambiguous.
2. Research before designing (`/research` skill). Check current docs and how mature projects
   (Teleport, Vault, Ory, Keycloak) solve the same problem. Cite sources in the PR.
3. One issue per branch and PR. Branch from up-to-date `main`: `<type>/issue-<n>-<short-slug>`,
   for example `fix/issue-8-jwt-secret`, `feat/issue-17-admin-create-user`.
4. Conventional Commits (`feat:`, `fix:`, `refactor:`, `test:`, `docs:`, `ci:`, `chore:`), small and
   focused, with `Refs #n` or `Closes #n` in the body. The PR title is a Conventional Commit too
   (CI checks it) and becomes the squash-merge message.
5. Open the PR against `main` with the template filled in, then comment the branch name and commit
   list on the issue.
6. Never merge, never force-push to `main`, never close issues by hand. A human reviews and merges.

If your issue depends on another unmerged change, stack your branch on it, say so at the top of the
PR, and give the merge order.

## Gotchas

- The working machine is Windows with PowerShell. Pass PR and issue bodies with `--body-file`;
  inline backticks get eaten. PowerShell's `-eq` ignores case (use `-ceq`), and embedded double
  quotes in native command arguments are unreliable.
- Git converts line endings (LF in the repo, CRLF on disk). `gofmt` writes LF; that is fine.
- `handlers/` mixes Gin handlers and older `net/http` handlers wrapped with `gin.WrapF`. New handlers
  use `*gin.Context`; do not copy the `net/http` style.
- `internal/db/oracle.go` is experimental and only builds with `-tags oracle`. Do not extend it.
- Port 8080 is the backend; 5173 is the Vite dev server.
- Agent tooling folders (`.cursor/`, `.agents/`, most of `.claude/`) are local and gitignored; only `CLAUDE.md` files, `AGENTS.md`, `.claude/settings.json`
  and the project skills `work-on-issue` and `research` are committed.
