# Granata

Granata is a web app for storing, sharing and learning Counter-Strike 2 grenade lineups.

## The idea

Good players know dozens of lineups per map. Learning them is easy; remembering them is not. Videos and screenshots from friends, coaches and YouTube get lost, and watching a lineup once does not make it stick.

Granata solves this in two steps:

1. **Collect:** Lineups are stored as structured data instead of loose screenshots, so they can be found, filtered and shown on a map.
2. **Learn:** Stored lineups are practiced with spaced repetition until they sit.

The app is private for now: access is invitation-only.

## Planned features

### Lineup library
- Lineups with map, throw position, target, pitch/yaw, grenade type (smoke, flash, molotov, HE), throw technique (e.g. jump throw, run throw) and side (T/CT)
- Tags, description and an optional screenshot, normalized to one format
- Interactive radar map with throw and target markers and the flight path
- Filters by grenade type, side, tags and free text

### Sets and sharing
- Sets group lineups, e.g. "Mirage A execute, T side"
- Share a set or lineup with a link, revoke it at any time
- Copy shared lineups into your own library

### Learning
- Learning status per lineup: new, learning, confident
- Flashcard mode driven by spaced repetition
- Map quiz: tap the position you would throw from
- Progress overview per map

### Demo import
- Upload a CS2 demo (`.dem`) and pick grenade throws from it
- Position, angles, trajectory and landing point are extracted, so lineups need no manual input

### Teams
- Teams with roles for reading and editing
- Sets shared with a team, built from the lineups of its members

### Later
- Export from a practice server

## Tech stack

| Part | Technology |
|---|---|
| Backend | Go |
| Database | PostgreSQL |
| Frontend | Next.js (App Router), React, shadcn/ui, Tailwind |
| Tests | `go test` + Testcontainers, Vitest + React Testing Library, Playwright |

The concrete libraries are recorded as ADRs in `docs/adr/`.

## Quality bar

- 100% line and branch coverage in backend and frontend, enforced in CI
- UI built exclusively with shadcn components
- Strict adherence to the conventions of the chosen frameworks

See [CONTRIBUTING.md](CONTRIBUTING.md) for the full rules.

## Status

Early development. The repository skeleton (Go backend, Next.js frontend, Postgres, CI) is in place; the product features are tracked as tickets and not built yet.

## Running it

See [docs/deployment.md](docs/deployment.md) for a server and [CONTRIBUTING.md](CONTRIBUTING.md) for development.

## License

Copyright (C) 2026 Luca Schumacher

Granata is licensed under the [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0-only).

The radar images of the maps are property of Valve Corporation. They are not part of this repository and not covered by its license; they are downloaded when the frontend is built (see [docs/radar-data.md](docs/radar-data.md)). Granata is not affiliated with or endorsed by Valve.
