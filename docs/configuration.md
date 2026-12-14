# CONFIGURATION

## Requirements

- Docker with the Compose (`docker compose`) and buildx (`docker buildx`) plugins
- The user running the app has to be able to run `docker` commands

### Docker login

Run `docker login` as the user that runs the app:

- **Private registries:** required, otherwise the app can't check or pull your images.
- **Docker Hub:** optional. Checks don't count against Docker Hub's [pull rate limit](https://docs.docker.com/docker-hub/usage/pulls/), they only read which digest a tag points to. Updates do: `docker compose pull` counts like any other pull. Without a login, the limit is shared by everything that pulls from the same IP address, so log in if other machines or CI jobs pull through it too.

## Where the file goes

The app reads `config.json` and writes its logs to `logs/` in the folder you start it from, not the folder the binary is in. Keep `config.json` in its own folder and start the app from there, the logs end up in `logs/` next to it.

> [!NOTE]
> Choosing where `config.json` and the logs live is planned in [#11](https://github.com/FrancescoCiannavei/Docker-Auto-Patcher/issues/11).

If `config.json` is missing or isn't valid JSON, the app exits on startup.

Restart the app after you change the file. The schedule, the listen address and the dashboard only read it at startup.

## Example

```json
{
    "schedule-minutes": "15",
    "web-listen-address": "127.0.0.1:4000",
    "applications": [
        {
            "name": "Blog",
            "path": "/srv/blog"
        },
        {
            "name": "Shop",
            "path": "/srv/shop",
            "compose-build-arguments": {
                "-f": "compose.production.yaml",
                "--env-file": ".env.production"
            }
        }
    ]
}
```

## Options

| Key | Type | Required | Description |
| --- | --- | --- | --- |
| `schedule-minutes` | string | yes | How often to check for new images, in minutes. A whole number in quotes, e.g. `"15"`. The app won't start if it isn't a positive number. The first check runs as soon as the app starts. |
| `web-listen-address` | string | yes | Address and port the dashboard listens on, e.g. `127.0.0.1:4000` |
| `applications` | array | yes | The Compose projects to keep up to date, see [Applications](#applications) |

> [!WARNING]
> The dashboard has no login, and it shows your app paths and logs. Keep it on `127.0.0.1`, or put it behind a reverse proxy that handles authentication.

### Applications

| Key | Type | Required | Description |
| --- | --- | --- | --- |
| `name` | string | yes | Shown in the dashboard. Keep it unique, the API looks apps up by name. |
| `path` | string | yes | Absolute path to the folder with the app's compose file. Every `docker compose` command runs from here. |
| `compose-build-arguments` | object | no | Extra flags for `docker compose`, as `"flag": "value"` pairs, see [compose-build-arguments](#compose-build-arguments) |

### compose-build-arguments

Use it when an app doesn't run with a plain `docker compose up`, e.g. it uses a different compose file or env file. The flags are added to every `docker compose` command the app runs (`ps`, `config`, `pull` and `up`), before the subcommand, so only use flags that belong to `docker compose` itself, like `-f`, `--env-file` or `-p`.

For the `Shop` app in the example, an update runs:

```bash
docker compose -f compose.production.yaml --env-file .env.production pull
docker compose -f compose.production.yaml --env-file .env.production up -d
```

Each flag can only be set once, since it's a JSON object, so you can't pass two `-f` files. Only flags that take a value are supported.

## Image tags

The app pulls whatever the tags in your compose files point to, so the tag decides which updates you get. Pin the major and minor version and leave the patch out:

```yaml
services:
  app:
    image: php:8.5-cli-alpine
```

| Tag | What you get |
| --- | --- |
| `php:8.5-cli-alpine` | Every 8.5 patch, this is what you want |
| `php:8.5.12-cli-alpine` | Only rebuilds of 8.5.12, never 8.5.13 |
| `php:8-cli-alpine` | New minor versions too, which can break your app |
| `php:latest` | New major versions too, which can break your app |

Services without an `image:` (only `build:`) are skipped. See [How it works](how-it-works.md) for how new images are detected.

## Run it

Every release will come with a prebuilt binary, so you won't need to build the app yourself. Download it, then start it from the folder that holds `config.json`:

```bash
./docker-auto-patcher
```

It checks every app right away, then again every `schedule-minutes`. The dashboard is at the `web-listen-address`, e.g. <http://127.0.0.1:4000>.

Until the first release is out, build it from source with `make build` (needs Go), the binary ends up in `bin/`.
