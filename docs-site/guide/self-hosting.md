# Self-Hosting

::: warning Work in progress
This guide is being written. For the full, up-to-date deployment reference see
the [DEPLOY-GUIDE.md](https://github.com/sgiraz/homelog/blob/main/DEPLOY-GUIDE.md)
in the repository.
:::

HomeLog ships as a **single Docker container**: the Go binary serves the API and
the embedded frontend, backed by SQLite. No separate database or web server to
run.

## Quick start with Docker

```bash
git clone https://github.com/sgiraz/homelog.git && cd homelog
cp .env.example .env

# Set a secure JWT secret (the only required setting):
#   Linux/macOS:  openssl rand -base64 32
# Paste the output into .env as JWT_SECRET=...

docker compose up -d
```

Then open **http://localhost:8080**, register the first account, and start
tracking.

## Using the pre-built image

```bash
mkdir homelog && cd homelog
echo "JWT_SECRET=$(openssl rand -base64 32)" > .env
curl -O https://raw.githubusercontent.com/sgiraz/homelog/main/docker-compose.yml
docker compose up -d
```

Multi-arch images (amd64 / arm64 / arm/v7) are published on
[Docker Hub](https://hub.docker.com/u/sgira), so the same compose file works on a
Raspberry Pi.

## Choosing a version

The compose file runs `sgira/homelog:${HOMELOG_TAG:-latest}`, so by default you
get the current release and nothing to configure. Set `HOMELOG_TAG` in your
`.env` to run something else:

```bash
HOMELOG_TAG=2026.10.13   # pin an exact version
HOMELOG_TAG=rc           # the latest release candidate
```

Then `docker compose pull && docker compose up -d`.

A release candidate is a build we publish ahead of a release so it can be tried
on a real install. It is not announced as an update and your instance will never
offer one. Running one is a choice with a catch worth knowing: the database
schema migrates on startup and does not migrate back, so going from `rc` to
`latest` afterwards may not start. **Back up `./data` before you switch**, and
stay on `latest` unless you intend to help test.

<!-- 2026.10.21 and 2026.10.24 link this old anchor from their startup log -->
<a id="upgrading-from-2026-09-11-or-earlier"></a>

## Upgrading an older database

Some releases change how data is stored, and a database from an earlier release
has to be converted once before the new version can start on it: releases after
2026.09.11 changed bill templates and bill readings, releases after 2026.10.24
separate households from homes. If you skip it, HomeLog refuses to start and its
log points here.

```bash
docker compose stop homelog
cp -a data data-backup-$(date +%Y%m%d)    # back up first

docker compose pull
docker compose run --rm homelog ./upgrade
docker compose up -d
```

`./upgrade` converts the database and exits. It moves each bill template to the
property it serves, turns a bill's estimate into its closing reading, and drops
the old per-service default template. It also separates households from
homes: an account belongs to one household, which owns one or more homes.
Homes lived in by exactly the same people with an account become one
household: members are matched by account, and members without an account by
name, and the balance between two people becomes the sum of their balances.
Rent and mortgage services get their new internal type codes.
Then the new version starts and migrates the rest. Running it twice is
harmless: the second run finds nothing to do.

`./upgrade` stops, changing nothing of this step, when it can't decide by
itself: an account sharing two homes with different people, or a member name
that matches more than one member. The message names them: on the version you
run now, leave each account in one of those homes only, or rename the member,
then run it again.

On an instance older than 2026.09.11, update to 2026.09.11 first
(`HOMELOG_TAG=2026.09.11`), start it once, then follow the steps above.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `JWT_SECRET` | _(required)_ | Secret used to sign auth tokens. |
| `DB_PATH` | `./data/homelog.db` | SQLite database location. |
| `UPLOAD_QUOTA_MB` | `500` | Maximum size of the bill PDFs stored per household, in MB. `0` removes the limit. |
| `EXCHANGE_RATE_URLS` | Frankfurter only | Comma-separated exchange-rate sources, tried in order, each answering in Frankfurter's JSON shape. Every host you add receives the currency pair and the server's IP address. |
| `PORT` | `8080` | Port the server listens on. |
| `GIN_MODE` | `debug` | Set to `release` in production. |
| `TZ` | _(system)_ | Timezone of the container, e.g. `Europe/Rome`. |
| `CORS_ALLOWED_ORIGINS` | _(localhost only)_ | Comma-separated origins allowed to call the API from another site. Rarely needed: the frontend is served by the same binary. |

Bill PDF uploads are also limited to 20 per user per minute.

## Going further

The repository's
[DEPLOY-GUIDE.md](https://github.com/sgiraz/homelog/blob/main/DEPLOY-GUIDE.md)
covers Raspberry Pi setup, remote access with Tailscale, backups, and hardening.
