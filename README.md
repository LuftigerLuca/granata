# Granata

Granata is a web app for looking up, preparing and sharing Counter-Strike 2 grenade lineups.

## The idea

Good teams use dozens of lineups per map, and nobody has all of them in mind. Videos and screenshots from friends, coaches and YouTube get lost, and in the minutes before a match there is no time to search for them.

Granata is an encyclopedia for lineups and a place to prepare for a match:

1. **Collect:** Lineups are stored as structured data instead of loose screenshots, so they can be found, filtered and shown on a map.
2. **Prepare:** The lineups for a plan are grouped into sets, so they are at hand when they are needed, and strats show who uses them when.

The app is private for now: access is invitation-only.

## Planned features

### Lineup library
- Lineups with map, throw position, target, pitch/yaw, grenade type (smoke, flash, molotov, HE), throw technique (e.g. jump throw, run throw) and side (T/CT)
- Tags, description and an optional screenshot, normalized to one format
- Interactive radar map with throw and target markers and the flight path
- Filters by grenade type, side, tags, favorites and free text
- A star for your favorites

### Sets and sharing
- Sets group lineups of one map, e.g. "Mirage A execute, T side"
- Everybody with an account can read all sets and lineups; only the owner can change them
- Share a set or lineup with a link, revoke it at any time
- Copy shared lineups into your own library

### Strats
- Plan phase by phase who goes where, throws which grenade and expects which enemy, on the radar map of one side
- Use stored lineups or place a grenade freely
- Everybody with an account can read all strats and copy them; only the owner can change them
- Present a strat live: the others follow the phases and draw along if the owner allows it
- Play a strat: the players run their paths and throw their grenades, phase by phase
- Print a strat with all its phases, or download a phase as an image, e.g. for Discord

### Start page
- Shows the lineups, sets and strats that others have added since your last visit

### Demo import
- Upload a CS2 demo (`.dem`) and pick grenade throws from it
- Position, angles, trajectory and landing point are extracted, so lineups need no manual input
- See which throws are already in the library and whether they landed on target
- Make a strat from a round: one side with its paths, throws and the bomb, divided into phases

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
