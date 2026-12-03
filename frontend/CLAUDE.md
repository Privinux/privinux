# Frontend (React)

React 19, React Router 8 in framework mode as a single-page app (data loads in `clientLoader`),
Vite, Tailwind CSS 4, Base UI primitives, lucide icons. Node 24. `DESIGN.md` at the repo root is the
source of truth for every visual decision; read the relevant section before changing UI.

## Where things go

```
src/routes.ts            The route table. Every screen is registered here.
src/root.tsx             App shell, error boundary.
src/screens/<route>/     route.tsx per screen (loader + component). layouts/ holds shared layouts
                         (public, console, admin). Screens compose components; no shared logic here.
src/components/<name>/   index.tsx per shared component (button, panel, data-table, ...).
src/hooks/               React hooks (use-user, use-load-more, use-now).
src/lib/                 Plain TypeScript: api.ts (the only module that calls the backend),
                         load-page.ts, session.ts, roles.ts, nav.ts, time.ts, ssh.ts.
src/styles/              tokens.css (colors, type, spacing) and base.css. The only place colors live.
```

## Conventions

- All backend calls go through `api` in `src/lib/api.ts`. Errors arrive as `ApiError`; use its
  `unauthenticated` (401), `forbidden` (403) and `notAvailable` getters instead of status numbers.
- Pages that list data use `loadPage` and render every state it returns (`ok`, `forbidden`,
  `unavailable`, `error`), plus an empty state when `ok` has no items. No mock or placeholder data.
- Role checks in the UI (`isAdmin`) only decide what to show. The backend enforces access; a new
  admin screen goes under the admin layout in `routes.ts` and its endpoint behind `RequireAdmin`.
- Styling: Tailwind utilities with the tokens from `tokens.css`. No hex colors or new fonts outside
  `src/styles/`. Use `cn()` from `src/lib/cn.ts` to join class names.
- Imports use the `~/` alias for `src/`. Test files import the code under test with a relative path
  and an explicit `.ts` extension (`import { navFor } from "./nav.ts"`), because Node runs them
  directly; a module imported by a test may use `~/` only in `import type` lines, which Node strips.
- Accessibility: every control has a label, focus stays visible, and color is never the only signal.

## Tests

- Unit tests sit next to the code as `*.test.ts` and run with `npm test` (`node --test`). Keep logic
  that needs testing in `src/lib/` as plain functions so it can be tested without a browser.
- Before pushing: `npm run typecheck`, `npm test` and `npm run build` all pass.
- For visual or interaction changes, run `npm run dev` with the backend on :8080 and check the screen
  in a browser at desktop and narrow widths, in light and dark themes. Say in the PR what you checked.
