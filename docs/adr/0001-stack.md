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
- The HTTP contract is `api/openapi.yaml` (OpenAPI 3.0.3). `oapi-codegen` is pinned as a Go tool in `backend/go.mod` (`go tool oapi-codegen`), so `go generate ./...` needs no global install. The Go server interface lands in `backend/internal/api/api.gen.go` and the TypeScript types in `frontend/src/lib/api/schema.d.ts` (`pnpm generate:api`). Both are committed, and CI fails when regenerating changes or adds a file.
- Handlers implement the generated strict server interface; they never register routes by hand. Contract tests validate every response against the specification with `kin-openapi` (already a dependency of `oapi-codegen`, now also used directly in tests) and fail when the spec declares an operation the handler does not serve.
- Every error response has the shape `{code, message}` (`Error` schema): `code` is a stable snake_case identifier, `message` is for humans. Unexpected failures and malformed requests answer with the same shape (`internal_error`, `invalid_request`).
- The probes answer with JSON (`{"status": "ok"}`) instead of plain text.
- The generated Go file is a coverage exclusion; the generated TypeScript file is only types and has no runtime code.
- CI runs on `main` are never cancelled; only superseded pull request runs are.
- Queries are written in SQL under `backend/internal/db/queries` and turned into typed Go by `sqlc` (pinned as a Go tool, `sqlc.yaml` in `backend/`, output `internal/db/dbgen`, committed and checked for drift in CI). UUID columns map to `github.com/google/uuid`, which `oapi-codegen` already depends on.
- Passwords are hashed with Argon2id (`golang.org/x/crypto/argon2`, 19 MiB, 2 iterations, 1 lane, 16 byte salt) in the PHC string format. Usernames are 3 to 32 characters of `a-z`, `0-9` and `_` (case is ignored); passwords are 12 to 128 characters.
- Sessions and invitation codes are 256-bit random secrets. Only their SHA-256 hash is stored, so a database leak does not expose them. Sessions last 30 days, invitations 7 days. The session cookie `granata_session` is `HttpOnly`, `SameSite=Lax`, `Path=/` and `Secure`; `COOKIE_SECURE=false` turns `Secure` off for local HTTP development only (the Compose stack does that).
- CSRF: state changing endpoints only accept JSON, the cookie is `SameSite=Lax` and the API is same-origin behind the Next.js proxy, so no separate CSRF token is used.
- Registration consumes the invitation in the same transaction that creates the user; a taken username or any other failure leaves the invitation usable. A login for an unknown user verifies a dummy hash so that timing does not reveal which usernames exist.
- The first invitation of a fresh installation is created from the command line: `server invite` prints a code (`docker compose exec backend server invite`). Failed logins are limited, see below.
- Frontend auth: the login and registration forms are shadcn `Field`/`Input` components with `react-hook-form` and `zod` (same rules as the backend; the backend stays the authority) and call the API from the browser through the typed client. `src/proxy.ts` (the Next.js 16 name for middleware) is only an optimistic check: visitors without a session cookie are redirected to `/login`. The authoritative check is `getCurrentUser()` in server components, which forwards the cookie to the backend (`GET /auth/me`) and redirects on 401. It reads cookies, so with `cacheComponents` it always renders inside a `<Suspense>` boundary (the start page is a partial prerender). `/login` is deliberately never redirected by the proxy, so a stale cookie cannot cause a redirect loop.
- The Next.js server needs the backend URL at runtime for those server-side calls (`BACKEND_URL` in the `frontend` service of `compose.yaml`), in addition to the build-time value of the `/api` rewrite.
- End-to-end tests create their first invitation with `docker compose exec backend server invite`, like an operator. Next.js keeps the previous page hidden in the DOM, so e2e tests locate fields by role (hidden elements are excluded) and not by label.
- Maps: `maps` and `map_layers` (migration `00002_maps.sql`). A layer is a level of a map (Nuke and Train have two) and carries the radar image, its size and the conversion from game coordinates to pixels (`radar_origin_x`, `radar_origin_y`, `radar_scale`), plus an optional altitude range. The radar columns are set all together or not at all (a check constraint). The map pool, its layers and their radar data are applied on every start by an idempotent seed (`internal/db/seed/maps.sql`, upserts by slug): editing a value there updates the database, and the seed never deletes a map. The layers are named like the sections of the game's overview files (`default`, `lower`); migration `00003` renamed the first seed's `upper` layer of Nuke accordingly. The pool is Ancient, Anubis, Dust II, Inferno, Mirage, Nuke, Overpass and Train and has to be confirmed against the current active duty pool.
- The map endpoints (`GET /maps`, `GET /maps/{slug}`) require a session like all data endpoints; the maps are not public. `radar`, `altitudeMin` and `altitudeMax` are absent in the JSON while they are not known.
- Radar images belong to Valve and the source repository has no license, while this repository is public. They are therefore not committed: `frontend/radars.json` pins the source commit and the SHA-256 of every image, `pnpm fetch:radars` downloads and verifies them into the git-ignored `frontend/public/radar/`, and the frontend Dockerfile runs it at build time (so the Docker build needs network access). The CI keeps them in the GitHub Actions cache. See `docs/radar-data.md`. The proxy keeps `/radar/*` behind the login.
- `frontend/package.json` is `"type": "module"`, so Node runs the TypeScript scripts (`node scripts/*.ts`, type stripping) and the config files without warnings.
- The fault injection helper (`testutil.SweepDBFaults`) is shared by all services; it fails every database operation of a function in turn.
- Tests inject a failure at every database operation and every random read in turn (fault injection sweep), which is how the error paths of the auth service are covered without mocks of the database.
- Coordinate transformation: `backend/internal/radar` (Go) and `frontend/src/lib/radar/transform.ts` (TypeScript) are small pure modules that convert between game coordinates and radar pixels (`pixel_x = (x - originX) / scale`, `pixel_y = (originY - y) / scale`, so the game's y axis is flipped) and pick the layer for an altitude. A layer contains z when `min <= z < max` (a missing bound is open); the first match wins and no match means the first layer, so every altitude has exactly one layer and a boundary belongs to the upper one. A scale that is not positive and finite is rejected. Both implementations are tested against the same vectors, `testdata/radar/vectors.json` (the forward direction must match exactly, the backward one up to the last bits), plus round-trip property tests: `testing/quick` in Go and a seeded generator in Vitest, because a property testing library would be a new dependency.
- `next build` uses `tsconfig.build.json`, which leaves out the test files (`typescript.tsconfigPath` in `next.config.ts`). The Docker build context is only `frontend/`, and tests such as the one for the transformation read shared files from the repository root. `pnpm typecheck` still checks the tests with `tsconfig.json`.
- Lineup model (migration `00004_lineups.sql`): `lineups` holds the throw position and the target as game coordinates (x, y, z), the view angles `pitch` (-90 to 90) and `yaw` (-180 to 180) in degrees, the grenade type (`smoke`, `flash`, `molotov`, `he`), the side (`t`, `ct`), the technique (`standing`, `walk`, `run`, `jump`, `run_jump`, `crouch`), the throw strength (`left_click`, `right_click`, `both_clicks`), title and description. These are PostgreSQL enum types, so the database rejects any other value. The throw strength goes beyond the original list of fields because two lineups from the same spot often differ only in it. The throw position and the target have a layer each, as a throw can cross levels; a composite foreign key (`map_id`, layer) ties both layers to the map of the lineup. Coordinates must be finite numbers within +-100000 (a check, because `double precision` accepts NaN and infinity). Deleting a user deletes their lineups, a map or layer that a lineup uses cannot be deleted.
- Tags are one shared vocabulary (`tags`, names of up to 32 lowercase characters) joined to lineups through `lineup_tags`, which makes it a real many-to-many relation: renaming a tag, listing tags and filtering by a tag need no string handling. Media (`lineup_media`) are ordered per lineup (`position`) and point to the file by `storage_path`; the upload and its normalization come with the media ticket.
- Map component: `RadarMap` (`frontend/src/components/radar-map`) is plain SVG with pointer events, no map library, as decided above. The shown part of the 1024 x 1024 image is a square window (the SVG `viewBox`); zoom (1 to 8) and pan only change it, and the pure functions for that live in `src/lib/radar/view.ts`. Mouse wheel (a non-passive native listener, so the page does not scroll as well), pinch with two pointers, drag, buttons and the keyboard (`+ - 0` and arrow keys) are supported; `touch-action: none` hands the gestures on the map to the component. A pointer is only captured once it has moved a few pixels, so a plain click still reaches a marker, and the click that ends a drag is ignored. The layer switch is the shadcn `Tabs`, the zoom buttons the shadcn `Button`. Positions are game coordinates; the component converts them with the transformation of the shown layer and reports clicks as game coordinates plus the layer slug. A marker can name its layer, otherwise its altitude picks the layer, otherwise it shows everywhere.
- jsdom has no `PointerEvent` and no pointer capture, so `vitest.setup.ts` adds a small polyfill for the component tests.
- `/maps` lists the pool and `/maps/[slug]` shows a map with the lineups of the visitor (see below). Server components read the maps with the session of the visitor (`authenticatedClient` in `src/lib/auth/session.ts`).
- Lineup API: `POST /lineups`, `GET /lineups`, `GET|PUT|DELETE /lineups/{id}`, all behind the login. A lineup names its map and layers by slug; `PUT` replaces all data including the tags, and a lineup can only be read, changed or deleted by its owner. For anybody else it does not exist: the answer is `404 not_found`, the same as for an unknown id, so nobody can find out which ids exist. Reading by sharing rules (links, sets) is added with the sharing tickets by widening the read queries; the write side stays owner-only.
- The service validates everything the database would refuse and says which rule failed (`400 invalid_input` with a message): title (1 to 120 characters after trimming), description (4000), the four enums, pitch and yaw ranges, coordinates (finite, within +-100000), the map (active, known) and that both layers belong to it, and the tags (normalized to lowercase, deduplicated and sorted, at most 10). Create and update run in one transaction together with their tags, so a lineup never ends up with half of its tags.
- sqlc is configured with `emit_enum_valid_method`, which generates `Valid()` for the database enums; the service uses it to validate enum values.
- The generated wrapper that binds path and cookie parameters has its own error handler. It is set to the same JSON error as the strict handler (`HandlerWithOptions`), otherwise a malformed id would be answered in plain text; the contract test found that.
- The altitude `z` of a lineup position is optional (migration `00005_optional_altitude.sql`, absent in the JSON): a position picked on the radar has only x, y and a layer, and a made-up altitude would later look like real data. The layer, which is stored separately, says which level the position is on.
- Lineup form: `LineupForm` (`frontend/src/components/lineups`) creates (`/maps/[slug]/lineups/new`) and edits (`/lineups/[id]/edit`) a lineup. The map of a lineup is fixed by the page. The form holds text; the `zod` schema in `src/lib/lineups/schema.ts` checks the same rules as the backend and turns it into the API input. Positions are set with a click, by dragging the marker or by typing the coordinates, which is also the way without a mouse. A new spot clears the altitude, because it belonged to the old one. Selects are the shadcn `NativeSelect`, which works with `register` and uses the system picker on phones.
- `RadarMap` makes its markers draggable when `onMarkerMove` is given. A drag that starts on a marker moves it instead of the map; a second finger turns it into a pinch.
- Next.js keeps left pages alive (`<Activity>`), so forms use `useId` for their ids, and the form for a new lineup is reset after it was saved.
- Screenshots (new dependencies): `github.com/HugoSmits86/nativewebp` (MIT) encodes WebP and `golang.org/x/image` scales and reads WebP. nativewebp is pure Go, so the build stays without cgo and the image without extra tools. The price is that it only encodes losslessly, which makes larger files than a lossy encoder. Alternatives were `cwebp` from libwebp (small files, but an external tool in the image, in CI and on every developer machine), `deepteams/webp` (pure Go and lossy, but little used and without a license that GitHub recognizes) and `gen2brain/webp` (archived).
- Every screenshot is stored as WebP with 1920 x 1080 pixels (`backend/internal/imaging`). The whole image stays visible: it is scaled to fit and gets black bars when it is not 16:9, because a crop could cut off the aiming point or the HUD. PNG, JPEG and WebP are accepted, detected from the data; at most 10 MB per file and 40 megapixels (checked before decoding, against decompression bombs). Metadata such as EXIF is dropped, including the rotation flag of phone photos. Images are normalized one at a time to bound the memory.
- The files live in the directory `MEDIA_DIR` (required; the volume `media-data` in Compose), named by a random UUID, and `lineup_media.storage_path` holds the name. All access goes through an `os.Root` (`backend/internal/storage`). A file is written before the commit of its row and deleted after the commit that removes the row, so a row never points to a missing file; the worst case is an unused file, which is logged. Deleting a user in the database leaves the files of their lineups behind; a feature that deletes users has to remove them.
- Media API: `POST /lineups/{id}/media` takes the file itself as the body, `GET|DELETE /lineups/{id}/media/{mediaId}`, all for the owner only, 404 for anybody else. The `Content-Type` has to be `image/*`: unlike a form upload, other origins cannot send that without a CORS preflight, so the CSRF reasoning above still holds. The contract uses the wildcard because `oapi-codegen` generates invalid code for several binary types. A lineup has at most 5 screenshots, checked under a row lock.
- The browser loads screenshots from the API (`next/image` with `unoptimized`), because the image optimizer of Next.js has no session. Screenshots belong to a stored lineup, so creating a lineup leads to its edit page, where they can be added.
- Lineup details: `/lineups/[id]` shows the throw on the map, all data and the screenshots; it is where lists of lineups link to and where saving the form leads. The map starts on the level of the throw position (`initialLayer` of `RadarMap`). The flight path is a straight line between throw position and target: the real trajectory is not known until the demo import delivers one.
- Map view of the lineups: `LineupMap` on `/maps/[slug]` puts a marker at the throw position of every lineup of the visitor. The grenade type decides the shape and the color of a marker (`GrenadeShape`), so the types do not depend on color alone. A click on a marker draws the line to the target and shows a preview with a link to the details; lineups from exactly the same spot, whose markers cover each other, are previewed together. The list of the lineups stays next to the map.
- Filters: `GET /lineups` filters by map, grenade types (any of them), side, tags (all of them) and a text in the title or the description, and returns pages (`limit` up to 200, `offset`) as `items` and `hasMore`, newest first. One SQL query handles every combination, an empty filter matches everything. The text is compared with `strpos` and not `LIKE`, so `%` and `_` are plain characters. `GET /tags` lists the tags of the user's lineups for the choice in the UI.
- The filters of the map page live only in the query of the URL (`type`, `side`, `tag`, `q`; `src/lib/lineups/filters.ts`), so a filtered view can be reloaded and shared. The server component reads them; values that do not meet the rules are ignored, because anybody can edit a URL. The map needs every matching lineup as a marker, so the page reads all pages of the API.
- Sets (migration `00006_lineup_sets.sql`): `lineup_sets` is a named collection, `lineup_set_items` its lineups with a position. A set only holds lineups of its owner, at most 100, and can only be read and changed by the owner; for anybody else it does not exist (404), like a lineup. The set logic lives in the `lineups` package, because a set returns complete lineups.
- Set API: `GET|POST /sets`, `GET|PUT|DELETE /sets/{id}`. Adding (`PUT /sets/{id}/lineups/{lineupId}`), removing (`DELETE`) and sorting (`PUT /sets/{id}/lineups` with all ids) are separate operations, so that adding a lineup cannot undo a change made in another tab. An order that does not name exactly the lineups of the set is refused. Changes run under a row lock of the set; the unique constraint on the position is deferrable, so one statement can swap positions.
- Set pages: `/sets` lists the sets and creates new ones, `/sets/[id]` shows the lineups with buttons to sort, remove and add, `/sets/[id]/edit` changes or deletes the set. Sorting uses buttons and not drag and drop, which needs no library and works with the keyboard. The confirmation of a deletion is the shadcn `AlertDialog`.
- Sharing by link (migration `00007_share_links.sql`): a lineup and a set each have an optional `share_token`; without one they are private. The token is `crypto/rand.Text()` (at least 128 random bits). It is stored in plain text, unlike session tokens and invitation codes, because the owner has to be able to copy the link again and it opens nothing that the same database does not already hold. Sharing twice keeps the token, revoking clears it, and sharing after that creates a new one, so an old link never works again. A link does not expire.
- Share API: `GET|PUT|DELETE /lineups/{id}/share` and `/sets/{id}/share` for the owner, `GET /shared/lineups/{token}` and `/shared/sets/{token}` with `/media/{mediaId}` below them for every logged-in user who has the token. The endpoints of the owner stay owner-only, instead of widening their queries as planned above, so a mistake in the sharing rules cannot open the write side. A shared set covers the lineups that are in it at the time of reading; the tokens of its lineups are never part of an answer. Shared images are sent with `no-store`, so that they do not outlive the link.
- Shared pages: `/shared/lineups/[token]`, `/shared/sets/[token]` and `/shared/sets/[token]/lineups/[lineupId]` are read-only. Visitors without a session come back to the shared page after the login (`next` in the query of `/login`, `src/lib/auth/return-path.ts`); only paths of shared pages are accepted there, so the login cannot be used to redirect to another site.
- Copies (migration `00008_copies.sql`): `POST /shared/lineups/{token}/copy` and `/shared/sets/{token}/copy` put a copy into the library of the user. A copy is independent: it has its own data, tags and image files, is private, and stays when the source is changed, revoked or deleted. Image files are copied and not shared between lineups, because one owner per file keeps deleting simple; the cost is disk space.
- `copied_from_id` and `copied_from_owner` keep the direct source of a copy and the username at that time. They are deliberately no foreign keys, since a copy outlives its source. A unique constraint on the owner and `copied_from_id` allows one copy per user, and copying again (`200` instead of `201`) answers with the existing one; the owner gets the original. Copying a set uses the lineups that the user already copied, even if they changed them, and later changes of the source do not reach a copy. Copies of one user run one after another under a lock of the user row.
- Learning progress (migration `00009_lineup_progress.sql`): `lineup_progress` holds the status (`new`, `learning`, `known`) and the favorite flag for each user and lineup. A missing row means `new` and no favorite, so creating or copying a lineup needs no extra write. It is a table of its own and not two columns of the lineup, because progress belongs to a user, and shared sets of teams (planned) have several users for one lineup.
- Progress API: a lineup carries the `progress` of its owner, `PATCH /lineups/{id}/progress` changes only the values it names, so two tabs cannot undo each other. Only the owner has progress for now; whoever gets a lineup by link copies it first, and the copy starts as `new`. Shared content never contains the progress of its owner. The status is set by hand; the spaced repetition builds on this table.
- Spaced repetition: SM-2, as the pure function `srs.Review` in `backend/internal/srs`. It is small, well known and needs no history of reviews to be tuned with, unlike FSRS. The state (`repetitions`, `interval_days`, `ease`, `due_on`) is part of `lineup_progress` (migration `00010_review_schedule.sql`). People choose between four grades, which map to the SM-2 qualities: `again` (1), `hard` (3), `good` (4) and `easy` (5). Two additions to SM-2: an interval is at most 365 days, and a passed review before the due day changes nothing, so repeating a lineup several times in one session does not push it away. Days are those of UTC for every user.
- Reviews and the status: `POST /lineups/{id}/reviews` stores a grade. `again` sets the status to `learning`, an interval of 21 days or more to `known`; a passed review never takes `known` away. The status set by hand keeps the plan, except `new`, which clears it. `GET /reviews/due` returns the lineups whose day has come and those with the status `learning` that were never reviewed. A `new` lineup is not due, so the user decides what to learn.
- Practice (`/practice`): `PracticeSession` (`frontend/src/components/practice`) goes through up to 20 due lineups. A card shows the title, the grenade, the side and the target on the radar; the solution is `LineupDetails`, the same as on the page of a lineup. Every grade is stored at once, so a session that is left early loses nothing, and the next visit goes on with what is still due. Lineups on maps that are not active are not due, because the frontend has no radar for them.
- Map quiz (`/quiz`): `QuizRound` (`frontend/src/components/quiz`) asks for the throw position of up to 10 random lineups. The rating is the pure function `rateGuess` in `src/lib/quiz/score.ts`: up to 150 game units (3.8 m, about a fingertip on a phone) is spot on, up to 400 (10 m) is close, anything else and every other level is a miss. It runs in the browser, because the visitor may read the solution anyway. The round counts for the learning status only when the visitor asks for it at the end; it then goes through `POST /lineups/{id}/reviews` as `good`, `hard` or `again`, never `easy`, because the quiz does not ask for the technique.
- Progress overview (`/progress`): `GET /progress` counts the lineups of the user by map, grenade type and status in one query (`SummarizeProgress`), with the same rule for due lineups as `GET /reviews/due`; a test compares the two. The frontend adds the rows up for the maps and the whole library. The tables are the shadcn `table` component.
- Rate limiting (`backend/internal/auth/attempts.go`, only the standard library): within 15 minutes a client has 5 failed logins for one username, 50 for all usernames together and 30 wrong invitation codes. Then the answer is `429` with `Retry-After` until 15 minutes after the last allowed attempt, for the right password too. There is deliberately no limit for a username over all clients, because anybody could lock a user out with it; the price is that an attacker with many addresses gets 5 attempts from each, which passwords of at least 12 characters have to withstand. A successful login clears the failures of the username for this client, but not those of the client.
- The attempts are in Postgres (`auth_attempts`, migration `00011_auth_attempts.sql`) and not in memory: they survive a restart, hold for several instances and add no dependency. The limit for a username is strict: the login is counted in one statement before the password is checked, so parallel requests cannot pass it. The limits for a client are only read before and written after a failure, because everybody behind an address shares that row: writing it for every login made parallel registrations wait for each other for seconds on a busy disk. Parallel requests can pass these two limits by as many as run at the same time. The key is a hash, so neither addresses nor usernames are stored. Expired rows are removed with every login.
- The client address: Next.js passes `X-Forwarded-For` to the backend as the visitor sent it and does not add the real address (measured with version 16), so the header can only be trusted behind a reverse proxy that appends to it. HTTPS needs such a proxy anyway. `TRUSTED_PROXIES` is the number of these proxies, and the backend takes the entry that many places from the end; everything before it may be forged. The default is 0: the header is ignored and all visitors share the limits of the address of the frontend. The backend must not be reachable past the proxy, so the Compose file publishes its port only on the local computer. IPv6 clients are counted by their /64 network.

## Open points

- Background job mechanism for demo import: decided in the demo import ticket.
