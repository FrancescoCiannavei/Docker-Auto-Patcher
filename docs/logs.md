# LOGS

The app writes one log file per day, named after the date, e.g. `logs/2026-12-06.log`. Read them from the [dashboard](web.md) or with any text editor.

## Where they go

The files go in `logs/`, in the folder you start the app from, next to `config.json`. See [Where the file goes](configuration.md#where-the-file-goes).

Dates and times use the server's time zone, a new file starts at local midnight.

## What gets written

Only updates and errors go into the log files. Everything else is printed to the terminal:

| Where | What |
| --- | --- |
| `logs/YYYY-MM-DD.log` | Apps that were updated, docker commands that failed with docker's error output, and output the app couldn't parse |
| stdout | The result of each service (`up to date: true`), the services that were skipped, and the output of `docker compose pull` and `up` |
| stderr | Startup errors (missing `config.json`, invalid `schedule-minutes`, port already in use), services still outdated after an update, and errors that couldn't be written to the log file |

## Format

Each line has the time, the level and the message:

```text
[14:30:02] [NOTICE] Shop updated, outdated services: web (nginx:1.30-alpine), app (php:8.5-fpm)
[14:45:01] [ERROR] docker compose ps failed: no configuration file provided: not found
```

The level is one of `TRACE`, `DEBUG`, `INFO`, `NOTICE`, `WARN`, `ERROR` or `FATAL`. The app writes `NOTICE` when it updates an app, and `ERROR` when something fails.

An update line names the app and the services that were outdated. The update pulls and recreates the whole app once, so other services of that app may have been updated too.

When the message has several lines, like docker's error output often does, the lines after the first one have no time or level.

## Common errors

| The message contains | Why | Fix |
| --- | --- | --- |
| `executable file not found in $PATH` | Docker isn't installed, or isn't in the `PATH` of the user running the app | Install Docker, or start the app with a `PATH` that includes it |
| `permission denied` and `docker.sock` | The user running the app isn't allowed to use Docker | Add the user to the `docker` group, read [Security](../SECURITY.md) first |
| `Cannot connect to the Docker daemon` | Docker isn't running | Start Docker |
| `no configuration file provided` | The app's `path` has no `compose.yaml` (or `docker-compose.yml`) | Fix the `path`, or point to the file with `-f` in [compose-build-arguments](configuration.md#compose-build-arguments) |
| `unknown command: docker buildx` or `docker compose` | The buildx or Compose plugin is missing. Older Docker versions say `is not a docker command` | Install the plugin, see [Requirements](configuration.md#requirements) |
| `toomanyrequests` | Docker Hub's pull rate limit, reached by the app's updates or by anything else pulling from the same IP address or account | Run `docker login`, see [Docker login](configuration.md#docker-login) |
| `unauthorized` or `denied` | The user running the app isn't logged in to the registry, or can't access the image | Run `docker login` as that user |
| `failed:` and nothing after it, or output cut halfway | The command ran past its timeout and was stopped | Check your connection and the registry. The timeouts are in [How it works](how-it-works.md#when-something-fails) |

## Delete old logs

The app never deletes or rotates its log files. Delete the old ones by hand, or from a cron job. From the folder with `config.json`, this deletes the files older than 90 days:

```bash
find logs -name '*.log' -mtime +90 -delete
```

The dashboard only lists files named `YYYY-MM-DD.log` right inside `logs/`. To hide old files without deleting them, move them to a subfolder like `logs/archive/`.

## Follow today's log

```bash
tail -f logs/$(date +%F).log
```

At midnight the app starts a new file, run the command again to follow it.
