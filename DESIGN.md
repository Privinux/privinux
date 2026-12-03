---
name: Privinux
description: Self-hosted identity and privileged access for Linux, without Active Directory.
status: plan
colors:
  page: "#FAFAF8"
  surface: "#FFFFFF"
  surface-subtle: "#F3F2EF"
  border: "#E4E2DD"
  border-strong: "#CFCBC3"
  ink: "#1B1A17"
  ink-muted: "#5E5A52"
  ink-faint: "#8A857B"
  accent: "#1F3A5F"
  accent-hover: "#172C48"
  accent-subtle: "#EAEFF5"
  success: "#2E6B45"
  success-subtle: "#EEF5F0"
  warning: "#8A5B12"
  warning-subtle: "#FBF3E6"
  danger: "#A33A2B"
  danger-subtle: "#FBEEEC"
  dark-page: "#121211"
  dark-surface: "#1A1A18"
  dark-surface-subtle: "#232321"
  dark-border: "#2C2B28"
  dark-ink: "#EDEBE6"
  dark-ink-muted: "#A8A39A"
  dark-accent: "#8FB0DA"
typography:
  display:
    fontFamily: "Source Serif 4, Georgia, serif"
    fontSize: "clamp(2.5rem, 5vw, 4rem)"
    fontWeight: 500
    lineHeight: 1.08
    letterSpacing: "-0.01em"
  heading-1:
    fontFamily: "IBM Plex Sans, system-ui, sans-serif"
    fontSize: "1.5rem"
    fontWeight: 600
    lineHeight: 1.25
  heading-2:
    fontFamily: "IBM Plex Sans, system-ui, sans-serif"
    fontSize: "1.125rem"
    fontWeight: 600
    lineHeight: 1.35
  body:
    fontFamily: "IBM Plex Sans, system-ui, sans-serif"
    fontSize: "0.875rem"
    fontWeight: 400
    lineHeight: 1.55
  body-large:
    fontFamily: "IBM Plex Sans, system-ui, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.6
  small:
    fontFamily: "IBM Plex Sans, system-ui, sans-serif"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: 1.45
  mono:
    fontFamily: "IBM Plex Mono, ui-monospace, monospace"
    fontSize: "0.8125rem"
    fontWeight: 400
    lineHeight: 1.6
rounded:
  sm: "4px"
  md: "6px"
  lg: "10px"
spacing:
  1: "4px"
  2: "8px"
  3: "12px"
  4: "16px"
  6: "24px"
  8: "32px"
  12: "48px"
  16: "64px"
components:
  button-primary:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.surface}"
    rounded: "{rounded.md}"
    padding: "8px 16px"
    height: "36px"
  button-primary-hover:
    backgroundColor: "{colors.accent-hover}"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "8px 16px"
    height: "36px"
  button-danger:
    backgroundColor: "{colors.danger}"
    textColor: "{colors.surface}"
    rounded: "{rounded.md}"
    padding: "8px 16px"
    height: "36px"
  input:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.md}"
    padding: "8px 12px"
    height: "36px"
  panel:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.lg}"
    padding: "24px"
  sidebar:
    backgroundColor: "{colors.page}"
    width: "240px"
  badge:
    backgroundColor: "{colors.surface-subtle}"
    textColor: "{colors.ink-muted}"
    rounded: "{rounded.sm}"
    padding: "2px 8px"
  code-block:
    backgroundColor: "{colors.surface-subtle}"
    textColor: "{colors.ink}"
    typography: "{typography.mono}"
    rounded: "{rounded.md}"
    padding: "12px 16px"
---

# Privinux design and redesign plan

Status: plan. Nothing in this document is implemented yet. It defines the target look, the frontend and backend split, the migration away from the current Go HTML templates, and the landing page direction. It changes UI and architecture only. Product behavior stays exactly as it is today.

## Overview

### Why Privinux exists

Active Directory is expensive, and companies that run Linux have had no real alternative, so they are pushed into it anyway. Privinux is the alternative: a self-hosted identity and privileged-access platform that works with OpenLDAP and the other directory products on the market, and aims to give companies what Active Directory gives them today at a fraction of the cost.

Every surface is framed around four ideas:

- **Self-hosted.** It runs on your infrastructure, with your PostgreSQL. Nothing phones home.
- **Source-available.** BSL 1.1, standard protocols: LDAP, SSH certificates, PAM and NSS, TOTP.
- **Replaces Active Directory** for Linux-first organizations: one place for identity, MFA, roles, SSH access, and audit.
- **No vendor lock-in.** Bring the directory you already have. Your data stays in a database you own.

The landing page sells that message. The console proves it by being calm, fast, and obvious.

### Look and feel

Elegant, classic, modern, precise. The reference is a well-set technical manual, not a startup template.

- Few colors: warm paper neutrals, one ink-navy accent, and muted status colors used only for status.
- No gradients, glows, glass, or decorative illustration.
- Typography carries the character: a classic serif for landing headlines only, IBM Plex Sans for the interface, IBM Plex Mono for keys, fingerprints, certificates, and IDs. That mix fits a Linux security product.
- Hairline borders and whitespace create structure. Shadows exist only on things that float: dialogs, menus, toasts.
- Dense where operators work (tables, audit), roomy where people decide (landing, sign-in).

### Two audiences, two areas

From `PRODUCT.md`, admins and engineers do different jobs. The console splits accordingly:

- **My access** (every signed-in user): overview, SSH certificates, MFA, profile, my activity.
- **Administration** (admins): users, roles, audit log. Later: directories and hosts.

Keycloak does the same with a separate account console for end users and an admin console for operators. Privinux keeps both in one app with one navigation, split into two sections.

## Colors

The palette is deliberately small. Neutrals do 95% of the work.

| Role | Token | Use |
| --- | --- | --- |
| Page background | `page` `#FAFAF8` | App background and the landing page. Warm off-white, not pure white. |
| Surface | `surface` `#FFFFFF` | Panels, tables, inputs, dialogs. |
| Subtle surface | `surface-subtle` `#F3F2EF` | Table headers, code blocks, hovered rows, badges. |
| Border | `border` `#E4E2DD` | Hairline dividers and panel outlines. |
| Strong border | `border-strong` `#CFCBC3` | Input borders and secondary buttons. |
| Ink | `ink` `#1B1A17` | Headings and body text. |
| Muted ink | `ink-muted` `#5E5A52` | Descriptions, labels, table secondary text. Passes AA on page and surface. |
| Faint ink | `ink-faint` `#8A857B` | Placeholders and disabled text only. Never for information people must read. |
| Accent | `accent` `#1F3A5F` | Primary buttons, links, focus rings, the active nav item. The only brand color. |
| Status | `success`, `warning`, `danger` and their `-subtle` surfaces | Certificate validity, MFA state, errors, destructive actions. Never decorative. |

Rules:

- One primary button per view. Everything else is secondary or ghost.
- Status is never color-only. A status pill always carries a word ("Active", "Expires in 2 h", "Not enrolled").
- A dark theme is defined in the tokens (`dark-*`) and ships after the light console is complete. Components use semantic tokens only, so dark mode is a token swap, not a rewrite.
- Contrast target is WCAG 2.2 AA everywhere: 4.5:1 for text, 3:1 for UI boundaries and focus rings.

## Typography

- **Source Serif 4**: landing page display headlines only. Classic, readable, and not the default of every SaaS page.
- **IBM Plex Sans**: the whole interface. 14px is the console default (the same density Boundary's Helios system uses for data-heavy screens). 16px for landing body text and long forms on mobile.
- **IBM Plex Mono**: public keys, certificates, fingerprints, TOTP secrets, user IDs, IP addresses, timestamps in the audit log.

Scale: 13 / 14 / 16 / 18 / 24, plus the landing display size. Landing section headings use the 24px `heading-1` style, so there is no size between 24px and display. Weights 400, 500, 600 only. No all-caps labels, no letter-spaced eyebrows above headings, no single highlighted word in a headline.

Fonts are self-hosted as subset `woff2` files in the frontend, with `font-display: swap`. No Google Fonts request: a self-hosted security product must work offline and air-gapped.

## Layout

### Breakpoints

| Name | Width | Console navigation |
| --- | --- | --- |
| Mobile | under 640px | Top bar with product name and a menu button. Navigation opens as a full-height drawer. |
| Tablet | 640 to 1023px | Collapsed 64px icon rail. Labels appear on focus and hover, and the rail can be expanded. |
| Desktop | 1024px and up | Fixed 240px sidebar with both sections labeled. |
| Wide | 1440px and up | Same as desktop. Content stops growing at its measure instead of stretching. |

### Content measures

- Forms and settings: single column, 560px max.
- Tables: full content width.
- Landing text blocks: 65 to 75 characters per line.

### Console shell

```
+-----------+------------------------------------------------+
| Privinux  |  Page title                     [Primary action]|
|           |  One-line description                           |
| My access |------------------------------------------------|
|  Overview |                                                |
|  SSH      |  Content: panel, table, or form                |
|  MFA      |                                                |
|  Profile  |                                                |
|  Activity |                                                |
|           |                                                |
| Admin     |                                                |
|  Users    |                                                |
|  Roles    |                                                |
|  Audit    |                                                |
|           |                                                |
| user@host |                                                |
|  Sign out |                                                |
+-----------+------------------------------------------------+
```

Every console page uses the same `PageHeader` (title, description, actions) so screens read the same way.

### Responsive tables

Users and audit tables keep their columns on tablet and desktop. On mobile each row becomes a stacked card with label and value pairs, ordered by importance. No sideways scrolling for primary data.

### Touch

Interactive targets are at least 44px tall on touch devices. Buttons are 36px on desktop.

## Elevation & Depth

Flat by default. Structure comes from borders and spacing.

- Level 0: page and panels. No shadow, 1px `border`.
- Level 1: dropdown menus, popovers, toasts. `0 4px 16px rgba(27, 26, 23, 0.08)`.
- Level 2: dialogs and the mobile navigation drawer. `0 12px 32px rgba(27, 26, 23, 0.12)` with a `rgba(27, 26, 23, 0.32)` scrim.

## Shapes

- Radius 4px for badges and small controls, 6px for buttons and inputs, 10px for panels and dialogs. Nothing pill-shaped except status dots.
- 1px hairlines everywhere. No thick accent bars on the side of cards.
- Icons: Lucide, 16px in the console, 1.5px stroke, inheriting text color. No colored icon tiles.

## Components

Shared components live once in the frontend and are reused by every screen. A screen is assembled from these, with no page-specific styling.

| Component | Purpose |
| --- | --- |
| `AppShell` | Sidebar, rail, or drawer by breakpoint, plus the content area. |
| `NavSection`, `NavItem` | The two navigation sections. The active item uses the accent. |
| `PageHeader` | Title, description, and the page actions. |
| `Panel` | Bordered surface for grouped content. |
| `Button` | Primary, secondary, ghost, danger. Small and medium. Loading state keeps its width. |
| `Field` | Label, control, hint, and inline error. Wraps `Input`, `Textarea`, `Select`. |
| `DataTable` | Column headers, empty state, loading skeleton, "Load more" pagination, stacked layout on mobile. |
| `StatusPill`, `Badge` | Status with a word. Roles as neutral badges, not colored by role name. |
| `CodeBlock` | Monospace value with a Copy button, and optionally Download. Used for certificates, keys, and secrets. |
| `Stepper` | Numbered steps for MFA enrollment. |
| `Dialog`, `ConfirmDialog` | Focus-trapped dialogs for confirmations and details. |
| `Toast` | Result of an action, announced to screen readers. Replaces success and error query strings in URLs. |
| `EmptyState` | What this area is for, and the one action that fills it. |
| `Skeleton` | Loading placeholders that match final layout, so nothing jumps. |

Interaction rules:

- No full page reloads. Navigation is client-side. Forms submit in place, show inline errors, and confirm with a toast.
- Motion is limited to 150 to 200ms opacity and position transitions on menus, dialogs, drawers, and toasts. Nothing animates on page load. `prefers-reduced-motion` turns transitions off.
- Every interactive element has a visible `accent` focus ring.

## Do's and Don'ts

Do:

- Say what something does in plain words. "Request certificate", not "Submit".
- Show real state: certificate expiry, MFA enrolled or not, role list.
- Keep unfinished capabilities visible as "Not available yet", or hide them. Never show a working-looking button that leads to a 404.
- Use monospace for anything a person might copy into a terminal.

Don't:

- Use gradients, glows, glass effects, or stock illustrations.
- Center-align grids of identical feature cards.
- Invent customer logos, testimonials, statistics, or pricing.
- Claim a capability on the landing page that the product does not have today.
- Load fonts, scripts, or analytics from third-party hosts.

## Competitor research

| Product | Layout and navigation | Density and visual language | What Privinux takes | What Privinux avoids |
| --- | --- | --- | --- | --- |
| [Teleport](https://goteleport.com) | Left sidebar grouped by domain (Resources, Identity Governance, Zero Trust Access). Collapsible side panel with a "keep expanded" option, expanded by default for new users. Unified resources list with filters and pinning. | Moving to a token-based design system with CSS variables. Marketing site is busy: all-caps labels, numbered markers, stats, logo walls. | Grouped sidebar, expanded by default on first visit. One resource list with filters. | Showing navigation for features a user cannot use (a [common complaint](https://github.com/gravitational/teleport/discussions/67312)). Loud marketing. |
| [HashiCorp Boundary](https://developer.hashicorp.com/boundary/tutorials/get-started-community/community-get-started-console) | Contextual sidebar that changes with scope (global, org, project). List, then detail page with tabs, and a "Manage" menu for actions. | Helios design system: neutral palette, semantic tokens, 14px default body for dense data, WCAG AA color pairs, icons in default color. | Neutral semantic tokens, 14px density, list-then-detail pattern, one actions menu per object. | Deep scope hierarchy. Privinux has one organization and does not need scope switching. |
| [Keycloak](https://www.keycloak.org) | PatternFly sidebar split into Manage (daily work) and Configure (setup). Navigation items appear only with the right permissions. Separate Account console for end users. | Consistent save and edit patterns across screens. Help opens on click instead of hover tooltips. "Learn more" links to docs. | The self-service versus admin split. Permission-aware navigation. Consistent form patterns. | Generic enterprise styling and very long settings pages. |
| [Tailscale](https://tailscale.com) | Machines list with search, filters, and a row overflow menu for actions. | Calm, plain-spoken marketing. Headline is one sentence in a real voice. | Row actions in an overflow menu. Plain-language landing headline. | Testimonial walls and usage statistics, which Privinux does not have. |
| [Smallstep](https://smallstep.com/product/ssh/) and SSH certificate dashboards | Certificate table with Active, Expiring, and Expired filters. Inspect opens a dialog instead of a new page. | Status is the main visual signal. | Certificate status filters and an inspect dialog for certificate details. | Nothing specific. |

The common pattern across all of them: a persistent left sidebar grouped by job, neutral surfaces, compact tables, status shown with words, and one actions area per object. Privinux follows that pattern, and differs in tone: quieter, more classic typography, and an honest landing page with no fabricated proof.

## Architecture: two containers

Keep it simple. One frontend app, one Go API, and the database Privinux already uses.

```
privinux/
  frontend/          All UI. React app, built to static files.
    Dockerfile       Node build stage, then a small static server.
  backend/           All server code. The current Go module, unchanged in behavior.
    Dockerfile       Go build stage, then a minimal runtime image.
  pam/  nss/         Host modules. They run on Linux machines, not in either container.
  compose.yaml       frontend, backend, postgres.
```

- **frontend container**: serves the built app and the prerendered landing page. It reverse-proxies `/api/*` to the backend, so the browser talks to one origin: no CORS, and the session cookie stays `httpOnly`.
- **backend container**: the Go service serves `/api/*` only. No HTML templates, no static files.
- **postgres**: the existing database, as its own service in Compose. In Kubernetes it stays external or a separate chart dependency.

Moving the Go code under `backend/` keeps the module path `github.com/privinux/privinux`, so imports do not change.

### Frontend stack

Decision, reviewed in December 2026: React with TypeScript, built by Vite into static files. The review compared React, Vue 3, Svelte 5 with SvelteKit's static adapter, Solid, Preact, Qwik, and server-rendered Go templates with htmx. React is not the smallest or the fastest of these. It stays because the costs it adds are small at Privinux's scale, and the things it buys matter most for a small team building a long-lived open-source console.

| Choice | Why |
| --- | --- |
| React 19 with TypeScript | Component model for shared UI. The largest pool of developers and of accessible component libraries. |
| Vite | Fast builds and a simple config. Output is plain static files. |
| React Router v8 in framework mode, `ssr: false`, with `prerender: ["/"]` | Client-side navigation without page reloads. The landing page is static HTML built at deploy time, and every other path loads the SPA fallback. No Node server in production ([docs](https://reactrouter.com/how-to/pre-rendering)). |
| Tailwind CSS v4 with this file's tokens in `@theme` | One token source. Utility classes only inside shared components. |
| Base UI for dialog, alert dialog, menu, tabs, toast, and the mobile navigation drawer | Unstyled and accessible, so the components take this file's look without a fight. Built by the original Radix authors, stable since December 2025, with monthly releases ([releases](https://base-ui.com/react/overview/releases)). Radix remains the fallback. |
| Lucide icons | Simple, consistent stroke icons. |
| A small `api.ts` fetch client | No global state library. Route `clientLoader` functions fetch, `clientAction` functions mutate, and the router revalidates. |

#### Why this, for Privinux

- **Size is not the constraint it looks like.** React and React DOM are about 61 KB gzipped, against 15 KB for Svelte 5 and 27 KB for Vue ([jsbenchmarks.com](https://jsbenchmarks.com/)). That difference is downloaded once from the Privinux origin, then cached, and it fits inside the budget below.
- **Runtime speed is not the constraint either.** React is slower than Svelte or Vue on the [js-framework-benchmark](https://krausest.github.io/js-framework-benchmark/2026/chrome158.html), but that benchmark creates and updates 1,000 to 10,000 rows. Privinux pages show 20 users or 50 audit events at a time, where the gap between candidates shrinks to a few milliseconds.
- **Accessible primitives have depth.** React has three maintained headless libraries: Base UI (MUI), React Aria (Adobe), and Radix (WorkOS). If one stalls, the others cover the same components. Radix itself went ten months without a stable release in 2025 and 2026 ([comparison](https://dbggr.dev/articles/headless-react-ui-libraries-compared/)), which is why Base UI is the first choice.
- **Hiring and contributors.** React was used by 44.7% of respondents in the 2025 Stack Overflow survey, against 17.6% for Vue and 7.2% for Svelte ([survey](https://survey.stackoverflow.co/2025/technology)). An open-source Active Directory alternative needs outside contributors who can start without learning a new framework.
- **Peers converged on it.** Teleport, Keycloak, Okta, Casdoor, and FreeIPA's new console are React (table below). Keycloak and FreeIPA both left older stacks, AngularJS and Dojo, and moved to React.
- **It fits the two containers.** The build is static files plus one prerendered page. The frontend container serves them and proxies `/api`. Nothing runs Node in production, and nothing loads from a third-party host, so it works air-gapped.

The known cost is churn in the router: React Router moved from v6 to v7 to v8 in about two years, with v8 released in June 2026. Privinux uses only the documented SPA and prerender options to keep upgrades small.

#### Candidates compared

Size is the gzipped JavaScript of a minimal app, from [jsbenchmarks.com](https://jsbenchmarks.com/) (htmx and Alpine.js from [jsKjs](https://jskjs.org/jquery/weight/)). Speed is the weighted geometric mean from the [js-framework-benchmark, Chrome 158](https://krausest.github.io/js-framework-benchmark/2026/chrome158.html), where 1.00 is the fastest possible and lower is better. Hiring is usage in the [2025 Stack Overflow survey](https://survey.stackoverflow.co/2025/technology).

| Candidate | Size | Speed | Complexity for this console | Ecosystem and hiring | Verdict |
| --- | --- | --- | --- | --- | --- |
| React 19 + Vite + React Router | 61 KB | 1.55 | Moderate. Hooks and effects need discipline. Router has churn. | 44.7%. Base UI, React Aria, Radix. | **Chosen.** |
| Svelte 5 + SvelteKit static adapter | 15 KB | 1.18 | Lowest. Least code, built-in transitions, scoped CSS. SPA fallback and prerender are built in ([docs](https://svelte.dev/docs/kit/single-page-apps)). | 7.2%, most admired. Bits UI, led by one maintainer ([npm](https://www.npmjs.com/package/bits-ui)). | **Runner-up.** |
| Vue 3.5 + Vite + Vue Router | 27 KB | 1.28 | Low to moderate. | 17.6%. Reka UI, formerly Radix Vue ([repo](https://github.com/unovue/reka-ui)). | Viable. Not better than Svelte on size, or than React on depth. |
| Solid 1.9 | 8 KB | 1.13 | Moderate. Looks like React, but behaves differently. | Small. Few component libraries. Solid 2 is in release candidate. | Too thin an ecosystem for a small team. |
| Preact 11 | 10 KB | 1.61 (hooks) | Low, with React's API. | React libraries through `preact/compat`, but Radix is untested on Preact and has open breakages ([issue](https://github.com/preactjs/preact/issues/3666)). | Saves size, risks the accessible components. |
| Qwik 1.20 | Loads code per interaction | 3.28 | High. Built for server-rendered public sites, and needs a server. Qwik 2 is still a release candidate ([InfoQ](https://www.infoq.com/news/2026/11/quik-2-streaming/)). | Small. | Wrong shape for a console behind a login. |
| Go templates or templ + htmx + Alpine.js | 16 KB + 19 KB | htmx not benchmarked. Alpine.js: 2.95 | Low at first. Rises as dialogs, menus, and toasts are hand-written. | Small for UI work. Menus, tabs, and toasts are yours to make accessible. | Rejected. See below. |

The runner-up was close. [Pocket ID](https://github.com/pocket-id/pocket-id/blob/main/frontend/package.json), a self-hosted identity provider with the same Go, Gin, and GORM backend as Privinux, ships Svelte 5, SvelteKit's static adapter, Bits UI, and Tailwind, and its interface is well regarded. Svelte would give a quarter of React's runtime size and less code per screen. It lost on two points that matter more for Privinux: a contributor pool about one sixth of React's, and accessible components that depend mostly on one library and one lead maintainer. If the people building the console already work in Svelte and not React, Svelte is the better choice, and nothing else in this plan changes.

#### How comparable consoles were built

Each row was checked against the project's own source or documentation in December 2026.

| Product | Console stack | Backend | What happened | Source |
| --- | --- | --- | --- | --- |
| Teleport | React 19, Vite, React Router 8, styled-components, an in-house design system. Not Next.js. | Go | Still React. | [package.json](https://github.com/gravitational/teleport/blob/master/package.json) |
| HashiCorp Boundary | Ember 5.12 (Octane), Ember CLI, Handlebars templates. | Go | Still Ember. No React migration was found. Recent work is Ember maintenance. | [admin package.json](https://github.com/hashicorp/boundary-ui/blob/main/ui/admin/package.json) |
| Keycloak | React 18, PatternFly 5, Vite, for both the admin and the account console. | Java | The AngularJS admin console was replaced and removed in Keycloak 21. The old account console was server-side FreeMarker, not AngularJS. Maintainers say React was chosen because PatternFly supports it and AngularJS reached end of life, and that it makes customization harder. | [admin package.json](https://github.com/keycloak/keycloak/blob/main/js/apps/admin-ui/package.json), [migration guide](https://docs.redhat.com/en/documentation/red_hat_build_of_keycloak/26.6/html/migration_guide/migrating-themes), [discussion](https://github.com/keycloak/keycloak/discussions/24087) |
| FreeIPA | Legacy: Dojo and jQuery single-page app over JSON-RPC. New: React 18, PatternFly 6, Vite. | Python | Being replaced. The new web UI is a separate React project. | [legacy build](https://www.freeipa.org/page/V3/WebUI_build), [new package.json](https://github.com/freeipa/freeipa-webui/blob/main/package.json) |
| OpenText (NetIQ) Identity Manager | Angular. The dashboard moved from AngularJS to Angular 13 in 4.8.6. | Java, Tomcat | Migrated within the Angular family. | [release notes](https://www.netiq.com/documentation/identity-manager-48/releasenotes_idm486/data/new-features-and-enhancements.html) |
| Okta | Odyssey, Okta's design system for admin experiences, is React on MUI. The console source is not public. | Not public | Odyssey moved from a fully custom build to MUI, partly to ease hiring, by one designer's account. | [Odyssey](https://github.com/okta/odyssey), [npm](https://www.npmjs.com/package/@okta/odyssey-react-mui) |
| Authentik | Lit 3 web components with PatternFly CSS, built with esbuild. | Python | Still Lit. | [web package.json](https://github.com/goauthentik/authentik/blob/main/web/package.json) |
| Zitadel | Console is Angular 21 with Angular Material. Only the login UI is Next.js. | Go | Split stack: two frameworks in one product. | [CONTRIBUTING](https://github.com/zitadel/zitadel/blob/main/CONTRIBUTING.md) |
| Casdoor | React 19, Vite, Radix, Tailwind, Lucide. | Go | Close to the stack chosen here. | [web package.json](https://github.com/casdoor/casdoor/blob/master/web/package.json) |
| Pocket ID | Svelte 5, SvelteKit static adapter, Bits UI, Tailwind 4. | Go, Gin, GORM | The runner-up stack, on Privinux's own backend stack. | [frontend](https://github.com/pocket-id/pocket-id/blob/main/frontend/package.json), [go.mod](https://github.com/pocket-id/pocket-id/blob/main/backend/go.mod) |
| Kanidm | Askama server templates with htmx. Replaced a Yew WebAssembly UI in 1.4.0. | Rust | Rewritten to be "simpler and faster". The team will not return to WebAssembly because of maintenance cost. | [release notes](https://github.com/kanidm/kanidm/blob/master/RELEASE_NOTES.md), [discussion](https://github.com/kanidm/kanidm/discussions/4096) |

#### Why not Go templates with htmx

The lighter path is real: Kanidm shows an identity product can run well on server templates and htmx. With `hx-boost` and partial swaps it avoids full page reloads, native `<dialog>` handles focus for dialogs, and CSS handles responsive tables. It was not chosen for four reasons:

- **It breaks the two-container split.** The HTML would be rendered by Go, so UI and server code would live in the backend container again. A separate Go and templ frontend service is possible, but that is two Go services, with the UI still rendered on the server.
- **It doubles the API surface.** PAM, NSS, the CLI, and automation need JSON. htmx needs HTML fragment endpoints. Every screen would need both.
- **The hard components become hand-written again.** Menus, tabs, toasts, and the mobile drawer would be custom Alpine.js or plain JavaScript with hand-built keyboard and screen reader support. That is the setup Privinux is leaving: hand-written pages, one stylesheet, and one script.
- **The pool of people who build UI this way is small,** and there is no shared library of accessible components for it.

Islands, for example Astro with Preact islands, were also set aside. They suit a mostly static site with a few interactive parts. Privinux is the reverse: one static landing page and a console that is interactive on every screen, which ends up as a single-page app with an extra tool in front of it.

Deliberately not used: Next.js or any runtime server rendering, React Server Components, Redux or other global stores, a separate data-fetching cache library, CSS-in-JS, animation libraries, Preact compatibility mode, component kits whose default look would have to be fought (MUI, PatternFly, Ant Design), and scripts or fonts from any third-party host.

Performance budget: under 150 KB of gzipped JavaScript for the first console route, of which React and React DOM take about 61 KB. Code is split per route, and each additional route adds under 30 KB. The landing page works without JavaScript. No request leaves the Privinux origin.

### API the frontend needs

The UI must not change product behavior. Most calls already exist under `/api`. A few operations exist today only as HTML routes and need JSON equivalents that return the same data:

| Screen | Endpoint | Today |
| --- | --- | --- |
| Sign in, register | `POST /api/login`, `POST /api/register` | Exists |
| Profile | `GET /api/profile` | Exists |
| Profile edit | `UpdateProfile` handler | Handler exists, needs an `/api` route |
| SSH certificate | `POST /api/ssh-cert` | Exists and already returns the certificate, so the new screen can show it |
| MFA | `POST /api/enable-mfa`, `POST /api/verify-mfa` | Exists |
| Roles | `POST /api/roles`, `POST /api/assign-role` | Exists. Listing roles does not exist yet, so the list stays "Not available yet" |
| Admin users | Same query as `/admin/users` | HTML only, needs a JSON route |
| Admin audit | Same query as `/admin/audit` | HTML only, needs a JSON route |
| Sign out | Clear the session cookie | HTML route, needs `POST /api/logout` |

Session: `/api/login` sets the same `httpOnly` cookie the web flow uses today, and the API middleware accepts that cookie. The SPA never stores the token in `localStorage`.

## Migration from templates to the new frontend

The current UI is about eight months old: twelve standalone HTML templates, one hand-written stylesheet, and one script, rendered by Gin. It is replaced, not refactored.

Phases, each shippable on its own. Old pages keep working until their replacement ships.

1. **Scaffold.** Create `frontend/` with the tokens above, fonts, the shared components, and `AppShell`. Add both Dockerfiles and `compose.yaml`. Go keeps serving templates during the migration.
2. **Auth and overview.** Sign in, register, overview, profile.
3. **Self-service.** SSH certificate request (showing the returned certificate), MFA enrollment, my activity.
4. **Administration.** Users, roles, audit, using the JSON routes listed above.
5. **Landing page.** The new public page, prerendered.
6. **Remove the old UI.** Delete `web/templates`, `web/static`, `LoadHTMLGlob`, and the HTML routes in `pkg/web`. The Go service serves `/api` only. The frontend redirects old paths.

### Route map

| Today | New route | Area |
| --- | --- | --- |
| `/` | `/` | Public |
| `/login`, `/register` | `/login`, `/register` | Public |
| `/dashboard` | `/overview` | My access |
| `/profile` (renders the dashboard today) | `/overview` | My access |
| `/ssh-cert` | `/ssh` | My access |
| `/enable-mfa` | `/mfa` | My access |
| `/profile/edit` | `/profile` | My access |
| `/audit` | `/activity` | My access |
| `/roles` | `/admin/roles` | Administration |
| `/admin/users` | `/admin/users` | Administration |
| `/admin/audit` | `/admin/audit` | Administration |
| `/logout` | `POST /api/logout`, then `/login` | Public |

Two old paths change meaning. Today `/profile` shows the dashboard. In the new app `/profile` is the edit-profile screen and `/overview` is the dashboard, so old `/profile` links go to `/overview` during the migration and the redirect is removed once phase 6 is done.

### Screen plan

- **Sign in and register.** Centered form on the paper background, product name and one line of positioning above it. Inline errors. No success messages in the URL.
- **Overview.** Replaces six identical cards with real state: MFA status, the latest certificate and its expiry, roles held, and one next action ("Enroll MFA", "Request a certificate"). A row shows real state only when the API returns it. The backend does not store the TOTP secret on the user, does not persist issued certificates, and has no certificate or role listing for a user today, so those rows read "Not available yet" until it does. The screen never claims "Not enrolled" or "No certificate" when it cannot know.
- **SSH certificates.** Paste a public key into a monospace field. The key type is checked as you type. On success the certificate appears in a `CodeBlock` with Copy and Download. The validity window is read from the certificate itself unless the API response adds it.
- **MFA.** A three-step `Stepper`: generate, add to authenticator (secret in a `CodeBlock`, and a QR code rendered in the browser from the same secret), verify the 6-digit code.
- **Profile.** Email, first name, last name. Username shown read-only. Password change stays hidden until it exists.
- **Activity.** The user's own events in a compact table. Shows "Not available yet" until the API returns per-user events, instead of the current placeholder text.
- **Admin users.** `DataTable` with username, email, roles as badges, and created date. Row actions in an overflow menu. Actions whose routes do not exist today (edit, manage roles) are not shown.
- **Admin roles.** Create-role form in a panel. The role list shows "Not available yet" until listing exists.
- **Admin audit.** Dense table: time, user, action, resource, IP. Action names as neutral badges. The event's details text opens in a row dialog, so the current Details column is not lost. Times shown in the viewer's local zone, with UTC on hover. Filters appear only once the JSON route supports them.

## Landing page direction

The current landing page is weak and buggy. It needs a full replacement, not a polish.

What is wrong today:

- A blue gradient header and hero, followed by six identical centered cards. It reads as a generic template.
- It claims hardware keys, biometrics, and "enterprise-grade" features the product does not have.
- "Get Started" sends visitors to self-registration, which is the wrong first step for an identity product evaluated by admins.
- Every page duplicates its own header and footer. `layout.html` exists but is unused, so navigation differs between pages (some point to `/dashboard`, others to `/profile`).
- `favicon.ico` is missing, so every page logs a 404.
- The shared `.btn` style is full-width, so hero buttons depend on overrides.
- It never explains the reason Privinux exists: an alternative to Active Directory.

### New structure

Mode: Persuade, quiet version. Classic serif headline, generous whitespace, one accent color.

1. **Header.** Wordmark, links to How it works, Self-hosting, GitHub, and Sign in. Collapses to a menu on mobile.
2. **Hero.** One serif headline about running identity without Active Directory, for example "Identity for Linux, without Active Directory." A one-sentence subline: self-hosted, source-available, works with the directory you already run. Primary action "Deploy self-hosted" (docs or the GitHub README), secondary "Sign in". Beside it on desktop and below it on mobile, a real product element instead of an illustration: a short terminal block showing a signed SSH certificate.
3. **The problem.** A short paragraph in plain language: Active Directory is expensive, Linux teams have had no real alternative, so they pay for it anyway. No invented statistics.
4. **How it works.** A simple line diagram: your directory (OpenLDAP or another LDAP server), then Privinux (identity, MFA, roles, SSH certificate authority, audit), then your Linux hosts (PAM and NSS, `sshd` trusting the Privinux CA).
5. **What Active Directory gives you, and the Privinux equivalent.** A two-column table, each row with an honest status label.
6. **Self-hosted and source-available.** BSL 1.1, free under 500 employees, runs on your servers or Kubernetes, data in your PostgreSQL, no lock-in.
7. **Final call to action.** Deploy self-hosted, or read the docs.
8. **Footer.** License, GitHub, docs, and a status link.

### Honesty rule for the landing page

The positioning is the product's direction. The landing page states it, and each capability carries its real status until it ships:

| Claim | Status today |
| --- | --- |
| Self-hosted, Go and PostgreSQL | Available |
| Source-available, BSL 1.1 | Available |
| Works with OpenLDAP and other directories | Planned. Not in the code yet |
| Users, sign-in, profile | Available |
| MFA | TOTP enrollment available. Not enforced at sign-in yet |
| SSH certificate authority | Issues certificates. Persistent CA key in progress |
| Linux host login (PAM and NSS) | Prototype |
| Roles and access control | Roles exist. Enforcement in progress |
| Audit log | Partial |

Labels are words ("Available", "In progress", "Planned"), not colors alone. "A fraction of the cost" stays qualitative until there is real pricing to compare.

## Project to-do alignment

The to-do list lives in `docs/PROJECT_STATUS.md`, section 7. The `.github/copilot-instructions.md` checklist is out of date: it marks the project as compiled, which is not true now. Items that affect this redesign:

| To-do item | Effect on the redesign |
| --- | --- |
| P0: restore a green build | Blocks everything. The frontend cannot be wired to an API that does not build. |
| P0: fix the Dockerfile (Go version, copy `web/`) | Replaced by the two Dockerfiles in this plan. The backend image no longer needs `web/`. |
| P1: real RBAC | Until it exists, the Administration section is visible to every signed-in user, which matches today's behavior. Once the API reports roles, navigation hides it for non-admins. |
| P1: fix roles and admin routes, user audit page | The redesign never shows those dead links. They appear when the routes exist. |
| P1: MFA (stored secret, QR, enforcement) | The MFA screen is designed for the full flow. Only the parts that work today are shown. |
| P1: SSH CA (return certificate, persistence) | The JSON API already returns the certificate, so the new screen shows it. Persistence is backend work. |
| P3: Helm, OpenAPI | The two-container split maps directly to a chart. An OpenAPI spec would type the frontend client. |

None of these are part of the redesign. The redesign shows each capability as it is, and grows as the backend catches up.
