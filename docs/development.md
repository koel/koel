---
description: Set up a local Koel development environment with Go and pnpm, run the dev server, and run the tests and checks that CI runs.
---

# Local Development

## Koel

Koel is built with Go and Vue.js, and as such, you'll need these to work on it:

* [Go](https://go.dev/), the version in `go.mod`
* [Node.js](https://nodejs.org/) and [pnpm](https://pnpm.io/), to build the client application
* [FFmpeg](./usage/ffmpeg), for the tests and features that transcode

### Running Koel Locally

First, clone the repository and install the client application's dependencies:

```bash
git clone https://github.com/koel/koel.git
cd koel
pnpm install
```

Then create `.env` and the SQLite database:

```bash
go run . koel:init --no-scheduler
```

Set `APP_ENV=local` and `APP_DEBUG=true` in `.env`, and you can now start the development server:

```bash
pnpm run dev
```

This builds `./koel` and starts it with a queue worker and Vite. A development version of Koel should now be available
at `http://localhost:8000` with full HMR support. Every change you make to the client application will be reflected in
the browser immediately, and every change to the Go code rebuilds and restarts Koel for you.

To run a command while developing, use `go run . <command>`, such as `go run . koel:scan` or `go run . list`.

::: tip Building the client application
Koel serves the client application from Vite while `pnpm run dev` runs, and otherwise the build it carries. So
remember to run `pnpm run build` before `go build` or `go run . serve`. Go tests don't need it.
:::

### Testing, Linting, Static Analysis, etc.

CI runs all of these, so it's a good idea to run them yourself before opening a pull request:

```bash
# Go
gofmt -l .                  # Formatting. Fix with `gofmt -w .`
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go run github.com/mgechev/revive@v1.17.1 -config revive.toml -set_exit_status ./...
go run github.com/fe3dback/go-arch-lint@v1.19.3 check
go test ./...               # One test: go test ./tests/unit -run TestName
go test -race ./console ./services/...

# Client application
pnpm run typecheck
pnpm run check              # Format and lint. Fix with `pnpm run check:fix`
pnpm exec vp test run       # One file: add its path
pnpm run build
```

The Go tests use an in-memory SQLite database. If you want to run them on MariaDB or PostgreSQL, as CI does, set
`TEST_DB_CONNECTION` (`mariadb` or `pgsql`) and `TEST_DATABASE_URL` to a throwaway database. The tests never read the
database from `.env`.

If you've changed a dependency, also check for known vulnerabilities:

```bash
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

### Building a Release

`scripts/build-release.sh` builds the client application and the `koel` binaries for Linux and macOS, on `amd64` and `arm64`, into
`dist/`.

## Koel Docs

Of course, you are welcome to contribute to Koel Docs (this documentation) as well!
Koel's documentation is built with [VitePress](https://vitepress.dev/) and stored under the `docs` directory in the same
repository as Koel. To start the VitePress instance, use the following command:

```bash
pnpm docs:dev
```

The documentation should now be available at `http://localhost:5173`.
For more information on how to work with VitePress, check out its [official website](https://vitepress.dev/).
