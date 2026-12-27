# Granata

Granata is a private web app for looking up, preparing and sharing Counter-Strike 2 grenade lineups: an encyclopedia, not a trainer. Lineups are stored as structured data (map, throw position, target, pitch/yaw, grenade type, throw technique, side) with optional screenshots, shown on an interactive radar map, grouped into sets, marked as favorites and shared via links. Lineups can also be taken from the grenade throws of an uploaded demo (`.dem`). Strats plan phase by phase where the players of a team go and which grenades they throw.

The app is not public: access is invitation-only.

## Stack

- Backend: Go, Postgres
- Frontend: Next.js (App Router), React, shadcn/ui, Tailwind
- Tests: `go test` with Testcontainers (Postgres), Vitest + React Testing Library, Playwright for critical end-to-end paths

The concrete libraries (HTTP layer, query tooling, migrations, OpenAPI tooling) are fixed in the first ADR under `docs/adr/`. Until it exists, do not pick tools on your own: propose them.

## Rules (not negotiable)

1. **Language:** The project language is English. Code, identifiers, comments, docs, ADRs, commit messages and PR texts are English, and languages are never mixed inside the repo. The only exception is the Vikunja tickets, which are German.
2. **shadcn only:** All UI is built with shadcn components and Tailwind. No second UI library. If shadcn lacks a component, compose it from shadcn primitives and flag it instead of adding a library. Anything that needs an exception (e.g. the interactive map) is decided in an ADR.
3. **Coverage:** 100% line and branch coverage in backend and frontend, enforced by a CI gate. Exclusions only through the documented exclusion list, and every new exclusion needs a justification in the PR.
4. **Framework fidelity:** Follow the conventions of the chosen frameworks as strictly as possible (Next.js App Router, Go standard library). New dependencies require an ADR entry.
5. **CI must be green:** Lint, format, typecheck and tests pass before merging.

## Workflow

- Work is tracked in Vikunja, project 9 ("GRANATA"). Tickets carry the acceptance criteria and the Definition of Done that mirrors the rules above.
- `main` is protected (see `.github/rulesets/main.json`): changes go through pull requests, no force pushes, linear history.
- Write tests together with the code. A change without tests that keep coverage at 100% is not done.

## Commands

Prerequisites: Go, Node (see `frontend/.nvmrc`), pnpm, Docker.

```sh
cp .env.example .env                  # once, then set POSTGRES_PASSWORD and S3_SECRET_KEY (e.g. openssl rand -hex 16)
docker compose up -d --build --wait   # Postgres, S3 (screenshots), backend (:8080), frontend (:3000)
docker compose exec -T backend server invite   # prints an invitation code (the first account needs one)
docker compose exec -T backend server admin <name>   # makes an existing account an admin
docker compose down -v                # stop and remove volumes
```

API contract: `api/openapi.yaml` is the source of truth. Change it first, then regenerate (`go generate ./...` in `backend/`, `pnpm generate:api` in `frontend/`) and commit the generated files. CI fails when they are out of date.

Backend (`backend/`; the tests start Postgres and VersityGW through Testcontainers and need Docker):

```sh
go generate ./...
go test -race -covermode=atomic -coverpkg=./... -coverprofile=cover.out ./...
go vet ./... && gofmt -l .
```

Frontend (`frontend/`):

```sh
pnpm install
pnpm lint && pnpm format:check && pnpm typecheck
pnpm test:coverage     # Vitest with the 100% thresholds
pnpm test:e2e          # Playwright, needs the stack from `docker compose up`
```

The backend coverage gate (statement coverage minus `coverage-exclusions.yml`) is applied in `.github/workflows/ci.yml`.
