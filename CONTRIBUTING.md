# CONTRIBUTING

Thanks for helping out. The project is a work in progress, so things can change quickly.

## Before you start

- **Small fixes** (typos, small bugs): open a pull request directly.
- **Anything bigger:** open an issue first, so the approach is agreed on before you spend time on it.
- **Security issues:** don't open an issue, follow [SECURITY.md](SECURITY.md).

## Set up

Everything you need to run the app, start the test apps and debug is in [Dev](docs/dev.md).

## Branches and commits

Name branches `<type>/<short-description>`, e.g. `fix/compose-timeout` or `docs/web-dashboard`.

Write commit subjects as `<type>: <what changed>`, on one short lowercase line, e.g. `docs: added the logs page`. Add a body only when the subject doesn't explain why. Keep one logical change per commit.

| Type | For |
| --- | --- |
| `feat` | A new feature |
| `fix` | A bug fix |
| `docs` | Documentation only |
| `refactor` | Code changes that don't change behavior |
| `perf` | Performance improvements |
| `test` | Adding or fixing tests |
| `chore` | Everything else: build, CI, cleanup |

## Code

- Format Go code with `gofmt`. The HTML, CSS and JavaScript files use tabs too.
- The app only uses Go's standard library. Open an issue before adding a dependency.
- Comments explain why, not what.
- Don't leave debug output or commented-out code behind.
- In the dashboard, put text from `config.json` or the logs on the page with `textContent`, never `innerHTML`.
- Icons come from [Tabler Icons](https://github.com/tabler/tabler-icons), as SVG files in `internal/web/static/icons/`.

## Tests

Add or update tests for the behavior you change. Before opening a pull request, run:

```bash
make test
CGO_ENABLED=1 go test -race ./...
```

The second command is what CI runs. For changes to the update logic, also try them on the [test apps](docs/dev.md#downgrade-to-an-older-patch).

## Pull requests

- Open it against `main`.
- In the description, write what changed, why, and how you tested it.
- Keep it to one change. Unrelated fixes go in their own pull request.
- Update the [docs](docs/README.md) when you change how something works.
- CI has to pass before it's merged.

## License

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
