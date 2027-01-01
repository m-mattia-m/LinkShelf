# Contributing

1. Fork the repository and clone your fork:
   ```bash
   git clone https://github.com/<your-username>/LinkShelf
   ```
2. Create a branch prefixed with `feat/`, `fix/`, `chore/`, `docs/`, `refactor/`, `style/` or `test/`. CI only runs on
   these prefixes, so other branch names never get the required checks:
   ```bash
   git checkout -b feat/my-feature
   ```
3. Make your changes, and add or update tests.
4. Commit with a [Conventional Commit](https://www.conventionalcommits.org) message (see [Releases](#releases)):
   ```bash
   git commit -m "feat: add feature X"
   ```
5. Push the branch to your fork and open a pull request against `main`.

## License

By contributing, you agree that your contributions are licensed under the Apache License 2.0, which allows them to be
included in LinkShelf under the AGPL-3.0. See [LICENSING.md](LICENSING.md#contributions).

## Releases

Versions and release notes are generated automatically by [semantic-release](https://semantic-release.org) from the
commit messages on `main`. The repository squash-merges, so **the pull request title is the commit message** and must be
a Conventional Commit (checked by the `pr-title` workflow):

| PR title                                                           | Release                                                    |
|--------------------------------------------------------------------|------------------------------------------------------------|
| `fix: ...`, `perf: ...`, `fix(deps): ...`                          | patch (`0.1.0` → `0.1.1`)                                  |
| `feat: ...`                                                        | minor (`0.1.1` → `0.2.0`)                                  |
| `feat!: ...` or a `BREAKING CHANGE:` footer                        | minor while the version is below `1.0.0`, major afterwards |
| `docs:`, `chore:`, `ci:`, `test:`, `refactor:`, `style:`, `build:` | no release                                                 |

A release is cut when a non-Dependabot commit lands on `main`, every Tuesday at 06:00 UTC, or on demand via the
*Release* workflow (*Run workflow*). Dependabot's weekly, grouped dependency updates are merged automatically once CI is
green and are collected into the next release. There is no need to create tags or GitHub releases by hand.

## Development Setup

You need Go (version in [backend/go.mod](backend/go.mod)), Node.js 24 or newer and Docker.

### Secrets

The backend refuses to start without a random JWT secret of at least 32 bytes, and there is no default admin. Create a
`.env` in the repository root once (it is git-ignored). The first command generates the secrets, the second passes them
on under the names the backend knows:

```bash
printf 'LINKSHELF_JWT_SECRET=%s\nLINKSHELF_ADMIN_PASSWORD=%s\n' "$(openssl rand -base64 48)" "$(openssl rand -base64 18)" > .env
```

```bash
cat >> .env <<'EOT'
AUTHENTICATION_JWTSECRET="$LINKSHELF_JWT_SECRET"
AUTHENTICATION_BOOTSTRAPADMIN_EMAIL=admin@linkshelf.local
AUTHENTICATION_BOOTSTRAPADMIN_PASSWORD="$LINKSHELF_ADMIN_PASSWORD"
EOT
```

If you already have a `.env`, only run the second command.

`compose.dev.yaml` reads this file and creates the admin `admin@linkshelf.local` with that password on the first start.

### Run from source

Start the dependencies in the repository root (Postgres, MySQL, Mailpit on http://localhost:8025 and Adminer on
http://localhost:8086):

```bash
docker compose up -d
```

Start the backend on http://localhost:8085:

```bash
cd backend
set -a && source .env && set +a && go run ./cmd/app
```

The backend does not read `.env` itself. `set -a` exports every variable that `source` defines, so that `go run` receives
them, and `set +a` turns this off again. Without it the backend fails with `authentication.jwtSecret must be set`. The
variables stay set in that terminal and override the values in the YAML files.

To use your own settings, put them in `backend/config.local.yaml` (git-ignored). It only needs the keys that differ from
[config.default.yaml](backend/config.default.yaml). Then add this line to `.env`:

```bash
CONFIGURATION_FILE_PATH=config.local.yaml
```

Start the frontend on http://localhost:3000, in a second terminal from the repository root:

```bash
cd frontend
npm ci
npm run dev
```

### Run the whole stack in containers

```bash
# DBs and app in detached mode
docker compose -f compose.yaml -f compose.dev.yaml up -d

# build a new image
buildah build . --file ./.container/Containerfile --tag linkshelf --label linkshelf --build-arg IMAGE_NAME=linkshelf --build-arg IMAGE_TAG=linkshelf
```

### Tests

In `backend/`, `make test` runs the unit tests and `make cover-full` mirrors CI, including the tests against real
Postgres and MySQL (needs Docker). CI requires 80% backend coverage and up-to-date generated code (`go generate ./...`).

In `frontend/`, CI runs:

```bash
npm run lint
npm run typecheck
npm run test:coverage
```
