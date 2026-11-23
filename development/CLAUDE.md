# Development apps

This directory holds small test apps that Docker-Auto-Patcher checks for image updates. Each app exists only to run its images, so keep it a plain hello world: one page that prints `hello world`, with no frameworks, databases or extra features.

## Creating a new app

- Put each app in its own folder named `<images>-app-<nn>`, e.g. `php-app-01`, `nginx-php-app-01`.
- Copy the layout of the existing apps: a `compose.yaml` plus the minimal files needed to serve `hello world`.
- Pin the major and minor version of each image (e.g. `nginx:1.30-alpine`), never the patch, so the patcher can pick up patch releases.
- Register the app in the root `config.json` with its absolute path and every image it uses.

## Ports and subnets

- Host ports start at 5080 and go up by one for each app: 5080, 5081, 5082, etc. Check the existing `compose.yaml` files and use the next free port.
- Each app also needs a fixed subnet whose second octet matches the last two digits of its port: port 5082 uses `10.82.0.0/24`. Docker's default address pools are exhausted on this machine, so leaving the subnet out breaks `docker compose up`.
