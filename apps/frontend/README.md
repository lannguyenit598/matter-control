# MatterControl frontend

**English** | [Tiếng Việt](README.vi.md)

The MatterControl Next.js workbench manages legal matters, work items, evidence and forms. The Next.js server forwards authenticated requests to the Go API.

Architecture: **Hybrid Atomic Design + Feature-Based**.

- **Atomic Design** organizes the shared UI components (the design system).
- **Feature modules** organize business functionality.

---

## Tech stack

| Area      | Libraries                                                                                            | Why                                               |
| --------- | ---------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| Framework | Next.js 16 (App Router, Cache Components), React 19, strict TypeScript                               | Server Components, Server Actions, streaming      |
| Styling   | Tailwind CSS 4, CSS variables (design tokens), `class-variance-authority`, `clsx` + `tailwind-merge` | Centralized tokens, typed variants                |
| Icons     | `lucide-react`                                                                                       | Lightweight, tree-shakable                        |
| Forms     | Native `<form>` + Zod 4                                                                              | One schema for both client and server validation  |
| Data      | Native `fetch` + typed client (`src/lib/api`)                                                        | No extra library; works on both server and client |
| Testing   | Vitest, React Testing Library, Playwright                                                            | Unit/component + E2E                              |
| Quality   | ESLint (next + boundaries), Prettier, Husky + lint-staged, GitHub Actions                            |                                                   |
| Docs UI   | Storybook 10 (`@storybook/nextjs-vite`, a11y addon)                                                  | Build and review components in isolation          |

**Deliberately not used:**

- **A full UI library** (MUI, Ant Design...). Components are written in-house and live in the repo.
- **A headless library for dialogs.** The native `<dialog>` element is used: the browser handles focus trapping, Escape and focus return.
- **TanStack Query.** The demo only needs Server Components + Server Actions. For when to add it, see [docs/api-integration.md](docs/api-integration.md) (section "Client-side fetching").
- **Global state** (Redux/Zustand). There is no real need yet; filter state lives in the URL.
- **ESLint 10 / TypeScript 6+.** The plugins in `eslint-config-next` 16.4 don't support them yet (peer dependencies). The template stays on ESLint 9 and TypeScript 5.9.

## Requirements

- Node.js `^22.23.4`, `^24.22.1` or `>=26.12.1` (security floor: Node October 2026 security releases). The version shared by local and CI is in `.nvmrc` (24.22.1); run `nvm use` or `fnm use` to select it.
- pnpm (version pinned in the `packageManager` field of `package.json`). Install it via Corepack:

```bash
corepack enable   # once per machine; afterwards `pnpm` uses the project's version
```

## Install and run

```bash
pnpm install
cp .env.example .env.local     # optional: demo mode is the default
pnpm dev                       # http://localhost:3000
```

### Environment

| Variable               | Scope  | Default        | Meaning                                                                  |
| ---------------------- | ------ | -------------- | ------------------------------------------------------------------------ |
| `API_MODE`             | server | `demo`         | `demo` = in-memory data, `rest` = call a real backend                    |
| `API_BASE_URL`         | server | (none)         | Required when `API_MODE=rest`                                            |
| `API_TOKEN`            | server | (none)         | Legacy template setting. Product requests use the caller’s access token. |
| `API_TIMEOUT_MS`       | server | `10000`        | Timeout per request                                                      |
| `AUTH_ALLOW_ANONYMOUS` | server | `false`        | Keep false. Anonymous sessions have no product access token.             |
| `NEXT_PUBLIC_APP_NAME` | public | `Atomic Admin` | App name, inlined into the browser bundle                                |

- Env is validated with Zod in `src/lib/env.ts`. `src/instrumentation.ts` runs this check when the server starts: an invalid configuration makes the process exit with code 1 and a clear message.
- Variables prefixed with `NEXT_PUBLIC_` are exposed to the browser. **Never** put secrets in them.

## Scripts

| Command                                   | What it does                                                     |
| ----------------------------------------- | ---------------------------------------------------------------- |
| `pnpm dev`                                | Dev server (Turbopack)                                           |
| `pnpm build` / `pnpm start`               | Production build / run the build                                 |
| `pnpm typecheck`                          | Generate route types + `tsc --noEmit`                            |
| `pnpm lint` / `pnpm lint:fix`             | ESLint (including the layer dependency rules)                    |
| `pnpm format` / `pnpm format:check`       | Prettier (sorts Tailwind classes automatically)                  |
| `pnpm test` / `pnpm test:watch`           | Vitest                                                           |
| `pnpm test:e2e`                           | Playwright (first time: `pnpm exec playwright install chromium`) |
| `pnpm storybook` / `pnpm build-storybook` | Storybook at http://localhost:6006                               |
| `pnpm check`                              | typecheck + lint + format:check + test + agents:check            |
| `pnpm agents:sync` / `pnpm agents:check`  | Generate/validate AI agent config (see `docs/ai/README.md`)      |

A pre-commit hook (Husky + lint-staged) runs ESLint and Prettier on staged files.

## Project structure

| Directory                                               | Responsibility                                            |
| ------------------------------------------------------- | --------------------------------------------------------- |
| [src/app](src/app)                                      | Routes, layouts and Route Handlers                        |
| [src/features](src/features)                            | Matter, requirement, proof, form and Term Sheet workflows |
| [src/components](src/components)                        | Shared UI components                                      |
| [src/lib/mc](src/lib/mc)                                | Server-side API client and error handling                 |
| [src/lib/oidc](src/lib/oidc)                            | Sign-in and server-side session management                |
| [e2e](e2e) · [CI](../../.github/workflows/frontend.yml) | Browser tests and CI checks                               |

## Testing

```bash
pnpm test                 # unit + component (jsdom)
pnpm exec playwright install chromium   # once
pnpm test:e2e             # E2E: demo mode on the development server
```

| Type      | Location                           | What it tests                                                                 |
| --------- | ---------------------------------- | ----------------------------------------------------------------------------- |
| Unit      | `*.test.ts` next to the source     | Schemas, repositories, HTTP client, Server Actions (with a mocked repository) |
| Component | `*.test.tsx` next to the component | Behavior and accessibility: roles, labels, disabled/error states              |
| E2E       | `e2e/*.spec.ts`                    | Workbench navigation, dialog focus, unavailable reads, CSP, prefetch          |

Conventions:

- Query by role and label (`getByRole('button', { name: 'Save' })`), not by CSS class. Tests written this way also check accessibility.
- Async Server Components can't be rendered with RTL. Unit-test their logic (repositories, schemas) and cover the whole page with E2E.
- jsdom doesn't support `<dialog>.showModal()` yet. `src/test/setup.ts` provides a minimal stub; real focus behavior is tested with Playwright.

## AI coding agents

Claude Code, Codex, Antigravity and OpenCode share one set of rules and skills: `AGENTS.md` (entry point), `docs/ai/rules/` (rules), `.agents/skills/` (skills). Usage and maintenance: [docs/ai/README.md](docs/ai/README.md).

## Production

```bash
pnpm build && pnpm start
```

> **Authentication (fail-closed)** The local ZITADEL integration resolves sessions in `src/lib/auth-provider.ts`. REST calls require a live server-side session. See [Authentication](docs/api-integration.md#8-authentication).

- Demo mode keeps data in server memory: it is **lost on restart** and **not shared between instances**. Production must use `API_MODE=rest`.
- Server Action errors are logged on the server. Hook up an error reporter (Sentry, Datadog...) in `src/lib/action-result.ts` and `src/app/(app)/error.tsx`.
