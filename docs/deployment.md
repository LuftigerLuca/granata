# Deployment

Granata runs on a server with Docker Compose. The CI publishes the images for every commit on `main` that passes all checks, so nothing is built on the server:

- `ghcr.io/luftigerluca/granata-backend`
- `ghcr.io/luftigerluca/granata-frontend`

The images are for x86-64 (amd64).

## Install

You need Docker with Compose, a domain that points to the server, and the open ports 80 and 443.

```sh
mkdir granata && cd granata
curl -fLO https://raw.githubusercontent.com/LuftigerLuca/granata/main/deploy/docker-compose.yml
curl -fL -o .env https://raw.githubusercontent.com/LuftigerLuca/granata/main/deploy/.env.example
# Set POSTGRES_PASSWORD, S3_SECRET_KEY and DOMAIN in .env, then:
docker compose up -d --wait
docker compose exec -T backend server invite   # prints the code for the first account
```

Register at `https://<your domain>/register`. Then make your account an admin, with the name that you chose:

```sh
docker compose exec -T backend server admin <name>
```

Admins have the link "Admin" on top of every page. There they manage accounts, invitations, demos, maps and tags, and make others admins. The command is only needed for the first one, or when no admin can log in any more. It does not unblock an account and does not change a password.

Granata sends no e-mails. When somebody forgot their password, an admin creates a link under "Admin" and sends it to them. It works once and for 24 hours.

At the first start the frontend downloads the radar images from GitHub and checks them, so it needs access to the internet. They stay in the volume `radar-data`. They are not part of the published image, because they belong to Valve (see [radar-data.md](radar-data.md)).

## With your own reverse proxy

Remove `COMPOSE_PROFILES` and `DOMAIN` from `.env`. Caddy does not start then, and the frontend listens on `127.0.0.1:3000` (change the port with `PORT`). Your proxy has to:

- serve HTTPS, because the session cookie is only sent over HTTPS
- append the address of the visitor to `X-Forwarded-For`, which the limits for failed logins use
- accept request bodies of at least 10 MB, because demos arrive in parts of 8 MB

There has to be exactly one proxy in front. With more, for example a CDN, change `TRUSTED_PROXIES` in `docker-compose.yml` to their number.

## Screenshots

The screenshots are in an S3 bucket. `docker-compose.yml` runs VersityGW for it, which keeps them in the volume `s3-data` and is only reachable for the backend. The backend creates the bucket with the first screenshot. Without the S3 service Granata keeps running, only the screenshots are missing and cannot be added.

To use a bucket of another provider, create it there and set the values `S3_...` in `.env` (see [.env.example](../deploy/.env.example)). Granata does not copy the screenshots from one bucket to the other. The service `s3` still runs, but it is not used.

## Update

```sh
docker compose pull && docker compose up -d --wait
```

The backend migrates the database when it starts. Make a backup first. To stay on one version, set `GRANATA_VERSION` to the full hash of a commit on `main`.

### From a version without S3

Until December 2026 the screenshots were files in the volume `media-data`. The update needs the new `docker-compose.yml`, a secret and one command that copies them:

```sh
curl -fLO https://raw.githubusercontent.com/LuftigerLuca/granata/main/deploy/docker-compose.yml
echo "S3_SECRET_KEY=$(openssl rand -hex 16)" >> .env
docker compose pull && docker compose up -d --wait
docker compose exec -T backend server migrate-media
```

Own changes belong in `docker-compose.override.yml`, because the first command replaces the file. The old screenshots are missing in the app until the last command is done. It prints how many it copied, skipped (already in the bucket) and did not find, and it fails when one is missing or cannot be copied. It can run again at any time.

It leaves the old files where they are. Once all screenshots show up in the app and a backup exists, delete them:

```sh
docker compose exec -T backend find /var/lib/granata/media -maxdepth 1 -name '*.webp' -delete
```

## Backup

```sh
docker compose exec -T db pg_dump -U granata granata > granata.sql
docker compose exec -T s3 tar -C /data -cf - . > screenshots.tar
```

The second command replaces the one for `media.tar` from before: the volume `media-data` only has demos that wait for their processing. With an external bucket, its provider is responsible for the backup.

To bring the screenshots back into an empty installation:

```sh
docker compose exec -T s3 tar -C /data -xf - < screenshots.tar
```

The database and the screenshots are on the same server as the app. Keep the backup somewhere else.

`docker compose down` keeps the data. **`docker compose down -v` deletes it.**
