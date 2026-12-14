# WEB

The app serves a small dashboard at the `web-listen-address` in `config.json`, e.g. <http://127.0.0.1:4000>. It starts and stops with the app, there's nothing else to run.

The dashboard only shows information: the schedule, the apps and the logs. It can't start a check, change `config.json` or touch your containers.

## No login

> [!WARNING]
> The dashboard has no login and no HTTPS. Anyone who can reach the `web-listen-address` can open it.

The pages only show app names, where `config.json` and the logs folder are, and the logs, but they load their data from a JSON API under `/api/v1`, which has no login either. The API returns each app as it's written in `config.json`, `path` and `compose-build-arguments` included. It also says whether the user running the app is logged in to Docker Hub, without the username or the credentials.

- Keep the address on `127.0.0.1`, like in the [example](configuration.md#example). Only the machine running the app can open it.
- An address without a host, like `:4000`, or `0.0.0.0:4000` listens on every network interface: anyone on your network can open it, and anyone on the internet if the port is open.
- To open it from another machine, use an SSH tunnel, then go to <http://127.0.0.1:4000> on your machine:

```bash
ssh -L 4000:127.0.0.1:4000 user@your-server
```

- To expose it for real, put it behind a reverse proxy that asks for a login and serves HTTPS.

## Pages

| Page | What it shows |
| --- | --- |
| `/` | How often the app checks, the apps in `config.json`, and where `config.json` and the logs folder are |
| `/logs` | The days that have a log file |
| `/logs/YYYY-MM-DD` | That day's log |

### Home

Shows `schedule-minutes` and the name of each app in `config.json`, in the same order. It doesn't show whether an app is up to date or when the last check ran, open the logs to see what failed.

Under **Files** it shows the full path of `config.json` and of the logs folder. Use it to check which files the app reads and writes, they depend on the folder it was started from, see [Where the file goes](configuration.md#where-the-file-goes).

### Logs

Lists the days that have a log file, oldest first. The app only writes to the log when it updates an app or something fails, so a day without a file had no updates and no errors. See [Logs](logs.md) for what gets written and where.

Use **From** and **To** to only show some days. Both take a `YYYY-MM-DD` date, both days are included, and either can be left empty. The filter ends up in the URL, e.g. `/logs?from=2026-12-01&to=2026-12-06`, so you can bookmark it.

A date in any other format shows `Could not load the logs` with status 400.

### A day's log

Shows the log file of that day, one line per entry, with the time in grey and the level in its own color. Lines without a time belong to the message above them: docker's error output often spans several lines.

The page doesn't refresh on its own, reload it to see new lines. A day without a log file shows `Could not load the log` with status 404.

### Docker Hub login

Every page has a bar under the header: green when the user running the app is logged in to Docker Hub, red when not, see [Docker login](configuration.md#docker-login). If the app can't read Docker's `config.json`, the bar is red and shows `Could not check the Docker Hub login` with status 500.

## When it changes

- **Apps and schedule:** the dashboard reads `config.json` once, at startup. Restart the app to see an app you added or removed.
- **Logs:** read from disk every time you open a page, so new lines show up when you reload.
- **Docker Hub login:** checked every time you open a page, so a `docker login` or `docker logout` shows up when you reload.

## If it doesn't load

- **The port is taken:** if another program already listens on the `web-listen-address`, the app exits on startup with `bind: address already in use`. The checks stop too, since they run in the same app. Pick another port.
- **JavaScript is off:** the pages fetch their data with JavaScript, without it they stay on their loading message, e.g. `Loading applications…`.
