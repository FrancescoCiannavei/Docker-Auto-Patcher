# HOW IT WORKS

The app runs a check as soon as it starts, then again every `schedule-minutes`. A check goes through the applications in `config.json` one at a time, in the order they're listed.

## A check, step by step

Every command runs from the app's `path`, with its `compose-build-arguments`.

1. **Running containers:** `docker compose ps` lists the app's running containers, and the digest of the image each one was created from.
2. **Wanted images:** `docker compose config` gives the image each service asks for in the compose file, e.g. `nginx:1.30-alpine`.
3. **Registry:** `docker buildx imagetools inspect` asks the registry which digest that tag points to right now. It only reads the image's manifest, it doesn't download the image. Each tag is only asked once per check, even when several apps or services use it, and the check after an update (step 6) reuses that answer. Docker Hub doesn't count these lookups against its pull limit, only the pulls of an update do, see [Docker login](configuration.md#docker-login).
4. **Compare:** if the container's digest matches the registry's, the service is up to date. Most official images are multi-platform: the tag points to a list with one image per platform (`linux/amd64`, `linux/arm64`, ...), and the container runs the one for its platform. A match with the list or any image in it counts as up to date. On Docker's classic image store (`docker info` doesn't show `io.containerd.snapshotter.v1`), the container's digest is one the registry doesn't know. When it doesn't match, the app compares the list digest the image was pulled with instead, read with `docker inspect` and `docker image inspect`. There, a change to any platform of the tag counts as an update: `docker compose pull` downloads nothing new for your platform, and no container is recreated.
5. **Update:** when one or more services are outdated, the app runs `docker compose pull` and `docker compose up -d` once for the whole app. Compose only recreates the containers whose image changed, the others keep running.
6. **Check again:** after an update, the app checks again. If a service is still outdated, it gives up until the next check instead of trying again, so a failing update can't loop forever.

## What gets skipped

- **Stopped containers:** `docker compose ps` only lists running containers, so a stopped service, or an app that's down, isn't checked.
- **Services without an `image:`:** a service with only `build:` is built locally, so there's no registry image to compare it with.

A service with both `build:` and `image:` is checked against the registry like any other. If that image isn't in a registry, the check fails for that app.

## When something fails

If a docker command fails or runs past its timeout, the error is written to that day's log file (`logs/YYYY-MM-DD.log`), which you can read from the dashboard, see [Logs](logs.md). One failing app doesn't stop the others: the check moves on, and the app is tried again on the next check.

Updates are written to the log file too. Checks that find nothing to update are only printed to the terminal.

| Command | Timeout |
| --- | --- |
| `docker compose ps` | 30 seconds |
| `docker compose config` | 30 seconds |
| `docker buildx imagetools inspect` | 30 seconds |
| `docker inspect`, `docker image inspect` | 30 seconds |
| `docker compose pull` | 10 minutes |
| `docker compose up -d` | 5 minutes |

## The dashboard

The dashboard runs at the `web-listen-address`. It only shows information, it can't start a check or change anything. It has no login, see [Web](web.md).

## What it doesn't do

- **Change your tags:** it follows the tag in your compose file, moving to a new minor or major version is up to you. See [Image tags](configuration.md#image-tags).
- **Rebuild your own images:** if you build an image `FROM php:8.5-cli-alpine`, the patches to `php:8.5-cli-alpine` don't reach it until you rebuild it.
- **Roll back:** if a new image breaks your app, the container keeps running it. To go back, pin the previous patch in the compose file until a fix is out.
- **Remove old images:** every update leaves the previous image on disk. Run `docker image prune` from time to time to free the space.
