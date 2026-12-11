# Build & Release Scripts (`bin/` & `Makefile`)

Helper scripts live in `bin/`, and common development/build tasks are defined in the root
[Makefile](../Makefile).

## `bin/` Scripts

- `./bin/release.sh [patch|minor|major|X.Y.Z]` — Creates an annotated semver release tag
  (`vX.Y.Z`, default `minor`) on `main` after verifying the working tree is clean and in sync
  with `origin/main`. Release notes are populated from commit subjects since the previous tag.
  Tags are created locally; push with `git push origin vX.Y.Z`.

> Versions are never hardcoded in source files — the `Makefile` reads the current tag via
> `git describe` and injects `Version`, `Commit`, and `BuildDate` into the binary through
> `-ldflags`.

## Common `Makefile` Targets

| Target | What it does |
|---|---|
| `make build` | Builds the Angular frontend into `resources/frontend_build/dist` and compiles `bin/lumna` with embedded assets |
| `make build-backend` | Compiles `bin/lumna` only (reuses existing built frontend assets) |
| `make version` | Prints the computed version string from `git describe` |
| `make release BUMP=minor` | Runs `./bin/release.sh` (`patch`, `minor`, `major`, or explicit `X.Y.Z`) |
| `make migrate` | Applies pending migrations using `./config/config.yaml` |
| `make run` | Starts the Go server locally with `--email-queue` and `--refresh-tokens-cleaner` |
| `make run_frontend` | Starts the Angular dev server (`yarn --cwd=./frontend start`) |
| `make init` | Runs `make migrate` and seeds a local demo workspace, admin user, project, scope, and default stages |
