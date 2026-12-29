---
description: Set up a local Koel development environment with Go and pnpm, run the dev server, and run the tests and checks that CI runs.
---

# Local Development

## Koel

Koel's server is written in Go, and its web app in Vue.js. To work on it, you need:

* [Go](https://go.dev/), the version in `go.mod`
* [Node.js](https://nodejs.org/) and [pnpm](https://pnpm.io/)
* [FFmpeg](./usage/ffmpeg), for the tests and features that transcode

### Running Koel Locally

Clone the repository and install the web app's dependencies:

```bash
git clone https://github.com/koel/koel.git
cd koel
git checkout 11.x
pnpm install
```

Create `.env` and the SQLite database:

```bash
go run . koel:init --no-scheduler
```

Then set `APP_ENV=local` and `APP_DEBUG=true` in `.env`, and start everything:

```bash
pnpm run dev
```

This builds `./koel`, and starts it with a queue worker and Vite. Koel is now at `http://localhost:8000`. When you
change Go code, Koel is built again and restarted. Changes to the web app show up in the browser right away.

To run a command, use `go run . <command>`, such as `go run . koel:scan` or `go run . list`.

::: tip Building the web app
Koel serves the web app from Vite while `pnpm run dev` runs. Without Vite, it serves the built web app it carries, so
run `pnpm run build` before `go build` or `go run . serve`. Go tests don't need it.
:::

### Tests and Checks

These are the checks CI runs. Run them before opening a pull request.

```bash
# Go
gofmt -l .                  # Formatting. Fix with `gofmt -w .`
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go run github.com/mgechev/revive@v1.17.1 -config revive.toml -set_exit_status ./...
go run github.com/fe3dback/go-arch-lint@v1.19.3 check
go test ./...               # One test: go test ./tests/unit -run TestName
go test -race ./console ./services/...

# Web app
pnpm run typecheck
pnpm run check              # Format and lint. Fix with `pnpm run check:fix`
pnpm exec vp test run       # One file: add its path
pnpm run build
```

The Go tests use an in-memory SQLite database. CI also runs them on MariaDB and PostgreSQL. To do that yourself, set
`TEST_DB_CONNECTION` (`mariadb` or `pgsql`) and `TEST_DATABASE_URL` to a throwaway database. The tests never read the
database from `.env`.

After changing a dependency, check it for known vulnerabilities:

```bash
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

### Building a Release

`scripts/build-release.sh` builds the web app and the `koel` binaries for Linux and macOS, on `amd64` and `arm64`, into
`dist/`.

## Koel Docs

You're welcome to contribute to Koel Docs (this documentation) as well! It's built with
[VitePress](https://vitepress.dev/) and kept in the `docs` folder of the same repository. To start it:

```bash
pnpm docs:dev
```

The documentation is now at `http://localhost:5173`. For more on VitePress, see its
[official website](https://vitepress.dev/).
