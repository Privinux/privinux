# Privinux

Linux-native Identity and Privileged Access Management

## Overview

Privinux is a modern IAM and PAM platform designed specifically for Linux-first infrastructure. It enables organizations to manage identity, authentication, and privileged access across Linux servers, cloud workloads, and Kubernetes environments—without requiring Microsoft Active Directory.

## Tech Stack

- **Language**: Go (Golang) for core services
- **Database**: PostgreSQL
- **Security**: Go crypto libraries, enterprise-grade encryption
- **Integrations**: PAM/NSS modules in C, SSH certificate authority
- **Deployment**: Kubernetes-native with Helm

## Getting Started

1. Install Go (the version in `backend/go.mod`) and PostgreSQL
2. Clone the repository and `cd backend`
3. Build: `go build -o privinux ./cmd/privinux`
5. Set a signing secret: `export JWT_SECRET="$(openssl rand -base64 48)"`. The server refuses to start without a `JWT_SECRET` of at least 32 bytes, and there is no default. Changing it signs everyone out.
6. Run: `./privinux serve`
7. Create the first administrator. Admin pages and the role APIs need the `admin` role, and there is no other way to get it on a fresh install. The password is read from standard input so it never appears in the process list or shell history:

   ```bash
   read -rs PASSWORD && printf '%s\n' "$PASSWORD" | ./privinux admin create-user alice alice@example.com --admin --password-stdin
   ```

   Passwords must be 12 to 72 bytes. `admin create-user` reads `DATABASE_URL` exactly like `serve` does; without `--admin` it creates an ordinary user.

## Web UI

The web UI is a React app in `frontend/`. The Go server only serves the API under `/api`.

1. `cd frontend`
2. `npm install`
3. `npm run dev`
4. Open http://localhost:5173 (the dev server proxies `/api` to the Go server on port 8080)

## Repository layout

- `backend/`: Go API server. `cmd/privinux` is the entry point; `internal/` holds the CLI, config, HTTP API (`internal/api`), and domain packages (`auth`, `audit`, `sshca`). All endpoints are under `/api`.
- `frontend/`: React web UI.
- `host/pam/`, `host/nss/`: PAM and NSS modules (C) installed on Linux hosts.
- `deploy/k8s/`: Kubernetes manifests.
- `docs/`: Project status and design documents.
- `CLAUDE.md`: Conventions and workflow for contributors and AI coding agents.

## Contributing

One issue per branch and pull request, Conventional Commits, and tests that fail without the change. See `CLAUDE.md` for the full workflow. CI runs build, vet, lint, tests with the race detector, the frontend typecheck, tests and build, a container build, and security scans on every pull request.

## License

Privinux is licensed under the [Business Source License 1.1](LICENSE). It is source-available, not OSI open source.

- **Free** for personal, educational, research, and evaluation use, and for organizations with fewer than 500 employees and contractors.
- **Commercial license required** for organizations with 500 or more employees, and for anyone who wants to resell or offer Privinux, or a product or service based on it, to third parties.
- Each version converts to the Mozilla Public License 2.0 on its Change Date (four years after release).
- Code committed before the license change remains under the Apache License 2.0.

For a commercial license, contact [naman.mehta1102@gmail.com](mailto:naman.mehta1102@gmail.com) or [book a call](https://cal.com/mindco).