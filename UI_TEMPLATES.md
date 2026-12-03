# Privinux UI templates

Status: plan. Nothing in this document is implemented. It turns the design system in `DESIGN.md` into screen templates, a component inventory, and a file layout. `DESIGN.md` is the source of truth. If this file and `DESIGN.md` disagree, `DESIGN.md` wins and this file is corrected.

This document is framework-neutral. It describes components by their behavior, markup roles, and tokens, not by the tools that build them. It changes UI only. Product behavior stays as it is today.

Contents:

1. Foundations recap
2. Wireframe templates
3. Component inventory
4. Two-container file structure
5. Template decisions that `DESIGN.md` does not yet contain

## 1. Foundations recap

### Color tokens

Names and values are copied from `DESIGN.md`. Components reference semantic token names only, never hex values.

| Role | Token | Value | Use in templates |
| --- | --- | --- | --- |
| Page | `page` | `#FAFAF8` | App background, landing background, sidebar background |
| Surface | `surface` | `#FFFFFF` | Panels, tables, inputs, dialogs, secondary buttons |
| Subtle surface | `surface-subtle` | `#F3F2EF` | Table headers, code blocks, row hover, badges, skeletons |
| Border | `border` | `#E4E2DD` | Panel outlines, dividers, table rules |
| Strong border | `border-strong` | `#CFCBC3` | Input borders, secondary button borders |
| Ink | `ink` | `#1B1A17` | Headings, body text |
| Muted ink | `ink-muted` | `#5E5A52` | Descriptions, labels, secondary table text |
| Faint ink | `ink-faint` | `#8A857B` | Placeholders and disabled text only |
| Accent | `accent`, `accent-hover`, `accent-subtle` | `#1F3A5F`, `#172C48`, `#EAEFF5` | Primary button, links, focus ring, active nav item. The only brand color. |
| Status | `success`, `warning`, `danger` and `-subtle` | `#2E6B45`, `#8A5B12`, `#A33A2B` and `#EEF5F0`, `#FBF3E6`, `#FBEEEC` | Status only. Never decoration. |

The `dark-*` tokens exist in `DESIGN.md` and ship after the light console. Templates are drawn in the light theme and use semantic tokens so dark mode is a token swap.

### Typography

Families: Source Serif 4 for the landing display headline only, IBM Plex Sans for everything else, IBM Plex Mono for keys, certificates, secrets, fingerprints, IDs, IP addresses, and audit timestamps. Weights are 400, 500, and 600. No all-caps labels and no letter-spaced eyebrows.

| Style | Family | Size | Weight | Line height | Where |
| --- | --- | --- | --- | --- | --- |
| `display` | Source Serif 4 | `clamp(2.5rem, 5vw, 4rem)` (40 to 64px) | 500 | 1.08, tracking -0.01em | Landing hero headline only |
| `heading-1` | IBM Plex Sans | 24px | 600 | 1.25 | Console page title. Landing section headings. |
| `heading-2` | IBM Plex Sans | 18px | 600 | 1.35 | Panel titles, dialog titles, landing sub-headings |
| `body-large` | IBM Plex Sans | 16px | 400 | 1.6 | Landing body text, hero subline, mobile form inputs |
| `body` | IBM Plex Sans | 14px | 400 | 1.55 | Console default |
| `small` | IBM Plex Sans | 13px | 400 | 1.45 | Hints, table headers (weight 500), badges, footers |
| `mono` | IBM Plex Mono | 13px | 400 | 1.6 | Keys, certificates, secrets, IDs, IPs, audit times |

Console summary: page title 24/600/1.25, panel title 18/600/1.35, body and controls 14/400/1.55, labels 14/500, hints and table headers 13, code 13 mono. Landing summary: hero 40 to 64 serif, section headings 24/600, body 16/400/1.6, code 13 mono.

Inputs use 16px on mobile so mobile browsers do not zoom on focus.

### Spacing

The base unit is 4px. The scale in `DESIGN.md` is 4, 8, 12, 16, 24, 32, 48, 64. Template usage:

| Purpose | Value | Token step |
| --- | --- | --- |
| Icon to label gap | 8px | 2 |
| Input padding | 8px 12px | 2 and 3 |
| Button padding | 8px 16px | 2 and 4 |
| Label to control, control to hint | 4px | 1 |
| Gap between fields in a form | 16px | 4 |
| Gap between buttons in a row | 8px | 2 |
| Panel padding | 24px desktop and tablet, 16px mobile | 6, 4 |
| Gap between panels in the console | 24px | 6 |
| Gap between a page header and its content | 24px | 6 |
| Table cell padding | 8px 12px (compact audit rows) | 2 and 3 |
| Landing section vertical padding | 64px desktop, 48px tablet, 32px mobile | 16, 12, 8 |
| Landing gap between a section heading and its content | 24px | 6 |

Page gutters (the space between the viewport edge and content):

| Breakpoint | Width | Gutter |
| --- | --- | --- |
| Mobile | under 640px | 16px |
| Tablet | 640 to 1023px | 24px |
| Desktop | 1024px and up | 32px |
| Wide | 1440px and up | 32px, and content stops growing at its cap (section 5) |

### Radius and elevation

| Item | Value |
| --- | --- |
| Badges, small controls | 4px (`rounded.sm`) |
| Buttons, inputs, code blocks | 6px (`rounded.md`) |
| Panels, dialogs | 10px (`rounded.lg`) |
| Level 0 (page, panels) | No shadow, 1px `border` |
| Level 1 (menus, popovers, toasts) | `0 4px 16px rgba(27, 26, 23, 0.08)` |
| Level 2 (dialogs, mobile drawer) | `0 12px 32px rgba(27, 26, 23, 0.12)` and a `rgba(27, 26, 23, 0.32)` scrim |

Nothing is pill-shaped except status dots. Icons are 16px, 1.5px stroke, in the text color.

### Rules that apply to every template

- One primary button per view.
- Status always carries a word. Color reinforces it and never carries it alone.
- Anything a person might copy into a terminal is monospace.
- A capability that does not work yet is hidden, or shown with the label "Not available yet". Never a working-looking control that fails.
- No full page reloads. Forms submit in place, errors appear inline, results appear as a toast or in the page.
- Times are shown in the viewer's local zone. UTC is available on hover and focus, and in detail dialogs.

## 2. Wireframe templates

Legend for the wireframes: `[Label]` is a button, `[ input ]` is a text control, `( )` is a status pill or badge, `====` is a code block, `----` is a hairline border. Wireframes show structure, not exact proportions.

### 2.0 Console app shell

The shell wraps every signed-in screen. It is the `AppShell` component in its console variant.

Navigation content:

| Section | Items | Notes |
| --- | --- | --- |
| My access | Overview, SSH certificates, MFA, Profile, Activity | Visible to every signed-in user |
| Administration | Users, Roles, Audit | Visible to every signed-in user today, because admin authorization does not exist. Hidden for non-admins once the API reports roles. |
| Footer of sidebar | Signed-in username, Sign out | Sign out sends `POST /api/logout` and then routes to `/login` |

Section labels are sentence case, `small` 13px, weight 500, `ink-muted`. The active item uses `accent` text on `accent-subtle`, weight 500. Other items are `ink-muted`, and `surface-subtle` on hover.

Desktop, 1024px and up. The sidebar is 240px, fixed, on `page` with a 1px `border` on its right edge.

```
+------------+----------------------------------------------------------------+
| Privinux   |  Page title                                  [Primary action]  |
|            |  One-line description                                          |
| My access  |----------------------------------------------------------------|
|  Overview  |                                                                |
|  SSH cert. |   Content: panels, a table, or a form                          |
|  MFA       |                                                                |
|  Profile   |                                                                |
|  Activity  |                                                                |
|            |                                                                |
| Administr. |                                                                |
|  Users     |                                                                |
|  Roles     |                                                                |
|  Audit     |                                                                |
|            |                                                                |
| alice      |                                                                |
| [Sign out] |                                                                |
+------------+----------------------------------------------------------------+
```

Tablet, 640 to 1023px. A 64px icon rail replaces the sidebar. Each item is an icon with an accessible name. The label appears as a tooltip on hover and focus. A button at the top of the rail expands it to the full 240px sidebar as an overlay at Level 2, which closes on Escape, on outside click, and after navigation.

```
+----+---------------------------------------------------------+
| P  |  Page title                           [Primary action]  |
|----|  One-line description                                   |
| o  |---------------------------------------------------------|
| k  |                                                         |
| m  |   Content, 24px gutters                                 |
| u  |                                                         |
| r  |                                                         |
| a  |                                                         |
+----+---------------------------------------------------------+
```

Mobile, under 640px. A top bar holds the wordmark and a menu button. The menu opens a full-height drawer from the left at Level 2 over a scrim. The drawer contains both sections, the username, and Sign out. The page header stacks: title, description, then actions full width.

```
+------------------------------+      +------------------------------+
| Privinux              [Menu] |      | Privinux             [Close] |
|------------------------------|      |------------------------------|
| Page title                   |      | My access                    |
| One-line description         |      |  Overview                    |
| [Primary action]             |      |  SSH certificates            |
|                              |      |  MFA                         |
| Content, 16px gutters        |      |  Profile                     |
|                              |      |  Activity                    |
|                              |      | Administration               |
|                              |      |  Users                       |
|                              |      |  Roles                       |
|                              |      |  Audit                       |
|                              |      | alice          [Sign out]    |
+------------------------------+      +------------------------------+
```

Drawer behavior: focus moves to the first item on open, is trapped inside, and returns to the menu button on close. Nav items are at least 44px tall.

Loading: while the first route data loads, the shell renders immediately and the content area shows skeletons. The shell never waits on data.

Error: if the session has expired (an API call returns unauthorized), the router goes to `/login` and shows the toast "Your session expired. Sign in again."

### 2.1 Landing page (`/`)

Template: `AppShell` public variant (header and footer), then stacked sections. The page is prerendered and works without JavaScript. Container width is capped (section 5). Text blocks hold 65 to 75 characters per line.

Regions, in order:

| # | Region | Content | Components |
| --- | --- | --- | --- |
| 1 | Header | Wordmark, links: How it works, Self-hosting, GitHub, Sign in | `AppShell` (public), `Button` (ghost, secondary) |
| 2 | Hero | Serif headline, one-sentence subline, primary and secondary action, terminal element | `Button`, `CodeBlock` (terminal variant) |
| 3 | The problem | Heading and two short paragraphs in plain language | none |
| 4 | How it works | Three-node diagram: directory, Privinux, Linux hosts | `Panel` (diagram nodes) |
| 5 | What Active Directory gives you | Table: capability, Privinux equivalent, status | `DataTable` (static variant), `StatusPill` |
| 6 | Self-hosted and open | Heading, short paragraph, a list of four facts | `Panel` |
| 7 | Final call to action | One sentence, two actions | `Button` |
| 8 | Footer | License, GitHub, docs | `AppShell` (public) |

Content hierarchy: the headline is the largest element on the page. The terminal block is the second. The table is the densest and carries the most trust. Alternate section backgrounds are not used. Sections are separated by 64px of space and, where useful, a 1px `border` rule.

#### Desktop wireframe, part A: header and hero

```
+--------------------------------------------------------------------------------+
| Privinux      How it works   Self-hosting   GitHub              [ Sign in ]     |
|--------------------------------------------------------------------------------|
|                                                                                |
|  Identity for Linux,                    +--------------------------------------+
|  without Active Directory.              | Example output                       |
|                                         |======================================|
|  Privinux is a self-hosted, open        | $ ssh-keygen -L -f id_ed25519-cert.pub|
|  source identity and privileged access  |   Type: ssh-ed25519-cert-v01@openssh |
|  platform. It works with the directory  |         .com user certificate        |
|  you already run.                       |   Principals:                        |
|                                         |           alice                      |
|  [ Deploy self-hosted ]  [ Sign in ]    |   Valid: <start> to <end>            |
|                                         |======================================|
|                                         +--------------------------------------+
+--------------------------------------------------------------------------------+
```

Hero notes:

- Left column about 7 of 12 grid columns, right column 5. Both are top-aligned.
- Headline is Source Serif 4 `display`. Sentence case, no highlighted word, no gradient text.
- The subline is `body-large`, max 52 characters per line, `ink-muted`.
- "Deploy self-hosted" is the one primary button. It links to the repository README until a deployment guide exists. "Sign in" is secondary.
- The terminal element is a `CodeBlock` in its terminal variant: `surface-subtle`, 1px `border`, mono 13px, with a caption "Example output" in `small` `ink-muted` above it. It shows the inspection of an SSH certificate, which is real OpenSSH output of the kind Privinux issues. Values that depend on a person or a date use clearly generic placeholders (`alice`, `<start>`, `<end>`). It is a sample, and the caption says so. It is not a screenshot and not an illustration. It has no window chrome and no traffic-light dots.
- The terminal text is real text, selectable, and has an accessible name ("Example SSH certificate output").

#### Desktop wireframe, part B: problem and how it works

```
|--------------------------------------------------------------------------------|
|  Linux teams have had no real alternative                                      |
|                                                                                |
|  Active Directory is expensive. Organizations that run Linux have had no       |
|  real alternative for identity and access, so many pay for it anyway.          |
|  Privinux is built to be that alternative.                                     |
|--------------------------------------------------------------------------------|
|  How it works                                                                  |
|                                                                                |
|  +----------------+        +------------------------+      +----------------+ |
|  | Your directory |  --->  | Privinux               | ---> | Your Linux     | |
|  | OpenLDAP or    |        | Identity, MFA, roles,  |      | hosts          | |
|  | another LDAP   |        | SSH certificate        |      | PAM and NSS;   | |
|  | server         |        | authority, audit       |      | sshd trusts    | |
|  | (Planned)      |        | (Self-hosted)          |      | the Privinux CA| |
|  +----------------+        +------------------------+      | (In progress)  | |
|                                                             +----------------+ |
+--------------------------------------------------------------------------------+
```

How-it-works notes:

- The diagram is three `Panel` nodes joined by 1px `ink-muted` connectors with arrowheads. It is built from real elements (text and borders), not an image, so it scales, translates, and is readable by assistive technology.
- Each node carries the status word of what it depicts, using `StatusPill`. The directory node is "Planned" because directory support is not in the code yet. The hosts node is "In progress" because PAM and NSS are a prototype.
- The paragraph under the heading says in one sentence what flows: identities come from the directory, Privinux issues certificates and enforces roles, hosts trust Privinux.
- The problem section contains no statistics and no price comparison. "Expensive" stays qualitative until real pricing exists.

#### Desktop wireframe, part C: table, open section, call to action, footer

```
|--------------------------------------------------------------------------------|
|  What Active Directory gives you, and the Privinux equivalent                  |
|                                                                                |
|  Active Directory gives you     Privinux equivalent             Status         |
|  -----------------------------  ------------------------------  -------------  |
|  Central accounts and sign-in   Users, registration, sign-in    (Available)    |
|  Directory integration          Works with OpenLDAP and other   (Planned)      |
|                                 directories                                    |
|  Multi-factor authentication    TOTP enrollment. Not yet        (In progress)  |
|                                 required at sign-in                            |
|  Group-based access             Roles. Enforcement in progress  (In progress)  |
|  Privileged access policies     Access policies                 (Planned)      |
|  Linux login on managed hosts   PAM and NSS modules (prototype) (In progress)  |
|  Privileged SSH                 SSH certificate authority       (In progress)  |
|  Audit trail                    Audit log (partial)             (In progress)  |
|--------------------------------------------------------------------------------|
|  Self-hosted and open                                                          |
|  Apache 2.0.  Runs on your servers or Kubernetes.                              |
|  Your data stays in your PostgreSQL.  Bring the directory you already have.    |
|--------------------------------------------------------------------------------|
|  Run it on your own infrastructure.      [ Deploy self-hosted ]  [ Read docs ] |
|--------------------------------------------------------------------------------|
|  Apache 2.0   GitHub   Docs                                                    |
+--------------------------------------------------------------------------------+
```

Table notes:

- Three columns. Status is the last column, left-aligned, so the eye lands on it after the equivalent. The status words are exactly "Available", "In progress", "Planned".
- Rows reflect the honesty table in `DESIGN.md`. A row never promises more than its status. Where a status needs a qualifier ("Not yet required at sign-in"), the qualifier is in the equivalent column in plain words.
- Status colors: Available uses `success`, In progress uses `warning`, Planned uses `ink-muted` on `surface-subtle`. Each is a word with a dot, never a dot alone.
- A one-line note under the table: "Status reflects the code today. This table is updated as items ship."
- Row text is `body` 14px, or `body-large` 16px on landing. Header row is `small` 13px weight 500 on `surface-subtle`.
- The self-hosted section is a short list of four plain facts, left-aligned. It is not a grid of identical cards.
- "Read docs" appears only when a docs destination exists. Until then the call to action has one button.
- The footer holds license, GitHub, and docs links when they exist. A status link is added when a status page exists.

#### Mobile variant

Single column, 16px gutters, sections separated by 32px.

```
+------------------------------+
| Privinux              [Menu] |
|------------------------------|
| Identity for Linux,          |
| without Active Directory.    |
|                              |
| Privinux is a self-hosted,   |
| open source identity and     |
| privileged access platform.  |
|                              |
| [ Deploy self-hosted ]       |
| [ Sign in ]                  |
|                              |
| Example output               |
| ============================ |
| $ ssh-keygen -L -f id_ed2... |
|   Principals: alice          |
| ============================ |
+------------------------------+
```

Mobile behavior:

- The header collapses to the wordmark and a menu button. The menu opens a drawer with the four links and "Sign in".
- Both hero buttons are full width and stack. The primary is first.
- The terminal block sits below the actions. Long lines scroll horizontally inside the block only. The page never scrolls sideways.
- The how-it-works diagram stacks vertically, with a downward connector between nodes.
- The AD table becomes stacked rows. Each row shows the capability as a bold line, the equivalent below it, and the status pill last.

#### Tablet notes

- Hero stays two columns from 768px. Between 640 and 767px it stacks as on mobile.
- The diagram stays horizontal if all three nodes fit at a minimum of 176px each. Otherwise it stacks.
- The table keeps three columns.
- Gutters are 24px. Section padding is 48px.

#### States

| State | Behavior |
| --- | --- |
| Loading | None needed. The page is prerendered static HTML. |
| Empty | Not applicable. |
| Error | Not applicable. The page has no data requests. If the Sign in route fails, the login screen handles it. |
| Signed in | The header shows "Overview" in place of "Sign in" when a session cookie exists. The prerendered page does not require this. |

### 2.2 Login (`/login`) and register (`/register`)

Both routes use one template: a centered form on the `page` background inside the public `AppShell` (a minimal header with the wordmark only, no footer links beyond the license).

Desktop wireframe:

```
+--------------------------------------------------------------------------------+
| Privinux                                                                       |
|                                                                                |
|                        Self-hosted identity and access                         |
|                        for Linux.                                              |
|                                                                                |
|                  +----------------------------------------+                    |
|                  |  Sign in                               |                    |
|                  |                                        |                    |
|                  |  Username                              |                    |
|                  |  [                                  ]  |                    |
|                  |  Password                              |                    |
|                  |  [                                  ]  |                    |
|                  |                                        |                    |
|                  |  [ Sign in ]                           |                    |
|                  +----------------------------------------+                    |
|                  No account yet? Create an account                             |
+--------------------------------------------------------------------------------+
```

Regions and hierarchy:

1. Wordmark at top left.
2. A one-line positioning statement in `body-large`, `ink-muted`, above the panel. It does not use the serif.
3. A `Panel` of 400px width containing the title (`heading-1`), the fields, and one primary `Button`.
4. A text link to the other form under the panel.

Variants of the same template:

| Variant | Title | Fields | Primary button | Link under panel |
| --- | --- | --- | --- | --- |
| Login | Sign in | Username, Password | Sign in | No account yet? Create an account |
| Register | Create an account | Username, Email, Password, First name (optional), Last name (optional) | Create account | Already have an account? Sign in |

The fields match the current forms. The register variant marks optional fields with "(optional)" in the label. Required fields have no asterisk. The password hint on register states only rules the server enforces.

Components: `AppShell` (public), `Panel`, `Field` with `Input`, `Button`, `Toast`.

Behavior:

- Submission happens in place with `POST /api/login` or `POST /api/register`. No page reload.
- On login success the router goes to `/overview`. On register success the router goes to `/login` and shows the toast "Account created. Sign in." No success text in the URL.
- The first field is focused on load. Enter submits. Password fields use the correct autocomplete values (`current-password` on login, `new-password` on register).
- Failure shows a form-level error line above the button, in `danger`, starting with the word "Error" or the server's message in plain words, for example "Username or password is incorrect." Focus moves to the first invalid field. The error is announced.

States:

| State | Behavior |
| --- | --- |
| Default | Empty fields, enabled primary button |
| Loading | Button label becomes "Signing in…" or "Creating account…", width unchanged, button not clickable, form `aria-busy` |
| Error | Form-level error plus field-level errors when the server names a field |
| Empty | Not applicable |

Responsive:

- Mobile: the panel becomes full width at 16px gutters. The panel border and radius stay. Inputs are 44px tall with 16px text. The positioning line wraps under the wordmark.
- Tablet: the panel stays 400px and is centered. Vertical position is top-weighted (about 15% from the top), not true center, so the keyboard does not push it off screen.
- Desktop: same as tablet.

### 2.3 Dashboard and Overview (`/overview`)

Purpose: show the user's real access state and the one next thing to do. It replaces the six identical cards with a page that reads like a short status report.

Desktop wireframe inside the console shell:

```
+------------+----------------------------------------------------------------+
| Privinux   |  Overview                                                      |
|            |  Your access to Linux hosts through Privinux.                  |
| My access  |----------------------------------------------------------------|
|  Overview  |  +----------------------------------------------------------+  |
|  ...       |  | Next step                                                |  |
|            |  | Enroll multi-factor authentication                       |  |
|            |  | Add an authenticator app to your account.                |  |
|            |  | [ Enroll MFA ]                                           |  |
|            |  +----------------------------------------------------------+  |
|            |                                                                |
|            |  +----------------------------------------------------------+  |
|            |  | Your access                                              |  |
|            |  |----------------------------------------------------------|  |
|            |  | Multi-factor authentication    (Not enrolled)   Set up   |  |
|            |  |----------------------------------------------------------|  |
|            |  | SSH certificate         (Valid) expires in 23 h  Renew   |  |
|            |  |   Principal alice, valid until Dec 4, 2026, 7:41 PM      |  |
|            |  |----------------------------------------------------------|  |
|            |  | Roles                   (developer) (admin)              |  |
|            |  +----------------------------------------------------------+  |
+------------+----------------------------------------------------------------+
```

Regions:

1. `PageHeader`: title "Overview", description. No header action. The primary action lives in the next-step panel, so there is still one primary button per view.
2. Next-step `Panel`: a `heading-2` title, one sentence, and one primary `Button`. It shows exactly one next action, chosen by the precedence table below.
3. "Your access" `Panel`: a definition list with three rows. Each row has a label (`ink-muted`), the real value with a `StatusPill` or `Badge`, and a text-link action on the right. Rows are separated by 1px `border` rules. It is a list, not cards.

Next-step precedence:

| Order | Condition | Title | Action (primary) |
| --- | --- | --- | --- |
| 1 | MFA status is "Not enrolled" | Enroll multi-factor authentication | Enroll MFA, routes to `/mfa` |
| 2 | No current certificate, or the certificate is expired | Request an SSH certificate | Request certificate, routes to `/ssh` |
| 3 | Certificate expires within 1 hour | Renew your SSH certificate | Request certificate, routes to `/ssh` |
| 4 | Everything current | Nothing needed right now | No button. A sentence: "Your access is up to date." |

Rows in "Your access", with the real state each can show:

| Row | States | Value shown |
| --- | --- | --- |
| Multi-factor authentication | Enrolled, Not enrolled, Not available yet | `StatusPill` with the word. Action: "Set up" or "Manage" only when it works. |
| SSH certificate | Valid, Expiring soon, Expired, None yet, Not available yet | `StatusPill` ("Valid", "Expires in 40 min", "Expired"), plus principal and valid-until time in `small`. Action: "Request certificate" or "Renew". |
| Roles | Roles listed, No roles, Not available yet | Neutral `Badge` per role. "No roles assigned" in `ink-muted` when empty. |

Honesty rule for this screen: a row shows a real state only when the API returns that data. The backend does not store the TOTP secret on the user, does not persist issued certificates, and has no certificate listing today. Until it does, the MFA and certificate rows display "Not available yet" in `ink-muted` with their link action, and the next-step panel falls back to row 2 ("Request an SSH certificate"). The screen never claims "Not enrolled" or "No certificate" when it cannot know that.

Components: `PageHeader`, `Panel`, `Button`, `StatusPill`, `Badge`, `Skeleton`, `EmptyState` (only if the whole data request fails).

States:

| State | Behavior |
| --- | --- |
| Loading | The header renders. The next-step panel shows a skeleton of one title line, one text line, and a button-sized block. "Your access" shows three skeleton rows of the same height as real rows. No layout shift when data arrives. |
| Empty | A new user with real data sees "Request an SSH certificate" as the next step, "Not enrolled" for MFA, and "No roles assigned". There is no separate empty screen. |
| Error | If the data request fails, the panels are replaced by one `EmptyState`: "Could not load your access." with a "Try again" secondary `Button`. The error text is announced. |

Responsive:

- Mobile: the panels are full width with 16px padding. Each "Your access" row stacks: label on the first line, value and pill on the second, link action on the third, and the link target is at least 44px tall. The next-step button is full width.
- Tablet: the layout matches desktop in one column. Panels fill the content width.
- Desktop: one column, content cap per section 5. The rows keep label, value, and action on one line.

### 2.4 Roles (`/admin/roles`)

Purpose: create a role. Listing roles does not exist yet, so the list region says so.

Desktop wireframe:

```
+------------+----------------------------------------------------------------+
| ...        |  Roles                                                         |
| Administr. |  Create roles for your organization.                           |
|  Users     |----------------------------------------------------------------|
|  Roles <   |  +--------------------------------------+                      |
|  Audit     |  | Create role                          |                      |
|            |  |                                      |                      |
|            |  | Role name                            |                      |
|            |  | [                                 ]  |                      |
|            |  | For example: admin, developer        |                      |
|            |  | Description (optional)               |                      |
|            |  | [                                 ]  |                      |
|            |  |                                      |                      |
|            |  | [ Create role ]                      |                      |
|            |  +--------------------------------------+                      |
|            |                                                                |
|            |  +----------------------------------------------------------+  |
|            |  | Existing roles                    (Not available yet)    |  |
|            |  | Listing roles needs an API that does not exist yet.      |  |
|            |  | Roles you create are saved.                              |  |
|            |  +----------------------------------------------------------+  |
+------------+----------------------------------------------------------------+
```

Regions:

1. `PageHeader`: title "Roles", description "Create roles for your organization." No header action, because the create form is the page's primary content and holds the one primary button.
2. "Create role" `Panel`, 560px max width, with two `Field`s (Role name, Description) and a primary `Button` "Create role".
3. "Existing roles" `Panel`, full content width, with a "Not available yet" `Badge` in its header and a two-sentence explanation. This is a labeled `EmptyState`, not a disabled table.

Behavior:

- Submit sends `POST /api/roles`. On success the form clears, focus returns to Role name, and a toast says `Role "developer" created.`
- Role name is required. The inline error appears under the field on blur and on submit.
- A server error (for example a duplicate name) appears as a form-level error above the button and is announced.
- The create form does not offer assigning a role to a user, because no screen for it is designed yet.

States:

| State | Behavior |
| --- | --- |
| Loading | Button label "Creating…", width unchanged, fields read-only |
| Empty | The "Not available yet" panel is the permanent empty state until listing exists |
| Error | Field-level and form-level errors in `danger`, with words |
| After listing exists | The "Existing roles" panel becomes a `DataTable` (name, description, created). Its `EmptyState` says "No roles yet" and points to the form. |

Responsive: on mobile both panels are full width with 16px padding, the primary button is full width, and the "Not available yet" badge wraps under the panel title. On tablet and desktop the form panel is 560px and the list panel fills the width.

### 2.5 MFA enrollment (`/mfa`)

Purpose: enroll a TOTP authenticator. Three steps, one visible at a time, shown in a `Stepper`.

Desktop wireframe, step 2 active:

```
+------------+----------------------------------------------------------------+
| ...        |  Multi-factor authentication                                   |
|  MFA <     |  Add an authenticator app to your account.                     |
|            |----------------------------------------------------------------|
|            |  (1) Generate -- (2) Add to authenticator -- (3) Verify        |
|            |                                                                |
|            |  +--------------------------------------------------------+    |
|            |  | Add the secret to your authenticator app               |    |
|            |  |                                                        |    |
|            |  |  +-----------+   Scan the QR code with any             |    |
|            |  |  |  QR code  |   authenticator app that supports       |    |
|            |  |  |  (192px)  |   time-based codes (TOTP).              |    |
|            |  |  +-----------+                                         |    |
|            |  |                  Or enter this secret manually:        |    |
|            |  |                  ================================      |    |
|            |  |                  JBSWY3DPEHPK3PXP        [ Copy ]      |    |
|            |  |                  ================================      |    |
|            |  |                                                        |    |
|            |  |  [ Continue ]                                          |    |
|            |  +--------------------------------------------------------+    |
+------------+----------------------------------------------------------------+
```

Step content:

| Step | Title | Content | Primary button |
| --- | --- | --- | --- |
| 1 Generate | Generate a secret | One paragraph: what MFA adds and that you need an authenticator app. | Generate secret |
| 2 Add to authenticator | Add the secret to your authenticator app | QR code rendered in the browser from the same secret the server returned, on a white 192px tile with a 16px quiet zone. Beside or below it, the secret in a `CodeBlock` with Copy. | Continue |
| 3 Verify | Enter the 6-digit code | One `Field`: Verification code. Monospace, 6 characters, numeric keyboard, `autocomplete="one-time-code"`. | Verify and enable MFA |

Regions: `PageHeader`, `Stepper`, one `Panel` per active step (560px max).

Behavior and rules:

- Step 1 sends `POST /api/enable-mfa`. Step 3 sends `POST /api/verify-mfa` with the code and the secret.
- The QR code and the secret come from one value, so they always match. The QR is drawn in the browser. No third-party image service is called.
- A secondary "Back" button is available on steps 2 and 3. Completed steps in the stepper are marked with a check and the word "Done".
- Step 2 states plainly: "If you leave this page, you will need to generate a new secret." The server does not store the secret on your account today.
- On success the stepper shows all steps complete, a toast says "Multi-factor authentication enabled.", and the panel shows a closing line: "Privinux does not ask for this code at sign-in yet." This keeps the screen honest about current behavior. When enforcement ships, this line is removed.
- An invalid code shows the inline error "That code is not valid. Check the code in your app and try again." The field keeps its value and keeps focus.

States:

| State | Behavior |
| --- | --- |
| Loading | Step 1 button "Generating…". Step 3 button "Verifying…". Width unchanged. |
| Error | Generation failure: form-level error with "Try again". Wrong code: inline field error. |
| Empty | Not applicable. The first step is the starting state. |
| Complete | All steps done, closing line shown, button "Back to overview" (secondary) |

Responsive:

- Mobile: the stepper becomes a compact line "Step 2 of 3: Add to authenticator" with a thin progress rule, not three labeled nodes. The QR code is centered and 192px, and the secret `CodeBlock` sits under it at full width with the Copy button below the value. The verify field is 44px tall, 16px text, and the primary button is full width.
- Tablet: the full stepper shows. The QR and the secret sit side by side if the panel is at least 520px wide, and stack otherwise.
- Desktop: as drawn.

### 2.6 SSH certificate request (`/ssh`)

Purpose: paste a public key and get a signed certificate.

Desktop wireframe, before and after submission:

```
+------------+----------------------------------------------------------------+
| ...        |  SSH certificates                                              |
|  SSH cert <|  Request a signed certificate for your public key.             |
|            |----------------------------------------------------------------|
|            |  +--------------------------------------------------------+    |
|            |  | Public key                                             |    |
|            |  | Paste the contents of your .pub file.                  |    |
|            |  | +----------------------------------------------------+ |    |
|            |  | | ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAA...            | |    |
|            |  | |                                                    | |    |
|            |  | +----------------------------------------------------+ |    |
|            |  | (ssh-ed25519)  Key type recognized                     |    |
|            |  |                                                        |    |
|            |  | [ Request certificate ]                                |    |
|            |  +--------------------------------------------------------+    |
|            |                                                                |
|            |  +--------------------------------------------------------+    |
|            |  | Certificate                       (Valid) Expires in 23 h|    |
|            |  | Principal      alice                                   |    |
|            |  | Valid from     Dec 3, 2026, 7:41 PM                    |    |
|            |  | Valid until    Dec 4, 2026, 7:41 PM                    |    |
|            |  | ====================================================== |    |
|            |  | ssh-ed25519-cert-v01@openssh.com AAAAIHNzaC1lZDI1NT... |    |
|            |  | ====================================================== |    |
|            |  | [ Copy ]  [ Download ]                                 |    |
|            |  | Save it next to your private key as <key name>-cert.pub|    |
|            |  +--------------------------------------------------------+    |
+------------+----------------------------------------------------------------+
```

Regions:

1. `PageHeader`: title "SSH certificates", description. No header action.
2. Request `Panel` (560px max): a `Field` with a `Textarea` in monospace 13px, minimum 5 lines, resizable vertically, no spellcheck, no autocorrect, no autocapitalize. One hint line. A validation line. The primary `Button` "Request certificate".
3. Result `Panel`, rendered only after success, below the request panel: title, `StatusPill`, a definition list (principal, valid from, valid until), a `CodeBlock` with Copy and Download, and a one-line instruction.

Inline key-type validation, run as the user types and on paste (debounced by about 200ms), and again on submit:

| Input | Validation line | Style |
| --- | --- | --- |
| Empty | No message | none |
| Starts with `ssh-ed25519`, `ecdsa-sha2-nistp256`, `ecdsa-sha2-nistp384`, `ecdsa-sha2-nistp521`, or `ssh-rsa` and has a key field | The key type as a `StatusPill`, plus "Key type recognized" | `success` |
| Starts with `-----BEGIN` | "This looks like a private key. Paste the public key from the .pub file instead, and never share a private key." | `danger` with the word "Error" |
| Anything else | "Key type not recognized. Supported types: ssh-ed25519, ecdsa-sha2-nistp256, ecdsa-sha2-nistp384, ecdsa-sha2-nistp521, ssh-rsa." | `danger` with the word "Error" |

The browser check only catches obvious mistakes. The server is the authority and may reject a key the browser accepted. The server message is then shown inline in the same place.

Behavior:

- The submit button is never disabled for invalid input. Clicking it with an invalid key focuses the textarea and shows the validation error, so the person learns why.
- Submit sends `POST /api/ssh-cert` with `public_key`. The response contains the certificate, which is shown in the result panel. The validity window shown is the real one for that certificate. If the response does not state it, the browser reads it from the certificate itself.
- Copy writes the full certificate to the clipboard and changes its label to "Copied" for 2 seconds. A toast is not needed for Copy.
- Download saves the certificate as a text file. The suggested file name is `privinux-cert.pub`, and the instruction line tells the person to save it beside their private key as `<key name>-cert.pub`, which is the name OpenSSH looks for.
- Times are local, with UTC on hover and focus. The expiry pill reads "Valid" with "Expires in 23 h", then "Expires in 40 min" in `warning` below 1 hour, then "Expired" in `danger`. The countdown updates once a minute.
- A new successful request replaces the previous result. The result panel gets focus-visible attention by scrolling into view and moving focus to its title.

States:

| State | Behavior |
| --- | --- |
| Default | Empty textarea, no validation line, result panel absent |
| Loading | Button "Requesting…", width unchanged, textarea read-only |
| Error | Inline validation error or server error under the textarea, announced |
| Success | Result panel shown, toast "Certificate issued." |
| Empty | The result region is absent, not an empty box |

Responsive:

- Mobile: panels are full width at 16px padding. The textarea is full width. The certificate `CodeBlock` wraps lines (word-break) with a 240px max height and internal scroll. Copy and Download are full-width buttons stacked below it, each 44px tall. The definition list stacks label over value.
- Tablet: single column as drawn.
- Desktop: single column with the 560px form measure. The result panel may widen to the content cap to give the certificate more width.

### 2.7 Audit (`/admin/audit`)

Purpose: let admins review system events. This is the densest screen.

Desktop wireframe:

```
+------------+----------------------------------------------------------------+
| ...        |  Audit log                                                     |
| Administr. |  System activity and user actions.                             |
|  Audit <   |----------------------------------------------------------------|
|            |  [Action: All v]  [ Search user          ]                     |
|            |  +----------------------------------------------------------+  |
|            |  | Time          User    Action      Resource       IP      |  |
|            |  |----------------------------------------------------------|  |
|            |  | Dec 3, 7:41   alice   (login)     session        10.0.4.7|  |
|            |  |  PM                                              Details |  |
|            |  | Dec 3, 7:38   bob     (register)  user bob       10.0.4.9|  |
|            |  | Dec 3, 7:12   alice   (logout)    session        10.0.4.7|  |
|            |  +----------------------------------------------------------+  |
|            |                         [ Load more ]                          |
+------------+----------------------------------------------------------------+
```

Regions:

1. `PageHeader`: "Audit log" and description. No primary action. Export is not shown, because it does not exist.
2. Filter bar, above the table: an Action `Select` and a User search `Input`. This bar is rendered only when the JSON audit route accepts those filters. It is hidden otherwise. It never filters just the loaded page, because that would show a misleading subset when more rows exist.
3. `DataTable` inside a `Panel` with no inner padding.
4. "Load more" secondary `Button` below the table when another page exists.

Columns:

| Column | Content | Style |
| --- | --- | --- |
| Time | Local date and time, for example "Dec 3, 2026, 7:41 PM". Hover and focus show the UTC time. | Mono 13px, `ink` |
| User | Username | `body` |
| Action | Action name | Neutral `Badge`. The badge is not colored by action name. |
| Resource | The resource affected | `body`, truncated with ellipsis and full text in a tooltip on tablet |
| IP | IP address | Mono 13px, `ink-muted` |
| (none) | Row action "Details" | Opens a `Dialog` with every field, including the details text and the UTC time. Shown only when the event has details. |

The current audit page shows a Details column. `DESIGN.md` lists five columns. This template keeps the five columns and moves details into a row dialog so no information is lost. See section 5.

Behavior:

- Newest first. Rows are 40px tall on desktop. The header row is `surface-subtle`, `small` 13px weight 500, sticky at the top of the table region while scrolling.
- Hovering a row uses `surface-subtle`. Rows are not clickable as a whole. Only the Details button acts.
- UTC on hover is also reachable by keyboard: the time cell contains a focusable element that shows the UTC value on focus, and the Details dialog always shows it, so touch users can read it.
- "Load more" appends rows. Focus stays on the button, and a polite announcement states "20 more events loaded."

States:

| State | Behavior |
| --- | --- |
| Loading | Header row real, body shows 8 skeleton rows of final height. The filter bar is real. |
| Empty | `EmptyState` inside the panel: "No events yet." and one sentence: "Events appear here after people sign in or change access." No action button. With active filters: "No events match these filters." and a "Clear filters" secondary button. |
| Error | `EmptyState` with "Could not load the audit log." and a "Try again" secondary button. Announced. |
| Load more loading | The button label becomes "Loading…", width unchanged. Existing rows stay. |

Responsive:

- Mobile: each row becomes a stacked card inside the panel, separated by 1px `border` rules. The first line holds the Action badge and the local time. Below it are label and value pairs in order of importance: User, Resource, IP. The Details button is the last line, 44px tall. Filters stack full width above the cards and collapse behind a "Filters" secondary button that opens a `Dialog` if more than two filters exist. There is no sideways scrolling.
- Tablet: columns stay. Resource truncates. The rail keeps more width for the table.
- Desktop: as drawn. Wide: the table fills the content cap.

### 2.8 Other screens built from these templates

These screens are not wireframed separately. Each is an assembly of the templates above, which is how the inventory stays small.

| Screen | Built from |
| --- | --- |
| Profile (`/profile`) | The Roles form layout: one `Panel`, `Field`s for email, first name, last name, read-only username with a hint, primary `Button` "Save changes". A password change section is hidden until it exists. |
| Admin users (`/admin/users`) | The Audit layout: `PageHeader`, `DataTable` (username, email, roles as `Badge`s, created), "Load more". No row actions are shown, because edit and role routes do not exist. |
| Activity (`/activity`) | `PageHeader` and one `EmptyState` labeled "Not available yet" until the API returns per-user events. Then the Audit layout without the User column. |

## 3. Component inventory

Sixteen components. Every screen above is assembled from these and nothing else. Names match `DESIGN.md`, with `StatusPill` and `Badge` listed separately and `NavSection` and `NavItem` grouped with the sidebar.

### State recipes shared by all components

| State | Recipe |
| --- | --- |
| Default | Tokens as given in `DESIGN.md` for that component |
| Hover | Primary button `accent-hover`. Secondary and ghost buttons, nav items, and table rows use `surface-subtle`. Links underline. |
| Focus | `:focus-visible` shows a 2px `accent` ring with a 2px offset. No component removes it. Contrast against its background is at least 3:1. |
| Disabled | `ink-faint` text on `surface-subtle`, `border` outline, `aria-disabled="true"`, no pointer events. A disabled control is accompanied by a hint that says why. |
| Loading | The label changes to a word ("Requesting…"), the control keeps its width, and the container sets `aria-busy="true"`. No spinner animation, in line with the motion rule. |
| Error | 1px `danger` border, message in `danger` that begins with a word, `aria-invalid="true"`, message linked with `aria-describedby`, announced politely. |

Touch rule for all interactive components: on touch devices (coarse pointer), targets are at least 44px tall, and adjacent targets have at least 8px between them. On desktop, controls are 36px tall.

### AppShell

- Purpose: page frame. Console variant: sidebar, rail, or drawer plus content. Public variant: header and footer around a content area.
- Variants: console, public.
- States: default. The navigation open and closed states for the rail and drawer. Loading is the shell rendered with its content area in skeletons.
- Accessibility: one `main` landmark, a skip link to it as the first focusable element, `nav` landmarks with names ("Primary"), the current item marked `aria-current="page"`. Drawer focus is trapped and returns to the menu button on close. Escape closes the drawer and the expanded rail.
- Used by: all screens.

### Sidebar, NavSection, NavItem

- Purpose: the two navigation sections and their items. `Sidebar` is the 240px container, `NavSection` is a labeled group, `NavItem` is one link.
- Variants: full (label and icon), rail (icon only with tooltip), drawer (full, 44px items).
- States: default, hover, focus, active (`accent` on `accent-subtle`), disabled is not used because an unavailable route is not listed.
- Accessibility: section labels are headings or `aria-labelledby` group names. Icon-only items carry an accessible name. Active state is conveyed by `aria-current`, a bolder weight, and color, not color alone.
- Used by: every console screen through `AppShell`.

### TopBar

- Purpose: mobile-only header with the wordmark and the menu button.
- Variants: console, public (adds "Sign in" on landing).
- States: default, menu open.
- Accessibility: the menu button has the name "Menu", `aria-expanded`, and `aria-controls` pointing at the drawer. 44px target.
- Used by: all screens on mobile, landing and login on all sizes in its public form.

### PageHeader

- Purpose: title, one-line description, and the page actions, so every console screen reads the same way.
- Variants: with action, without action.
- States: default, loading (title real, description skeleton only if it depends on data).
- Accessibility: the title is the page's only `h1`. Route changes move focus to it and update the document title.
- Used by: Overview, Roles, MFA, SSH, Audit, Profile, Users, Activity.

### Panel

- Purpose: bordered surface for grouped content.
- Variants: default (24px padding), flush (no padding, for tables), with header (title and optional trailing badge or action).
- States: default, loading (content replaced by skeletons).
- Accessibility: a panel with a title is a `section` named by that title.
- Used by: Overview, Roles, MFA, SSH, Audit, Login, Register, Profile, Landing.

### Button

- Purpose: every action.
- Variants: primary, secondary, ghost, danger. Sizes: small, medium (36px, 44px on touch). Full width on mobile where stated in the templates. Icon-only buttons are ghost and require an accessible name.
- States: default, hover, focus, disabled, loading (label changes, width kept).
- Accessibility: use a real button or link element. Labels say the action ("Request certificate"). One primary per view. A danger button is never the default focus in a confirm dialog.
- Used by: all screens.

### Field (with Input, Textarea, Select)

- Purpose: label, control, hint, and inline error as one unit. A form-level error slot sits above the form's action row.
- Variants: Input (text, email, password, numeric code), Textarea (monospace for keys), Select. Read-only is a variant of Input with `surface-subtle`.
- States: default, hover (stronger border), focus (accent ring), disabled, loading (read-only), error.
- Accessibility: visible label, never placeholder-only. Hint and error linked with `aria-describedby`. Correct `type`, `autocomplete`, and `inputmode`. Errors are announced politely and focus moves to the first invalid field on submit. Optional fields say "(optional)", required fields are not marked with only an asterisk.
- Used by: Login, Register, Roles, MFA, SSH, Profile, Audit filters.

### DataTable

- Purpose: dense lists of records.
- Variants: standard (sortable columns are not offered until the API sorts), static (landing table, no data loading), compact (40px rows).
- States: default, row hover, focus (on row buttons), loading (skeleton rows), empty (`EmptyState`), error (`EmptyState` with retry), load more loading.
- Behavior on mobile: rows become stacked cards with label and value pairs in order of importance.
- Accessibility: a real `table` with `th scope`, a caption or `aria-label`, and on the stacked layout the labels remain available to assistive technology. Pagination announces how many rows were added. Row actions are real buttons.
- Used by: Audit, Users, Activity (later), Landing (static), Roles list (later).

### Dialog and ConfirmDialog

- Purpose: details and confirmations that should not leave the page. `ConfirmDialog` is the same component with a fixed layout: title, one sentence of consequence, a secondary Cancel and a primary or danger confirm.
- Variants: details (audit event), confirm. Max width 480px, 16px margins on mobile.
- States: open, closing, confirm loading. No disabled state.
- Accessibility: `role="dialog"` or `alertdialog` for confirmations, `aria-modal`, named by its title, focus trapped, Escape closes, focus returns to the trigger. Initial focus goes to the least destructive control. Background content is inert. Level 2 elevation and scrim. Transitions are 150 to 200ms opacity and position and are off under `prefers-reduced-motion`.
- Used by: Audit (event details, mobile filters). Confirm dialogs for future destructive actions. No screen designed today performs a destructive action, so `ConfirmDialog` is specified now and built with its second use.

### Toast

- Purpose: the result of an action. Replaces success and error query strings.
- Variants: success, error, neutral.
- States: entering, visible, leaving. Success toasts leave after about 6 seconds. Error toasts stay until dismissed.
- Position: bottom right on desktop and tablet, bottom full width on mobile above the safe area. Level 1 elevation.
- Accessibility: success and neutral use `role="status"` (polite), errors use `role="alert"`. The text carries the meaning, with a leading word for status. A toast never holds the only copy of important information, such as a certificate. Pausing on hover and focus. A dismiss button of 44px on touch.
- Used by: Login, Register, Roles, MFA, SSH, Profile.

### Badge

- Purpose: neutral labels such as roles and audit action names.
- Variants: default (`surface-subtle`, `ink-muted`, 4px radius, 2px 8px padding). Not colored by role or action name.
- States: static. No hover.
- Accessibility: text is the content. Never rely on color.
- Used by: Overview (roles), Users, Audit, Roles ("Not available yet").

### StatusPill

- Purpose: state with a word. Certificate validity, MFA state, status labels on the landing table.
- Variants: success, warning, danger, neutral. Each has a 6px dot, a word, and the `-subtle` background of its status. Radius 4px. It is not pill-shaped despite the name (see section 5).
- States: static.
- Accessibility: the word is the status ("Valid", "Expires in 40 min", "Not enrolled", "Available", "In progress", "Planned"). Dot is `aria-hidden`. Contrast of text on its subtle background meets 4.5:1.
- Used by: Overview, SSH, Landing.

### EmptyState

- Purpose: say what an area is for and give the one action that fills it, or say "Not available yet".
- Variants: with action, without action, "Not available yet" (adds a neutral badge), error (with retry).
- States: static.
- Accessibility: a title in `heading-2` level appropriate to context, a sentence, an optional button. Error variants are announced.
- Used by: Overview (error), Roles (list), Audit, Users, Activity.

### Stepper

- Purpose: show progress through a short ordered flow.
- Variants: horizontal labeled (tablet and desktop), compact (mobile, "Step 2 of 3" and a progress rule).
- States per step: upcoming, current, done (check and the word "Done"), error.
- Accessibility: an ordered list, the current step has `aria-current="step"`, state is stated in text. Focus moves to the step title on change.
- Used by: MFA. A second use is required before it is extended for other flows.

### CodeBlock

- Purpose: monospace values people copy: certificates, keys, secrets, terminal output.
- Variants: single value (with Copy), multi-line (with Copy and Download, wraps, max height with scroll), terminal (landing, no Copy, labeled "Example output").
- States: default, focus, copied (label "Copied" for 2 seconds), copy failed (label "Copy failed" and the text stays selectable).
- Accessibility: the block is focusable only when it scrolls, with a name and `tabindex="0"`. Copy and Download are real buttons with names. The text is real text and selectable. "Copied" is announced politely.
- Used by: MFA, SSH, Landing.

### Skeleton

- Purpose: loading placeholders that match final layout.
- Variants: line, block, table row, panel.
- States: static. No shimmer animation. A subtle fade in and out is the only allowed motion and is off under `prefers-reduced-motion`.
- Accessibility: the container sets `aria-busy="true"`. Skeletons are `aria-hidden`. A visually hidden "Loading" message is present.
- Used by: Overview, Audit, Users, shell content area.

### Component usage matrix

| Component | Landing | Login, Register | Overview | Roles | MFA | SSH | Audit |
| --- | --- | --- | --- | --- | --- | --- | --- |
| AppShell | public | public | console | console | console | console | console |
| Sidebar, NavSection, NavItem | | | yes | yes | yes | yes | yes |
| TopBar | yes | yes | mobile | mobile | mobile | mobile | mobile |
| PageHeader | | | yes | yes | yes | yes | yes |
| Panel | yes | yes | yes | yes | yes | yes | yes |
| Button | yes | yes | yes | yes | yes | yes | yes |
| Field | | yes | | yes | yes | yes | filters |
| DataTable | static | | | later | | | yes |
| Dialog, ConfirmDialog | | | | | | | details |
| Toast | | yes | | yes | yes | yes | |
| Badge | | | yes | yes | | | yes |
| StatusPill | yes | | yes | | | yes | |
| EmptyState | | | error | yes | | | yes |
| Stepper | | | | | yes | | |
| CodeBlock | yes | | | | yes | yes | |
| Skeleton | | | yes | | | | yes |

### Rules for keeping the frontend lean

1. No one-off page styles. A screen is composed from the components above and uses no CSS of its own.
2. Components read semantic tokens only. No hex values, no pixel values outside the spacing scale, and no new colors, sizes, radii, or shadows outside `DESIGN.md`.
3. No component is added until it has two real uses. A second use is a screen that exists in a template, not one that might exist.
4. A variant is added to an existing component before a new component is created.
5. Layout is done with spacing tokens and the grid of the content area, not with spacer elements or fixed heights.
6. Pages carry no copy that belongs to a component. Copy and Download labels, empty-state patterns, and loading words live in the component.
7. Every screen defines its loading, empty, and error states using `Skeleton`, `EmptyState`, `Toast`, and form-level errors. A screen is not finished without them.
8. No third-party hosts for fonts, scripts, images, or analytics. Fonts are self-hosted files.
9. Route code is split per screen. The landing page ships no console code, and the console ships no landing-only code.
10. A new screen that needs a new interaction pattern is first drawn in this file, then built.

## 4. Two-container file structure

Privinux splits into a frontend container and a backend container. The frontend holds all UI. The backend holds all Go server code and serves `/api` only. `pam/` and `nss/` are host modules that run on Linux machines and belong to neither container. `compose.yaml` defines three services: `frontend`, `backend`, and `postgres`.

```
privinux/
  compose.yaml                  Services: frontend, backend, postgres
  README.md
  LICENSE
  DESIGN.md
  PRODUCT.md
  UI_TEMPLATES.md
  docs/
  k8s/                          Deployment manifests. Updated to two workloads.

  frontend/                     All UI. Built to static files.
    Dockerfile                  Build stage produces static files. Runtime stage serves them.
    serve/                      Static server and /api proxy configuration
    public/                     Files copied as-is into the build output
      fonts/                    Self-hosted subset woff2: Source Serif 4, IBM Plex Sans, IBM Plex Mono
      favicon.ico
      icons/
    src/
      components/               The 16 shared components, one folder each
        app-shell/
        navigation/             Sidebar, NavSection, NavItem
        top-bar/
        page-header/
        panel/
        button/
        field/                  Field, Input, Textarea, Select
        data-table/
        dialog/                 Dialog, ConfirmDialog
        toast/
        badge/
        status-pill/
        empty-state/
        stepper/
        code-block/
        skeleton/
      screens/                  One folder per route, composed only from components
        landing/
        login/
        register/
        overview/
        ssh/
        mfa/
        profile/
        activity/
        admin/
          users/
          roles/
          audit/
      styles/
        tokens/                 Color, type, space, radius, elevation: the tokens of DESIGN.md
        base/                   Reset, font-face, focus ring, reduced-motion rules
      lib/                      API client, local and UTC time formatting, key-type check
      routes/                   Route table: path to screen, area, and redirects for old paths

  backend/                      All Go server code. Serves /api only.
    Dockerfile                  Go build stage, then a minimal runtime image
    go.mod                      Module path stays github.com/privinux/privinux
    go.sum
    cmd/                        Entry points
    pkg/
      audit/
      auth/
      db/
      handlers/
      middleware/
      models/
      sshca/

  pam/                          Host module. Runs on Linux machines.
    privinux_pam.c
  nss/                          Host module. Runs on Linux machines.
    privinux_nss.c
```

How the pieces connect:

| Piece | Responsibility |
| --- | --- |
| `frontend` container | Serves the built static files, including the prerendered landing page. Reverse-proxies every request under `/api` to the `backend` container, so the browser talks to one origin. The session cookie stays `httpOnly`, and no CORS configuration is needed. |
| `backend` container | Go service. Serves `/api` only. It has no HTML templates and no static files. It reads configuration from the environment and connects to `postgres`. |
| `postgres` service | The existing database as its own service. |
| `pam/` and `nss/` | Built and installed on Linux hosts. They talk to the backend API over the network. They are not part of either image. |

Boundary rules:

- Nothing in `backend/` imports from `frontend/`, and the reverse is also true. The only contract between them is the `/api` HTTP interface.
- The frontend's `public/fonts` and `styles/tokens` are the only places that define type and color. No other folder contains a hex color.
- When the old UI is removed (phase 6 in `DESIGN.md`), `web/templates`, `web/static`, and the HTML routes in `pkg/web` are deleted. The old paths redirect in the frontend route table.

## 5. Template decisions that `DESIGN.md` does not yet contain

These values were needed to draw the templates and are proposals. They stay within the scale, tokens, and rules of `DESIGN.md`. If they are accepted, `DESIGN.md` should absorb them. If they are not, the templates change.

| Decision | Proposed value |
| --- | --- |
| Landing container max width | 1120px |
| Console content cap at wide widths | 1200px for tables, 560px for forms (already in `DESIGN.md`) |
| Login and register panel width | 400px |
| Panel padding on mobile | 16px |
| Page gutters | 16px mobile, 24px tablet, 32px desktop and wide |
| Landing section padding | 64px desktop, 48px tablet, 32px mobile |
| Audit row height | 40px desktop, 44px minimum on touch |
| QR code size | 192px on a white tile with a 16px quiet zone |
| Certificate "expiring soon" threshold | Less than 1 hour remaining |
| Toast duration | About 6 seconds for success, errors stay until dismissed |
| Toast position | Bottom right on tablet and desktop, bottom full width on mobile |
| Mobile stepper | Compact "Step n of 3" line with a progress rule |
| Landing status label styling | Available in `success`, In progress in `warning`, Planned in `ink-muted` on `surface-subtle` |
| Download file name for certificates | `privinux-cert.pub`, with an instruction to save as `<key name>-cert.pub` |
