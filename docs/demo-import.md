# Demo import: result of the feasibility test

Can Granata read grenade throws from CS2 demos and offer them as lineups? **Yes.** [demoinfocs-golang](https://github.com/markus-wa/demoinfocs-golang) delivers everything a lineup needs, with two limits: decoys have no counterpart in Granata, and where a player starts a running throw is not a fact in the demo.

Measured on 2026-12-25 with throwaway code that is not part of `main`, on 14 public demos with 3799 throws: [markus-wa/cs-demos-2](https://gitlab.com/markus-wa/cs-demos-2) and [akiver/cs-demos](https://gitlab.com/akiver/cs-demos), from August 2023 to 2026, 22 to 473 MB, from Valve matchmaking, tournaments, third-party platforms and one recorded by a player (POV).

## Which version

**v6**, although it is still a release candidate (`v6.0.0-rc.2`). Both versions read all 14 demos and find the same throws in 13 of them, but the stable v5.3.0 has three faults that matter here:

| Case | v5.3.0 | v6.0.0-rc.2 |
|---|---|---|
| 4 KB of the file overwritten with zeros | **no error**, silently only the 16 throws before the damage | `ErrDecodeFailed` with the frame, and the same 16 throws |
| POV demo | 904 throws, most of them reported several times | 315 throws |
| Empty file | panic when the parser is created | `ErrUnexpectedEndOfDemo` |

The version is pinned. Moving to the final v6.0.0 is a small update, because the API is under final review.

## What a throw contains

| Data | Available | How |
|---|---|---|
| Player, side, round, warmup | yes | thrower and game state |
| Grenade type | yes | smoke, flash, HE, molotov, incendiary, decoy |
| Throw position | yes | position of the player (feet) in the frame of the throw. Do not use `m_vInitialPosition` of the projectile: in the 2023 demos it is more than 1000 units off |
| Pitch and yaw | yes | view angles in the same frame. Yaw is 0 to 360 and has to be converted to -180 to 180, pitch above 180 likewise |
| Strength | yes | `m_flThrowStrength` of the weapon: 1 left click, 0.5 both, 0 right click. A few throws are in between (0.2 to 0.9), take the nearest |
| Jump throw | yes | `m_bJumpThrow` of the weapon (558 throws); 11 more were thrown in the air without it |
| Crouching | yes | `m_flDuckAmount` |
| Standing, walking, running | derived | from the speed, see below |
| Flight path | yes | corner points: the start, every bounce and the end (median 4 to 6 points), not the curve between them |
| Landing point | yes | see below |

**The angles are right.** For players who stood still, the direction of the projectile was compared with the view angles, including the up to 10 degrees the game aims higher. In the 11 demos after the first beta builds the median deviation is at most 0.03 degrees. In the frame before the throw it is hardly larger, five frames earlier it is up to 0.4 degrees: the frame of the throw is the right one.

**Landing point.** Smoke, flash and HE have an event with the position. Molotovs and incendiaries: position of the fire, which starts a median of 10 units from the last point of the path, but 74 or more units away for every tenth. 26 of 886 never made a fire (burst in the air or put out by a smoke): use the last point of the path. The three demos of the first beta build (August 2023) have no events for smoke and HE, the last point of the path works there too.

**Technique.** The horizontal speed right before the throw has a clear peak at 0 and at 225 to 250 units per second, but everything in between occurs as well. Proposal: below 10 is standing, up to 150 is walking, above that is running. The user can correct the suggestion before saving.

**Jump throws need the position before the jump.** At the throw the player is a median of 35 units above the ground, about 10 ticks after leaving it. The last position on the ground is the one to store. The parser has to remember about 64 ticks per player: with 24 frames it was missing for 60 of 569 jump throws.

## Fit with the lineup model

| Field | Fit |
|---|---|
| `map_id` | by the map name of the demo (`de_mirage`). A map Granata does not know ends the import with a clear message |
| `throw_layer_id`, `target_layer_id` | from the altitude with `radar.SelectLayer` |
| `grenade_type` | molotov and incendiary both become `molotov`. **Decoys are skipped** (21 of 3799 throws) |
| `side`, `strength`, positions, `pitch`, `yaw` | direct, units and ranges match |
| `technique` | `standing`, `walk`, `run`, `jump`, `run_jump`, `crouch`; crouching while moving or jumping has no value of its own, movement wins |
| `title` | not in the demo, needs a suggestion such as "Smoke, round 5, player" |

**`lineups` needs no change.** What has to be added:

- A table for the candidates (ticket #28) with the fields above plus player, round, tick and the flight path. Player names of other people are personal data: delete the candidates with the import.
- Optional later: a column for the flight path in `lineups`. The map draws a straight line today; with the corner points it could show the bounces.

**Known limit:** for running throws the demo gives the position of the release, not the spot where the player lined up. The import should say so, so that the user adjusts it.

## Performance and size

- 22 MB take 0.4 s and 473 MB 5.5 s (three demos at once on a computer with 24 threads); the slowest demo is the POV one with 7.3 s for 229 MB. A 268 MB demo takes 4.5 s with two CPU cores and 7.2 s with one.
- The memory does not grow with the file, because the file is read as a stream: 84 to 229 MB for the whole process, 107 MB with two cores. One demo at a time is enough.
- The parser brings 8 more modules and a program of about 9 MB. It is written in Go and builds without cgo, so the Docker image stays as it is.

## Error behaviour

Tested with v6; none of these crashed the program:

| File | Result |
|---|---|
| Random data, gzip, CS:GO demo | `ErrInvalidFileType` at once. CS:GO is named in the message |
| Cut off (a download that broke off) | `ErrUnexpectedEndOfDemo`, all 25 throws up to there are usable |
| Damaged in the middle | `ErrDecodeFailed` with the frame, the throws up to there are usable |
| Empty, or only the beginning | `ErrUnexpectedEndOfDemo`, no throws |

The first 8 bytes (`PBDEMS2` and a zero) are enough for the type check at upload.

## Consequences for the next tickets

- **#27 Upload:** done, see "Upload and processing" below.
- **#28 Parser:** done, see "Parser" below. The advice was: still wrap the parser in `recover` and a timeout, because it reads files from strangers. A damaged file should keep the throws found so far and mark the import as incomplete. Test files: the smallest demo here has 22 MB, too large for the repository, so the logic after the parser should be testable without a demo.
- **#29 Selection:** done, see "From throws to lineups" below. The advice was: a match has 80 to 600 throws, so filters for player, round and type are needed, and warmup throws should be left out.

## Upload and processing

**One large request does not work.** Measured with the real frontend image and a 473 MB demo: Next.js passes on only the first 10 MB of a body and answers 500 after 30 seconds. The limit also applies to `/api`, although `proxy.ts` excludes it. Raising it would make Next.js keep every upload in memory.

A demo is therefore uploaded in parts of 8 MB (`frontend/src/lib/demos/upload.ts`), which also fits the body limits of reverse proxies and lets a failed part be repeated:

1. `POST /demos` announces the name and the size (at most 600 MB, at most 3 unfinished demos per user).
2. `PUT /demos/{id}/parts?offset=` adds the next part. The offset has to be the number of bytes that have arrived, so a part never counts twice. The first part shows whether the file is a CS2 demo.
3. With the last part the demo waits in `demo_imports`, which is also the queue. One worker in the backend takes the oldest one first.
4. The file is deleted when the processing has ended, whatever the result is.

| Status | Meaning |
|---|---|
| `uploading` | parts are missing; deleted after a day without a new one |
| `waiting` | complete, in the queue |
| `running` | being processed. After a restart it waits again, at most 3 times |
| `done` | processed. With the problem `incomplete` or `damaged` when only the throws and rounds before it were found |
| `failed` | neither throws nor a whole round, with the problem `incomplete`, `damaged`, `unknown_map` or `internal` |

The files are in the directory `demos` in `MEDIA_DIR`. At the start, after every upload and once a minute the worker removes files that no unfinished demo needs.

## Parser

`demofile.Parse` (`backend/internal/demofile`) reads the throws, and the worker stores them in `demo_throws` as candidates for lineups. `demofile.go` only connects the library; the rules are pure functions in `throw.go`:

- **Left out:** decoys, throws of the warmup, and grenades that were still in the air when the demo ended.
- **Position:** the one of the throw. For a jump throw the last one on the ground within the second before.
- **Technique:** below 10 units per second `standing` or `crouch`, up to 150 `walk`, above that `run`. A jump throw is `run_jump` from 60 on.
- **Strength:** the last value of the weapon before the throw, rounded to 0, 0.5 or 1. For 532 of 534 throws of players who stood still it fits the speed of the grenade.
- **Target:** where the grenade went off. For a molotov the start of the fire, or the end of the flight when there was none.
- **Layers:** by the altitudes of position and target with `radar.SelectLayer`. The positions stay game coordinates, like those of `lineups`; the map view converts them with the radar transform.

With the 14 demos of the feasibility test it finds 3760 throws: the 3799 from above without 21 decoys, 16 warmup throws and 2 that were in the air at the end.

The test files in `testdata/demos` are the starts of two of these demos, see the README there.

## From throws to lineups

`/demos/{id}` shows the throws (`GET /demos/{id}/throws`) in a list and on the map, with filters for player, round and grenade. The filters work in the browser, because even a long match has only about 600 throws.

The picked throws, at most 50 at a time, become forms that are filled in from the demo. `POST /lineups/batch` creates all of the lineups or, when one is not valid, none. They are ordinary lineups without a link to the demo, so deleting the demo does not touch them. Taking over the same throw twice creates two lineups, but the form says that the lineup is known, see below.

## Known lineups

`GET /demos/{id}/throws` compares every throw with all lineups on the map (`backend/internal/demos/match.go`). A throw repeats a lineup when all of this fits:

| Compared | Rule |
|---|---|
| Grenade and side | the same |
| Throw position | on the same layer and at most **50 units** away, seen from above |
| Direction of view | at most **2 degrees** apart. The angle is the one between the two directions, so 180 and -180 degrees are the same |

When several lineups fit, one with the same technique and strength comes first, then the one with the smallest deviation of position and angle, then an own one, then the oldest. Where the grenade landed does not decide, or a failed throw would be taken for another lineup.

| Status | Meaning |
|---|---|
| Known, on target | landed on the layer of the target and at most **150 units** away from it, seen from above |
| Known, missed | landed farther away or on another layer; the page shows the distance |
| Not in the library | no lineup fits |

- **Always up to date:** the comparison is made for every request and not stored. New, changed and deleted lineups count at once, also for old demos.
- **Private:** the result is only in the answer for the owner of the demo. A lineup does not show that it occurs in a demo.
- **Lineups made by hand:** they follow the same rules. The altitude is not compared, because it can be missing. The angles are required, and nothing says how exact they are, so a lineup with wrong angles is not found. Leaving out the angle for them was rejected: of the pairs of throws with the same position and target, about half have clearly different angles.
- **Throws on the move:** the demo only knows the position of the release, not the start of the lineup, so they are recognized less reliably. That is most throws (2813 of 3603), and the page says so.

**The tolerances were checked** on 2026-12-27 with 11 public demos from [akiver/cs-demos](https://gitlab.com/akiver/cs-demos) (7 of Mirage, 2 of Nuke, 1 each of Ancient and Train) and 3603 throws. There are 2509 pairs of throws that fit each other by the rules above and have the same technique and strength:

- Half of them landed at most 23 units apart, 84 % at most 100 and 87 % at most 150. Beyond that there is no clear gain: 200 units give 90 %. A second group at 300 to 450 units are other throws from the same place.
- With another technique only 55 % of 288 pairs landed within 150 units, so the technique is a good way to choose between lineups.
- The altitude of the throw positions differed by more than 50 units in 1 of 2858 pairs, so the layer is enough.

## Rounds

The parser also follows the players, because the file is deleted after the processing (`backend/internal/demofile/round.go`):

- **Which rounds:** those that the demo has from their start to their end, without the warmup. A demo that is cut off or damaged keeps the rounds before that. A round that was started over, e.g. from a backup, replaces the first try.
- **Times:** start, end of the freeze time and end of the round, the plant and the death of every player, all in ticks (64 per second).
- **Paths:** from the end of the freeze time to the death or the end of the round, eight positions per second with the direction of view.
- **Bomb:** who had it from when to when, and where it was planted.

Every round is a row in `demo_rounds` (migration `00022_demo_rounds.sql`). The players and their paths are one JSON document in it (`backend/internal/demoround`), which names the levels by their slug. `demo_throws.player_id` says which of the players threw, because names are not unique. `demo_imports.rounds` counts the rounds; it is `NULL` for demos from before this, and the page says that they have to be uploaded again.

Like the throws, the rounds are only visible to the owner of the demo (`GET /demos/{id}/rounds` and `GET /demos/{id}/rounds/{number}`) and are deleted with it.

**Simplified paths.** A point is left out when the ones around it tell the same: at every moment the path is at most 16 units (half the width of a player) and 30 degrees away from the recorded track. The points on both sides of a change of the level always stay. Less than half a second on another level does not count, because it is a jump next to the border.

**Storage,** measured on 2026-12-27 with 8 public demos from [akiver/cs-demos](https://gitlab.com/akiver/cs-demos) (67 to 473 MB, 153 rounds on Nuke, Train, Vertigo, Ancient and Mirage), as Postgres stores the column (compressed):

| Tolerance | Points left | Per demo | All 8 demos |
|---|---|---|---|
| 8 units, 15 degrees | 27 % | 68 to 412 KB | 2.1 MB |
| **16 units, 30 degrees** | 17 % | **45 to 273 KB** | 1.4 MB |
| 16 units, any direction | 15 % | 40 to 237 KB | 1.2 MB |

That is about 9 KB per round. With the chosen tolerance no player has more than 55 points in 20 seconds, so a usual phase stays below the 100 points of a path in a strat.

## From rounds to strats

`/demos/{id}/strat` makes a strat of one side of a round. The conversion runs in the browser (`frontend/src/lib/demos/round-strat.ts`), so the preview follows every change at once. `POST /strats` takes the finished plan and checks it like every other one. The strat is an ordinary one without a link to the demo.

- **Phases:** the proposal is one every 20 seconds and a cut at the first full second after the plant; cuts less than 5 seconds from the plant or the end are left out. Very long rounds get longer phases, so that there are at most 20. The owner can move, remove and add cuts.
- **Players:** the slots have no names, because everybody can read a strat. Only the page with the preview says who is who.
- **Paths:** cut at the times of the phases and simplified again to 20 units seen from above. Who stays within 40 units has no path. A path ends with the death, and the note of the player says when. The view is the one at the end of the phase.
- **Throws:** those between the end of the freeze time and the end of the round, without decoys. A throw that is known and landed on target (see [Known lineups](#known-lineups)) is linked to its lineup, and the strat then takes the places of the lineup, which can be up to 50 units (throw) and 150 units (target) from those in the preview. A known throw that missed keeps its own places and has no link.
- **Bomb:** the carrier is the last one who had it in the phase. The planted bomb is in the phase of the plant and all after it, also for the CT side.
- **What does not fit:** a sixth player (somebody was replaced during the round), more than 10 throws of a player in a phase, and paths that need more than 100 points are named on the page.

A strat has no times, so playing it shows the ways but not the pauses.
