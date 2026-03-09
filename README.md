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

Privinux features a modern, responsive web interface designed for enterprise use. Access it at:

- **Homepage**: http://localhost:8080/
- **Login**: http://localhost:8080/login
- **Registration**: http://localhost:8080/register

The UI includes:
- Professional landing page with feature highlights
- Secure login and registration forms
- Responsive design for mobile and desktop
- Client-side form validation and UX enhancements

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