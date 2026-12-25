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

- **#27 Upload:** allow about 600 MB. The file must go to the disk as a stream, `storage.Dir` writes whole byte slices today. Next.js has a 10 MB limit for bodies that pass through `proxy.ts`; `/api` is excluded from it there, so it should not apply, but an upload of this size through Next.js was **not tested** and has to be the first step. Demos are often downloaded as `.gz`, `.bz2` or `.zst`: accept only `.dem` at first and say so in the message.
- **#28 Parser:** still wrap the parser in `recover` and a timeout, because it reads files from strangers. A damaged file should keep the throws found so far and mark the import as incomplete. Test files: the smallest demo here has 22 MB, too large for the repository, so the logic after the parser should be testable without a demo.
- **#29 Selection:** a match has 80 to 600 throws, so filters for player, round and type are needed, and warmup throws should be left out.
