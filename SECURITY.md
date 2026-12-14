# SECURITY

## Report a vulnerability

Don't open a public issue for it. Report it privately from the repository's Security tab: [Report a vulnerability](https://github.com/FrancescoCiannavei/Docker-Auto-Patcher/security/advisories/new).

Include what you found, how to reproduce it, and the commit or version you tested.

## Supported versions

Security fixes land on the latest `main`.

## Before you run it

Docker Auto Patcher runs Docker commands for you, on a schedule, without asking. That's the point of it, and it's also what you need to secure.

### Docker access is root access

The user running the app has to be able to run `docker`, so it's usually in the `docker` group. Anyone who can use Docker can start a container that mounts the host's filesystem, which makes the `docker` group equivalent to root on that machine.

Run the app as its own user, and don't let other people log in as it.

### Protect config.json and the compose files

On every check, the app may run `docker compose pull` and `docker compose up -d` in each `path` in `config.json`, with the flags in `compose-build-arguments`. Whoever can edit `config.json`, or one of the compose files it points to, can make it start any container on the next check.

Only users you'd trust with root should be able to edit them.

### The dashboard has no login

Anyone who can reach the `web-listen-address` can see your apps, their paths, where `config.json` and the logs are, and your logs. Keep it on `127.0.0.1`, see [No login](docs/web.md#no-login).

### Updates aren't reviewed

The app pulls and starts whatever the tag in your compose file points to in the registry, without checking signatures. If an image's publisher or registry is compromised, the bad image reaches your containers just as fast as a fix would.

- Use official images, or images from publishers you trust.
- Pin the major and minor version, see [Image tags](docs/configuration.md#image-tags).
- Leave out of `config.json` the apps where you'd rather review every update yourself.

### Credentials

The app never asks for or stores registry credentials. It uses the ones `docker login` saved for the user running it. To show whether you're logged in to Docker Hub, it only checks that Docker's `config.json` has an entry for it, it doesn't use the credentials in it.

### What it doesn't patch

Some containers keep running old images even with the app running:

- Images you build yourself `FROM` another image, until you rebuild them
- Services with only `build:` and no `image:`
- Stopped containers

See [What it doesn't do](docs/how-it-works.md#what-it-doesnt-do) and [What gets skipped](docs/how-it-works.md#what-gets-skipped).

A fix also only reaches you after the image's maintainers publish it, plus up to `schedule-minutes` until the next check.
