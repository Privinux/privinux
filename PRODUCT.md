# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Current console: Go server with server-rendered HTML templates and custom CSS.

Confirmed direction: replace the template-based UI with a component-based frontend in its own container, and keep the Go service as the API in a second container. The frontend framework choice and its reasoning live in `DESIGN.md`.

## Users

Two audiences, and they need different screens.

- Platform or security admins operate the fleet: grant access, issue SSH certificates, and review audit.
- Engineers use self-service: sign in, enroll MFA, and request their own SSH certificate.

## Product Purpose

Privinux is a Linux-native identity and privileged access platform. It exists so an organization can manage who can authenticate and who can reach Linux hosts without Microsoft Active Directory.

Success means an admin can grant and review privileged access, and an engineer can obtain their own access, through one system the Linux hosts trust.

## Positioning

Active Directory is expensive, and companies have had no real alternative, so they are pushed into it. Privinux is a self-hosted alternative that works with OpenLDAP and the other directory products on the market, and aims to give companies what Active Directory gives them today at a fraction of the cost. Self-hosted, open, no vendor lock-in.

Directory integration (OpenLDAP and others) is part of this positioning but is not in the code yet. No pricing exists to compare, so "a fraction of the cost" stays qualitative.

Three claims are all in scope. None of them is a later add-on:

- Linux identity and privileged SSH without Active Directory. The SSH certificate authority and host login (PAM and NSS) are the product.
- A web IAM console for users, login, roles, and audit.
- An SSH certificate authority, with identity, roles, and host login supporting it.

The mechanism a neighboring product could not copy by being only a web directory or only a certificate tool: Linux hosts authenticate against Privinux and privileged SSH is issued from that same identity system.

## Operating Context

People use a web console. Admins work across users, roles, certificates, and audit. Engineers pass through sign-in, MFA enrollment, and a certificate request.

Host integration is part of using the product: PAM and NSS modules on Linux machines, and an SSH certificate authority those machines trust. The README names Kubernetes as the intended deployment. A Helm chart is not in the repo.

## Capabilities and Constraints

In scope, including work that is not finished:

- Web IAM: register, login, profile, roles, audit, admin user and audit lists.
- MFA enrollment. The enrollment page is TOTP. Hardware keys and biometrics are landing-page copy only.
- SSH certificate request and a certificate authority.
- PAM and NSS so Linux hosts authenticate against Privinux.
- Role-based access. Policies exist as a model and are not enforced.

Current limits the interface must not hide:

- Any logged-in user can open admin screens. Real admin authorization is not implemented.
- MFA is not required at login, and the TOTP secret is not stored on the user.
- The web SSH flow reports success and does not return the certificate. The CA key is regenerated in memory on each start.
- PAM is a non-functional prototype. NSS lookups return not found.
- The roles form, user edit, and the user-facing audit page are incomplete.

Undecided:

- Final owner sign-off on the frontend framework. `DESIGN.md` recommends React with TypeScript and Vite after a sourced comparison, with Svelte 5 as the runner-up.
- Whether Oracle Autonomous Database is a requirement or an experiment.
- Where the CA private key will live (file, Vault, or cloud KMS).

## Brand Commitments

The product name is Privinux. No other voice, logo, palette, or identity commitment is confirmed.

## Evidence on Hand

- Server-rendered screens in `web/templates/` (landing, login, register, dashboard, profile, roles, MFA, SSH certificate, audit, admin users, admin audit).
- Product status and known gaps in `docs/PROJECT_STATUS.md`.
- No customer logos, testimonials, case studies, benchmarks, or pricing. Future work must not invent them.
- Landing claims for hardware keys, biometrics, Helm, and enterprise-grade encryption are not backed by the implementation.

## Product Principles

- Admins and engineers do different jobs and get different screens.
- The console, the SSH certificate authority, and host login are one product.
- The web app is how people operate access. Linux hosts are where that access is used.
- New console UI is a separate web app on the API.
- Unfinished capabilities stay unfinished in the interface until they work. Do not present them as available.
