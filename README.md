# Docker Auto Patcher

> [!WARNING]
> This project is a work in progress. Features may be incomplete, and behavior may change without notice.

Docker Auto Patcher keeps the images of your Docker Compose apps on their latest patch release, so security fixes reach your containers without you having to remember to update them.

When php2shell dropped, the PHP team said people could expect their PHP apps to be hacked within 15 minutes of the exploit being published. A patched image doesn't protect you while it sits in the registry and your containers keep running the old one. Register your Compose projects once and Docker Auto Patcher watches them for you.

Every 15 minutes (customizable in [config.json](./config.json)) it compares the image each container is running with the one published in the registry. When a newer build is out, it pulls it and recreates the container. **If nothing changed, the container is left alone.** A small web dashboard lists the apps it watches and lets you browse its logs.

You need to pin the major and minor verion of the image you want to use, don't pin a patch and the app will only check for patches.

## Documentation

- [Get started](./docs/configuration.md): write your `config.json` and register your apps
- [How it works](./docs/how-it-works.md): how new images are detected and applied
- [Web](./docs/web.md): the dashboard's pages, and why it has no login
- [Logs](./docs/logs.md): where the logs go, how to read them, and common errors
- [Security](./SECURITY.md): what to know before running it, and how to report a vulnerability
- [Development](./docs/dev.md): run the test apps and work on the code
- [Contributing](./CONTRIBUTING.md): branches, commits, tests and pull requests

All the pages are listed in the [docs index](./docs/README.md).
