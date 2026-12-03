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

1. Install Go 1.21+
2. Clone the repository
3. Run `go mod tidy`
4. Build: `go build ./cmd`
5. Run: `./privinux serve`

## Web UI

The web UI is a React app in `frontend/`. The Go server only serves the API under `/api`.

1. `cd frontend`
2. `npm install`
3. `npm run dev`
4. Open http://localhost:5173 (the dev server proxies `/api` to the Go server on port 8080)

## API

All endpoints under /api/...

- `cmd/`: Main applications
- `pkg/`: Shared packages
- `internal/`: Internal application code
- `api/`: API definitions
- `pam/`: PAM module (C)
- `nss/`: NSS module (C)
- `k8s/`: Kubernetes manifests
- `docs/`: Documentation

## License

Apache License 2.0