# DEV

## Start the test containers

If you need to start the containers you can run

```bash
go run ./cmd/dev up
```

If you don't need them anymore you can run

```bash
go run ./cmd/dev down
```

## Downgrade to a older patch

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
