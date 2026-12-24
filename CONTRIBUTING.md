# Contributing to Granata

Thanks for helping out. The rules below keep the code base consistent. They are not up for negotiation per pull request; if one of them is in your way, open a discussion first.

## Rules

1. **Language:** The project language is English. Code, identifiers, comments, docs, ADRs, commit messages and pull request texts are English. Do not mix languages inside the repo. The only exception is the German Vikunja tickets.
2. **shadcn only:** All UI is built with shadcn components and Tailwind. Do not add a second UI library. If shadcn lacks something, compose it from shadcn primitives. A real exception needs an ADR.
3. **Coverage:** 100% line and branch coverage in backend and frontend. Exclusions are only allowed through the documented exclusion list, and every new exclusion needs a justification in the pull request.
4. **Framework fidelity:** Follow the conventions of the chosen frameworks (Next.js App Router, Go standard library). New dependencies require an ADR.
5. **Green CI:** Lint, format, typecheck and all tests must pass.

## Workflow

1. Pick or create a ticket in Vikunja (project "GRANATA").
2. Branch from `main`. `main` is protected: no direct pushes, no force pushes, linear history.
3. Write the tests together with the code.
4. Open a pull request. Required status checks must be green and review threads resolved before merging.
5. Pull requests are merged with **squash merge** only (merge commits and rebase merges are disabled), and auto-merge is allowed: enable it on the pull request to merge as soon as the required checks are green. Write the pull request title like a Conventional Commit, because it becomes the commit message on `main`.

## Tests

- Backend: `go test`, with Testcontainers for anything touching Postgres
- Frontend: Vitest and React Testing Library for components and logic
- End to end: Playwright for the critical user paths

A change is only done when its tests keep coverage at 100%.

## Commits and pull requests

- Use [Conventional Commits](https://www.conventionalcommits.org/) in English, e.g. `feat: add lineup filters` or `fix: handle empty demo files`.
- Keep commits focused and the pull request description short: what changed and why.
- Link the ticket in the pull request description.

## Decisions and dependencies

Architecture decisions and new dependencies are recorded as ADRs in `docs/adr/`. Adding a library without an ADR entry will not be merged.

## Setup

Prerequisites: Go, Node (version in `frontend/.nvmrc`), pnpm and Docker (Testcontainers and the end-to-end stack need it).

```sh
# whole stack: Postgres, backend on :8080, frontend on :3000
# once: cp .env.example .env and set POSTGRES_PASSWORD (e.g. openssl rand -hex 16)
docker compose up -d --build --wait

# backend
cd backend
go generate ./...   # after changing api/openapi.yaml
go test -race -covermode=atomic -coverpkg=./... -coverprofile=cover.out ./...

# frontend
cd frontend
pnpm install
pnpm generate:api   # after changing api/openapi.yaml
pnpm lint && pnpm format:check && pnpm typecheck
pnpm test:coverage
pnpm test:e2e   # against the running stack
```

Registration needs an invitation code. The first one is created from the command line: `docker compose exec -T backend server invite`. Logged-in users create further codes through the API.

The frontend reaches the backend through the `/api/*` proxy of the Next.js server, e.g. `http://localhost:3000/api/readyz`.
