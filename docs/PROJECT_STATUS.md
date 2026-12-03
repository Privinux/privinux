# Privinux – Project Status & Knowledge Base

_Snapshot date: 2026-12-03. Based on a full read of the repo, `git diff`, and a local build/test attempt._

## 1. What Privinux is meant to be

Linux-native IAM + PAM platform (no Active Directory): central identity, authentication, SSH certificate CA, MFA, RBAC, audit, plus PAM/NSS modules so Linux hosts authenticate against Privinux. Target deployment: Kubernetes (README says Helm). Backend: Go + Gin + GORM + PostgreSQL (Oracle Autonomous Free Tier being added).

## 2. Repository state

- Git: `main`, 2 commits (both "Init privinux."), remote `https://github.com/Privinux/privinux.git`.
- **Uncommitted work (Oracle DB support):** `cmd/main.go`, `go.mod`, `go.sum`, `pkg/db/db.go`, `pkg/models/audit.go`, `pkg/models/models.go`.
  - Good part: removed Postgres-only `gen_random_uuid()` / `now()` defaults and replaced them with `BeforeCreate` UUID hooks (portable, enables sqlite tests).
  - Broken part: a hand-written `oracleDialector` in `pkg/db/db.go`.
- **Build status: BROKEN** in the working tree. `go build ./...` fails:
  `pkg/db/db.go:25: *oracleDialector does not implement gorm.Dialector (wrong type for method QuoteTo)` (gorm v1.30 wants `clause.Writer`, not `*strings.Builder`).
- **Tests:** only 1 test (`TestRegister`). With the HEAD `db.go` it still fails/panics: `CGO_ENABLED=0` and no `gcc` on this machine, so `gorm.io/driver/sqlite` fails to open and the error is ignored (nil-pointer panic). Even with CGO, the test posts JSON without a Content-Type, while `Register` only reads form values, so it would return 400, not the expected 201.
- Toolchain: Go is installed at `C:\Program Files\Go\bin` (go1.27.4) but is **not on PATH** in the shell. `go.mod` says `go 1.25.0`.
- Stray/unsafe files tracked in git: `privinux` (39 MB compiled binary) and `cookies.txt` (a curl cookie jar containing a signed JWT for `testuser`; signed with the hard-coded default secret). Neither is in `.gitignore`.
- `.cursor/` is untracked (only enables the docker-skills plugin).

## 3. Architecture map

Layout since the repository restructure (2026-12-04). See `CLAUDE.md` for where new code goes.

```
backend/cmd/privinux          entry point (calls cli.Main)
backend/internal/cli          cobra CLI: `serve`, `admin create-user`
backend/internal/config       environment settings shared by all commands
backend/internal/api          HTTP layer: handlers/ (routes.go + one file per resource), middleware/ (JWT, RequireAdmin)
backend/internal/auth         bcrypt, JWT HS256 (24h), required JWT_SECRET, auth cookie helpers
backend/internal/audit        LogAction -> audit_logs
backend/internal/sshca        generates CA (RSA 2048) and signs 24h SSH user certs
backend/internal/models       User, Role, Policy, AuditLog (UUID PKs, soft delete on User/AuditLog)
backend/internal/db           GORM init (PostgreSQL; experimental Oracle behind -tags oracle), AutoMigrate
frontend/                     React web UI (the old Go templates and pkg/web are gone)
host/pam, host/nss            C PAM and NSS modules for Linux hosts
deploy/k8s                    single Deployment + ClusterIP Service
.github/workflows             CI, security scans, PR title check, Scorecard, release
``` surface:
- Web: `/`, `/login`, `/register`, `/dashboard`, `/profile`, `/profile/edit`, `/ssh-cert`, `/enable-mfa`, `/roles`, `/audit`, `/admin/users`, `/admin/audit`, `/logout`; POST `/login`, `/register`, `/ssh-cert`, `/enable-mfa`, `/verify-mfa`, `/profile/edit`.
- API (`/api`, Bearer JWT): POST `/register`, `/login`, `/roles`, `/assign-role`, `/ssh-cert`, `/enable-mfa`, `/verify-mfa`; GET `/profile`.

## 4. Feature status

| Area | Status | Notes |
|---|---|---|
| Register / login (bcrypt, JWT, cookie session) | Working (on Postgres) | No validation, no lockout/rate limit, no password policy |
| Web UI (landing, auth, dashboard, forms) | Mostly working | Templates are standalone copies; `layout.html` unused; favicon missing |
| Profile view/edit | Working | `/profile` just renders dashboard |
| Roles | Partial | `CreateRole`/`AssignRole` exist; **web form posts to `POST /roles` which has no route (404)**; roles page lists nothing |
| Policies | Model only | Never used or enforced |
| RBAC / authorization | **Missing** | `/admin/*` pages and `/api/roles`, `/api/assign-role` only require *any* valid login; dashboard shows Admin Panel to everyone (`// TODO: Implement proper role checking`) |
| MFA (TOTP) | Partial/insecure | Secret never stored on user; not required at login; verify endpoint unauthenticated; secret passed in URL query string |
| SSH certificate CA | Partial | CA regenerated in memory on every start (all certs invalid after restart); web flow discards the cert (only shows "success"); no extensions (no `permit-pty`), serial always 1, fixed 24h, no role-to-principal mapping, no CA public key endpoint for `TrustedUserCAKeys`, nil-deref risk on bad CA PEM, not audited |
| Audit logging | Partial | Only register + login logged; `Timestamp` is never set (now zero since the `default:now()` was removed), so ordering is meaningless; `/audit` is a placeholder page ("next update"); `/admin/audit` visible to any user; `RemoteAddr` includes port |
| Admin UI | Partial | Users list + audit list pagination OK; Edit/Roles links (`/admin/users/{id}/edit`, `/roles`) have no routes |
| Admin CLI | Stub | `admin create-user` only prints; hard-coded DSN with a different password (`password`) than `serve` (`privinux`) |
| PAM module | Prototype, non-functional | Sends JSON without `Content-Type`, but `Login` only parses forms; success = curl OK (ignores HTTP status/token); plaintext HTTP to localhost; JSON built with `snprintf` (injection/truncation); no `pam_sm_acct_mgmt`; no Makefile/build/install docs |
| NSS module | Stub | All 4 lookups return NOTFOUND; `User` model has no UID/GID/home/shell |
| Oracle support | WIP, broken | See section 2; `OpenOracle` actually wraps the go-ora conn in the **Postgres** dialector, so it would generate Postgres SQL; custom dialector has bugs (`BindVar`/`VARCHAR2` size use `rune('0'+n%10)`) and isn't wired in |
| Kubernetes / Helm | Minimal | Single Deployment; DB creds and no JWT secret in plain env; no Postgres manifest, probes, Ingress, or Helm chart (README promises Helm) |
| Docker | Broken at runtime (likely) | Runtime image doesn't copy `web/` (templates/static) so `LoadHTMLGlob` will panic; builder is `golang:1.21` while `go.mod` needs 1.25 |
| CI | Minimal | `go test ./...` on Go 1.21; no lint, build, vet, container build; will fail |
| Docs | Thin | README lists `internal/`, `api/`, `docs/` which didn't exist; no API/architecture docs |

## 5. Pending plans (found in the repo)

There is no roadmap file. The "plans" that exist are:

1. `.github/copilot-instructions.md` scaffolding checklist (removed in the restructure; `CLAUDE.md` replaces it).
2. In-code TODOs:
   - `pkg/handlers/admin.go`: proper role checking.
   - `nss/privinux_nss.c`: query Privinux API for user info; implement getpwuid.
   - `cmd/admin.go`: "Create user logic here".
   - `pkg/handlers/ssh.go`: "save the cert or send it to the user".
   - `web/templates/audit.html`: "Audit log viewing will be implemented in the next update".
3. In-progress, uncommitted: Oracle Autonomous Free Tier DB support + portable UUIDs.
4. README promises not yet delivered: Helm deployment, `internal/`, `api/` definitions, `docs/`, "enterprise-grade encryption", Kubernetes/cloud-workload identity.

## 6. Known security issues (fix before any real use)

1. ~~Hard-coded JWT secret `your-secret-key`~~ Fixed (issue #8): `JWT_SECRET` is now required (at least 32 bytes) and `serve` refuses to start without it. `cookies.txt` with a token signed by the old secret is still in git history, so treat that secret as public.
2. No authorization on admin pages/APIs (any user can list all users and audit logs, create roles, assign roles to anyone, including themselves).
3. `ValidateJWT` doesn't enforce the signing method; cookie lacks `Secure`/`SameSite`; cookie `MaxAge` 1h vs token 24h; no logout/revocation; no CSRF protection on form POSTs.
4. `Register` and `GetProfile` JSON responses include the bcrypt hash (`Password` has no `json:"-"`).
5. MFA is cosmetic (not stored, not enforced, secret exposed in URL).
6. SSH CA private key held only in memory, regenerated per start, never persisted/encrypted; no cert revocation or serial tracking.
7. PAM talks plaintext HTTP and trusts any 2xx response containing "token".
8. Content-Type is compared with `==`, so `application/x-www-form-urlencoded; charset=UTF-8` falls into the JSON branch.
9. DB password and DSN in k8s manifest and source.

## 7. Suggested next steps (priority order)

**P0 – restore a green baseline**
1. Fix/decide Oracle: either remove the custom `oracleDialector` (and the go-ora dependency) or implement via a maintained GORM Oracle driver. Get `go build ./...` passing and commit the portable-UUID change separately.
2. Add Go to PATH; make tests runnable without CGO (use a pure-Go sqlite driver such as `github.com/glebarez/sqlite`) or run tests against Postgres in CI; fix `TestRegister` and handle errors.
3. Remove `privinux` binary and `cookies.txt` from git; add them to `.gitignore`; rotate the JWT secret.
4. Fix Dockerfile (Go 1.25, copy `web/`, non-root) and CI (Go version, build, vet).

**P1 – make the core real**
5. Config via env (JWT secret, DB, port); remove hard-coded DSNs; unify the CLI.
6. Real RBAC: admin role, middleware, seed bootstrap admin (implement `admin create-user` and `assign-role`); policy evaluation using `Policy.Rules`.
7. Fix Content-Type handling, add validation, hide password hash, set audit `Timestamp`, audit more actions.
8. Fix roles/admin routes (`POST /roles`, user edit, user roles) and the user-facing audit page.
9. MFA: store encrypted secret, QR code, enforce at login, recovery codes.
10. SSH CA: persistent CA key (file/KMS/secret), serial numbers, proper extensions, role-derived principals, configurable TTL, CA public key endpoint, return cert to user for download, audit issuance.

**P2 – Linux integration**
11. PAM: robust client (JSON with proper header, HTTPS, status check, MFA prompt), add `pam_sm_acct_mgmt`, Makefile and install docs.
12. NSS: add UID/GID/home/shell to the model, implement an API (or local daemon with cache) and the four lookups plus `getgrnam` membership.
13. A host-side agent/`sshd` integration guide (`TrustedUserCAKeys`, `AuthorizedPrincipalsFile`).

**P3 – platform**
14. Helm chart, Postgres dependency, Secrets, probes, Ingress/TLS, migrations tool (replace AutoMigrate).
15. REST API spec (OpenAPI), docs, structured logging, metrics, rate limiting, tests per package.

## 8. Open questions for the owner

- Is Oracle Autonomous Free Tier a hard requirement, or was it exploratory? (Determines P0 step 1.)
- Is the first milestone "web-console IAM with SSH CA" or "PAM/NSS login on Linux hosts"?
- Should the project keep server-rendered HTML (Gin templates) or move to an API + SPA?
- Target hosting for the CA key (file, Vault, cloud KMS)?
