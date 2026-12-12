# DEV

## Requirements

- Go, at the version in `go.mod`
- Docker with the Compose (`docker compose`) and buildx (`docker buildx`) plugins
- To debug: [delve](https://github.com/go-delve/delve) or VS Code with the Go extension, see [Debug](#debug)

## Project layout

```text
main.go             starts the update loop and the web server
cmd/dev/            starts and stops the test apps
internal/config/    reads config.json
internal/docker/    checks the images and updates the apps
internal/logging/   writes and reads the daily log files
internal/web/       dashboard and JSON API, its files are in static/
development/        test apps for the patcher to update
docs/               this documentation
```

The files in `internal/web/static/` are embedded into the binary, so restart the app to see your changes.

## Run the app

Run it from the root of the repository: `config.json` points to the test apps in `development/` with paths relative to the root.

```bash
make run
```

The dashboard is at <http://127.0.0.1:4000>. Start the test containers first, otherwise there's nothing to check.

## Make targets

Run `make` to list them.

| Target | What it does |
| --- | --- |
| `make run` | Runs the app |
| `make debug` | Runs the app with delve |
| `make build` | Builds the binary into `bin/` |
| `make test` | Runs `go vet` and the tests |
| `make dev-up` | Starts the test containers |
| `make dev-down` | Stops the test containers |

## Tests

```bash
make test
```

`make test` only runs the tests in `internal/`. CI runs every package with the race detector, on each push to `main` and on every pull request. Run the same command before opening one:

```bash
CGO_ENABLED=1 go test -race ./...
```

## Start the test containers

If you need to start the containers you can run

```bash
go run ./cmd/dev up
```

If you don't need them anymore you can run

```bash
go run ./cmd/dev down
```

`make dev-up` and `make dev-down` do the same.

## Add a test app

The apps in `development/` only exist to run their images, so keep them a plain hello world: one page that prints `hello world`, with no frameworks, databases or extra features.

1. Create a folder named `<images>-app-<nn>`, e.g. `php-app-02` or `nginx-php-app-02`. Copy the layout of an existing app: a `compose.yaml` plus the files needed to serve `hello world`.
2. Pin the major and minor version of each image, never the patch, e.g. `nginx:1.30-alpine`.
3. Use the next free host port. Ports start at 5080 and go up by one for each app, check the existing `compose.yaml` files.
4. Give the app a fixed subnet whose second octet is the last two digits of its port, e.g. port 5084 uses `10.84.0.0/24`. This keeps `docker compose up` working when Docker's default address pools are used up.
5. Add the app to `config.json`, with its path relative to the root, e.g. `development/php-app-02`.

```yaml
services:
  web:
    image: nginx:1.30-alpine
    ports:
      - "5084:80"

networks:
  default:
    ipam:
      config:
        - subnet: 10.84.0.0/24
```

## Downgrade to an older patch

If you need to work on the image updating feature you can put one of the apps on an old patch without touching its `compose.yaml`: pull an old patch, tag it with the tag the `compose.yaml` uses, and recreate the container.

```bash
cd development/one-of-the-apps
docker pull <image>:<old-patch-tag>
docker tag <image>:<old-patch-tag> <image>:<tag-in-compose-yaml>
docker compose up -d --force-recreate --pull never
docker compose exec <service> <check-the-version>
```

php example:

```bash
cd development/php-app-01
docker pull php:8.5.12-cli-alpine
docker tag php:8.5.12-cli-alpine php:8.5-cli-alpine
docker compose up -d --force-recreate --pull never
docker compose exec app php -v
```

To go back to the latest patch, run this in the app folder (it's what the patcher does once it updates images):

```bash
docker compose pull
docker compose up -d
```

> [!NOTE]
> The tag is local to the whole machine, not to the app. Any other project using the same tag gets the old patch the next time its container is recreated.

## Debug

If you wish to debug this app I preconfigured delve in `.vscode/launch.json`, the configuration is for visual studio code only. If you are using visual studio code add a breakpoint and press f5. Good luck!

There are two configurations: **Debug app** runs the app from the root of the repository, **Debug tests in current package** runs the tests of the file you have open.

Without VS Code, run `make debug` from the root of the repository. Delve builds the app and pauses it before it starts: add breakpoints with `break <file>:<line>`, then type `continue` to run it.
