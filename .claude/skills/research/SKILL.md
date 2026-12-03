---
name: research
description: How to research a technical or security decision for Privinux before designing it, using primary sources and mature open-source implementations. Use before choosing an approach, library, algorithm, protocol detail or security default.
argument-hint: "<the decision to make>"
---

# Research a decision

Research ends in a decision you can defend with sources, not in a pile of links. Spend the effort
in proportion to the risk: a token format or crypto default deserves an hour; a CSS spacing value
deserves a look at `DESIGN.md`.

## 1. Frame it

Write down, in two or three lines:
- The decision, as a question: "How should the SSH CA key be stored so it survives restarts?"
- The constraints: Privinux's stack and versions (`backend/go.mod`, `frontend/package.json`),
  self-hosted on Linux, fail-closed security, BSL-licensed code.
- What a good answer must satisfy: security, correctness, operability, simplicity.

## 2. Go to sources in this order

1. Standards and specifications. Examples: RFC 7519 and RFC 8725 (JWT and its best practices),
   RFC 6238 (TOTP), NIST SP 800-63B (passwords, authenticators), OWASP ASVS and the OWASP Cheat
   Sheets, OpenSSH `PROTOCOL.certkeys` and `sshd_config(5)`, SCIM RFC 7643/7644, OIDC Core.
2. Official documentation for the exact library version in use. Check the version first
   (`go list -m all`, `npm ls <pkg>`), then read the docs for that version. Use `go doc
   <pkg>.<Symbol>` to confirm an API exists with the signature you expect. If the Context7 plugin is
   installed, use it to pull version-specific docs.
3. How mature projects solve the same problem. Read their code, not just their marketing:
   Teleport (SSH CA, access requests, session recording), HashiCorp Vault (secrets, PKI, audit),
   Ory Kratos and Hydra (identity flows, OAuth2), Keycloak (RBAC, federation), Smallstep step-ca
   (SSH and X.509 CA), Gitea (Go + GORM application structure). `gh search code "<api or pattern>"
   --language go` shows real usage of an API.
4. Security advisories: the Go vulnerability database (`govulncheck`), GitHub advisories, CVEs for
   the libraries involved.
5. Blogs, forums and AI answers only as leads. Confirm anything you take from them in 1 to 3.

Use web search with the current year in the query, then fetch and read the actual page; search
summaries are often wrong about details.

## 3. Verify before you trust

- Check the date and version of every source. Anything about a library older than its current major
  version is suspect.
- A security claim needs two independent primary sources, or one standard.
- When in doubt, write a small throwaway test that proves the behavior (for example, that a parser
  rejects `alg: none`). Delete it or turn it into a real test.
- Licensing: do not copy code from GPL or AGPL projects. MIT, BSD and Apache-2.0 code may be adapted
  with attribution in a comment.

## 4. Decide and record

Compare at least two options against the criteria from step 1 and choose. Record it in the PR under
"Research":

```markdown
**Decision:** <one sentence>
**Options considered:** <A> (chosen), <B> (rejected because ...), <C> (rejected because ...)
**Sources:** [RFC 8725 §3.1](https://...), [Teleport: lib/auth/...](https://...), ...
```

Stop researching when the sources agree and you can explain the trade-off in two sentences. If they
disagree, or the choice changes product behavior users will notice, present the options to the human
with your recommendation and wait.
