# ADR 0001: Tech stack, test stack and conventions

- Status: Accepted
- Date: 2026-12-24

## Context

Granata is a private web app (Go backend, Next.js frontend, Postgres). The project rules require strict adherence to the chosen frameworks, shadcn-only UI and 100% test coverage. This ADR fixes the core libraries once, so that later tickets do not have to decide them again.

## Decision

### Repository layout

Monorepo:

```
api/        OpenAPI specification (source of truth for the HTTP contract)
backend/    Go module
frontend/   Next.js app
docs/adr/   Architecture decision records
```

### Backend

| Concern | Choice |
|---|---|
| Language / HTTP | Go, standard library `net/http` with the Go 1.22+ `ServeMux` patterns. No web framework. |
| Database driver | `pgx` v5 |
| Queries | `sqlc` (SQL files are the source, generated type-safe Go code) |
| Migrations | `goose`, SQL migrations embedded with `embed.FS` and applied at startup or via a command |
| Logging | standard library `log/slog` |
| Password hashing | argon2id via `golang.org/x/crypto/argon2` |
| Sessions | Opaque random token stored hashed in Postgres, sent as `HttpOnly`, `Secure`, `SameSite=Lax` cookie |
| API contract | Spec-first OpenAPI **3.0.3** in `api/openapi.yaml`, Go server generated with `oapi-codegen` (std `net/http` strict server). 3.0 is chosen over 3.1 because the generators support it fully. |

### Frontend

| Concern | Choice |
|---|---|
| Framework | Next.js, App Router only (no Pages Router), TypeScript in strict mode |
| UI | shadcn/ui and Tailwind. No other UI library. |
| Forms / validation | `react-hook-form` and `zod`, because the shadcn form component is built on them |
| API client | Generated from the OpenAPI spec with `openapi-typescript` and `openapi-fetch` |
| Package manager | `pnpm` |
| Backend access | The browser talks to the Next.js origin only; `/api/*` is proxied to the Go backend (Next.js `rewrites`), so the session cookie stays same-origin and no CORS is needed |

State management libraries (e.g. TanStack Query) are not part of the baseline. Server Components and plain fetching come first; a library needs its own ADR entry once a real need shows up.

### Interactive map

No map library. The map component is built on SVG and pointer events inside the shadcn/Tailwind setup. This is confirmed or revised in the map component ticket; a library would need an ADR.

### Test stack

| Layer | Tooling |
|---|---|
| Backend | `go test` with the standard `testing` package (table-driven tests, no assertion library) and `testcontainers-go` for real Postgres |
| Frontend unit / component | Vitest, React Testing Library, `@testing-library/user-event`, jsdom |
| End to end | Playwright against the full Docker Compose stack, for the critical user paths |

### Coverage

- Target: 100%, enforced as a CI gate.
- Frontend: Vitest with the V8 provider, thresholds of 100% for lines, statements, functions and **branches**.
- Backend: `go test -coverprofile`. **Go measures statement coverage only, there is no native branch coverage.** The gate is therefore 100% statements. Branch behavior is covered by convention (table-driven tests that exercise every error path). This is a known gap against the "line and branch" wording of the rules.
- Exclusions live in one file, `coverage-exclusions.yml` in the repo root. Each entry has a path pattern and a mandatory reason. Both toolchains read this file, so there is a single list. Candidates: generated code (`sqlc`, `oapi-codegen`), `main` wiring, `frontend/components/ui/**` (shadcn base components), test helpers. Every new entry needs a justification in the pull request.

### Conventions

- Code, docs and commit messages are English.
- Conventional Commits.
- Lint and format: `gofmt` and `go vet` plus `golangci-lint` for Go; ESLint (Next.js config) and Prettier for the frontend.
- New dependencies require a new ADR or an amendment to this one.

## Consequences

- The standard library and few generators keep the Go side small and idiomatic.
- Spec-first OpenAPI keeps backend and frontend types in sync; CI fails on generation drift.
- The same-origin proxy keeps authentication simple and secure, at the cost of one extra hop.
- Statement-only backend coverage is weaker than the frontend gate. If branch coverage turns out to matter, a Go branch coverage tool would need an ADR.

## Amendments

Decisions made while building the repository skeleton:

- `yaml` is a frontend dev dependency so that `vitest.config.ts` can read the shared `coverage-exclusions.yml`.
- `frontend/src/components/ui/**` (shadcn base components) is the first frontend coverage exclusion and `cmd/server/main.go` and `internal/testutil/` the first backend ones, each with a reason in `coverage-exclusions.yml`.
- The shadcn components import `cn` from the `cn` package, which shadcn maintains (`shadcn-ui/cn`) as the replacement for `clsx` plus `tailwind-merge`.
- Node 26 is pinned in `frontend/.nvmrc`. Corepack is not shipped with this Node version, so pnpm is installed explicitly (`npm install --global pnpm@<version from packageManager>`) in the Dockerfile.
- The `/api/*` rewrite target is evaluated at build time in Next.js, so it is the Docker build argument `BACKEND_URL` of the frontend image.
- The Docker Compose file is `compose.yaml` in the repo root. It starts Postgres, the backend and the frontend.
- `golangci-lint` is pinned to v2.16.0 in CI.
- Migrations are `goose` SQL files in `backend/internal/db/migrations`, embedded into the binary and applied at backend startup. goose runs on `database/sql`, so the pgx pool is adapted with `pgx/v5/stdlib`; no other SQL driver is added.
- Test databases: the tests of a Go package share one Postgres container (removed by the testcontainers reaper at process exit), and every test gets its own empty database in it.
- The generation drift checks for the API client are added together with the OpenAPI ticket; `go generate ./...` already runs in CI and is a no-op until then.

## Open points

- Image processing for screenshot normalization (WebP encoding is not in the Go standard library): decided in the media upload ticket.
- Spaced repetition algorithm (proposal: SM-2): decided in the learning ticket.
- Background job mechanism for demo import: decided in the demo import ticket.
