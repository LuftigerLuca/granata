# Radar data

The interactive map shows the radar image of a map layer and places lineups on it. This page explains where the data comes from and how to update it.

## What is stored where

| What | Where | In git |
|---|---|---|
| Parameters per layer: image path, size, origin, scale, altitude range | `backend/internal/db/seed/maps.sql` (applied on every start) | yes |
| The radar images (1024 x 1024 PNG, 54 to 230 KB each) | `frontend/public/radar/` | **no** |
| Which images, from which commit, with which checksum | `frontend/radars.json` | yes |

The images are Valve's property and the source has no license, while this repository is public, so they are not committed. `pnpm fetch:radars` downloads them from the pinned commit, verifies the SHA-256 of every file and leaves files alone that already match. A download is tried up to four times when the server or the connection fails. The frontend Dockerfile runs it at build time for the local image. The published image has no radar images; its container runs the script at every start and keeps them in a volume (see [deployment.md](deployment.md)). The CI keeps the images in the GitHub Actions cache, with the content of `radars.json` as the key, because the source was unavailable for some runs. The proxy keeps `/radar/*` behind the login, so the images are not publicly served either.

## Source

[MurkyYT/cs2-map-icons](https://github.com/MurkyYT/cs2-map-icons) extracts radar images and overview files from the game depot whenever Valve ships an update. It has no license; its README states that the content is property of Valve.

The numbers were cross-checked against the overview files in [markus-wa/demoinfocs-golang](https://github.com/markus-wa/demoinfocs-golang) (`examples/_assets/metadata`, MIT license): `pos_x`, `pos_y`, `scale` and the vertical sections are identical for all eight maps.

## Coordinates

An overview file gives the game coordinate of the upper left corner of the image (`pos_x`, `pos_y`) and the game units per pixel (`scale`), for a 1024 x 1024 image:

```
pixel_x = (x - pos_x) / scale
pixel_y = (pos_y - y) / scale
```

Maps with two levels (Nuke, Train) have a second image. The `verticalsections` of the overview file say which altitude (z) belongs to which image; a position with `altitude_min <= z < altitude_max` is drawn on that layer:

| Map | Layer | Altitude |
|---|---|---|
| Nuke | `default` (upper) | -495 to 10000 |
| Nuke | `lower` | -10000 to -495 |
| Train | `default` (upper) | -50 to 20000 |
| Train | `lower` | -5000 to -50 |

## Updating

1. Pick the new commit of the source repository and download the ten images from it.
2. Put the commit and the new `shasum -a 256` values into `frontend/radars.json`.
3. Compare `pos_x`, `pos_y`, `scale` and the vertical sections of the new `data/radar_info/<map>.txt` files with `maps.sql` and adjust it.
4. `pnpm fetch:radars` in `frontend/` replaces the local images.

## Verified so far, and what is not

- The source is current (last update 17 December 2026), contains all eight maps and the lower layers of Nuke and Train.
- Two independent sources agree on every number.
- **Not verified in the game yet:** that known in-game positions land on the right pixel. This needs a CS2 installation: stand at three recognizable spots of a map, read the position with `getpos` in the console and check that the formula above puts it on the same spot of the image. This is tracked in its own ticket.
