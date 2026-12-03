---
name: work-on-issue
description: The Privinux procedure for taking a GitHub issue from reading to an open, CI-green pull request. Use whenever asked to work on, fix, implement or pick up an issue (for example "work on #15").
argument-hint: "<issue number>"
---

# Work on a Privinux issue

Goal: a pull request a reviewer can merge without sending it back. Every past rework came from one
of four misses: a requirement skipped (often the frontend or docs part), a fallback that failed open,
tests that still passed with the bug put back, or a change that broke existing installs (an RBAC fix
that left nobody able to become admin). Each phase below exists to prevent one of those.

Work on one issue at a time. Do not start the next until this PR is open and CI is green.

## 1. Load the context

```bash
git switch main && git pull --ff-only
gh issue view <n> --comments
gh pr list --state open                    # is someone already touching this area?
```

Open every issue the text links to. Read `docs/PROJECT_STATUS.md` for the area and the code you
will change, including its tests.

## 2. List the requirements

Write a numbered checklist (R1, R2, ...) of everything the issue asks for: backend behavior, API
contract, frontend, CLI, docs, deployment manifests, tests. Add the implied ones:

- Security: what must be denied, to whom, and what happens on bad input or a database failure?
- Existing installs: does anything need a migration, a new setting, or a bootstrap path? Can anyone
  get locked out? If the fix needs another issue first, say so and plan to stack on it.
- Observability: which actions must write an audit entry?

If any requirement is ambiguous or the issue conflicts with the code, stop and ask the human with
specific questions and your recommended answer. Do not guess on security behavior.

## 3. Research, then design

Run the `/research` skill for the decisions this issue needs. Then write a short design in your
notes: files to change, data model and API changes (request, response, status codes), failure
modes, and a test plan that maps every requirement to at least one test. Check the design against
the guardrails in `CLAUDE.md`. If two designs are close, pick the simpler one.

## 4. Branch and write the tests first

```bash
git switch -c <type>/issue-<n>-<short-slug>   # e.g. fix/issue-15-persist-totp-secret
```

Write the tests from the requirements, not from your implementation. Run them and confirm each
fails for the right reason: an assertion about the missing behavior, not a typo or a setup error.
A compile error for a symbol that does not exist yet is fine at this point.

## 5. Implement

Make the smallest change that satisfies every requirement and follows `backend/CLAUDE.md` or
`frontend/CLAUDE.md`. No unrelated refactors: when you spot something else wrong, note it and file
an issue later. Never edit a test to make it pass; fix the code. If a test is truly wrong, explain
why in the PR.

## 6. Verify

1. Run every check for the areas you touched (see Commands in `CLAUDE.md`), including `gofmt`,
   vet, lint and the frontend build.
2. Mutation check: for each guard you added (an auth check, a validation, a transaction), break it
   on purpose, run the tests, confirm at least one fails, then restore it. Check with `git diff`
   that the restore is exact. Record what you broke and which test caught it.
3. Exercise the change for real when users can see it: run `privinux serve` and call the endpoint,
   run the CLI command, or open the screen with `npm run dev`. Use throwaway data.
4. Update `README.md`, `deploy/k8s/` and `docs/PROJECT_STATUS.md` when behavior, settings or status
   change.

## 7. Review your own diff

Read `git diff main...HEAD` as a strict reviewer and answer each point honestly:

- Is every requirement from step 2 met and tested? Walk the list.
- Does anything fail open, leak a secret, trust the client, or skip an audit entry?
- Is every error handled, and does every new status code have a test?
- Would the tests fail if the change were reverted? (Step 6.2 says yes.)
- Is there leftover debug output, commented-out code or an unrelated change?

If the `pr-review-toolkit` or `code-review` plugin is installed, run it now and fix what it finds.

## 8. Commit, push and open the PR

- Small Conventional Commits: `test(auth): ...`, `fix(auth): ...`, `docs(readme): ...`. Body says
  why, and ends with `Refs #<n>` (or `Closes #<n>` on the main commit).
- `git push -u origin <branch>`. Never push to `main`, never force-push.
- Write the PR body to a file and pass it with `--body-file` (PowerShell eats backticks in inline
  strings; a single-quoted here-string `@' ... '@` keeps them):

```powershell
@'
## Summary
...
Closes #<n>
'@ | Set-Content -Encoding utf8 "$env:TEMP\pr-<n>.md"
gh pr create --base main --title "fix(auth): require a strong JWT signing secret" --body-file "$env:TEMP\pr-<n>.md"
```

The body follows `.github/pull_request_template.md` and adds:
- Requirements: the R-list, each with the test that covers it.
- Research: the decision, the options you rejected and why, with source links.
- Verification: commands run, the mutation checks and what caught them, the manual check.
- Risks and rollout: settings to add, migrations, effects on existing installs, merge order if stacked.

The title is a Conventional Commit in lowercase after the colon; CI rejects anything else.

## 9. Report on the issue

```bash
git log --oneline main..HEAD
```

Comment on the issue (with `--body-file`) listing the branch name, the PR link and each commit hash
with its subject.

## 10. Get CI green, then stop

`gh pr checks <pr> --watch`. When a check fails, read its log (`gh run view <run-id> --log-failed`)
and fix the cause. Do not skip, disable or loosen a check. When everything is green, report to the
human: what changed, how it was verified, anything left open. Do not merge.
