# Koel in Go

This is Koel ported to Go on the `go.laravel.com` framework. The frontend is copied from koel-rust at `c29fa9d`, in the same layout, so its changes can be copied over. PHP Koel (koel/koel) is the source of truth for behavior, and the Rust port (koel/koel-rust) is the reference for how each area was ported. Both share one database: the schema dumps in `database/schema/` come from koel-rust, and the migrations in `database/migrations/` keep koel-rust's names, so a database moves between the three without changes.

## Project Layout

- `main.go` — compiles `public/` and `.env.example` into the binary. `bootstrap/` — the application's options: drivers, migrations, schema dumps, morphs, mailers, middleware and commands.
- `resources/assets/` — the Vue frontend, with its conventions in `resources/assets/js/AGENTS.md`. `pnpm run build` writes it to `public/build` and `public/sw.js`, and `services/frontend/` serves it from the binary.
- `config/` — Koel's settings, read from the same environment variables (and with the same defaults) as PHP Koel, and mapped onto the framework's configuration.
- `routes/` — route definitions.
- `http/handlers/` — request handlers, one package per resource. `http/requests/` — typed request inputs. `http/middleware/` — request guards and other middleware.
- `http/subsonicapi/` — reads the parameters of the Subsonic API and writes its answers and errors in XML, JSON and JSONP.
- `resources/` — the JSON shapes handlers return, and the HTML views in `resources/views/`. `resources/opensubsonic/` has the shapes of the Subsonic API.
- `mails/` — mailables, with their views in `resources/views/mails/`.
- `models/` — models, their relationships and their accessors. `enums/` — enums. `values/` — value types stored in JSON columns.
- `repositories/` — queries that read models. Handlers and services read through them.
- `services/` — domain logic, one package per domain (`services/library`, `services/mailers`, …). `services/services.go` builds the settings handlers and services share.
- `policies/` — abilities, as `auth.Ability[models.User]` functions.
- `jobs/`, `events/`, `listeners/` — added with the area that needs them.
- `console/` — console commands.
- `database/migrations/`, `database/factories/`, `database/schema/` — migrations, one factory per model, and the schema dumps.
- `support/` — small helpers with no better home.
- `tests/feature/` — HTTP and command tests. `tests/unit/` — tests of models and other code that needs the application. Pure code is tested next to it, in its own package.

## Commands

- Format: `gofmt -w .` (CI runs `gofmt -l .` and fails on any output)
- Vet: `go vet ./...`
- Lint: `staticcheck ./...` (CI pins the version in `.github/workflows/ci.yml`)
- Complexity: `revive -config revive.toml -set_exit_status ./...` (CI pins the version in `.github/workflows/ci.yml`)
- Layers: `go-arch-lint check` (CI pins the version in `.github/workflows/ci.yml`). `.go-arch-lint.yml` says which layer may import which.
- Vulnerabilities: `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...`, after changing a dependency (CI runs it weekly and on dependency changes)
- Test: `go test ./...` (one test: `go test ./tests/unit -run TestName`)
- Data races: `go test -race ./console ./services/...` (CI runs it). After changing code that runs goroutines, also run `go test -race ./...`, which takes several minutes. On Linux, `-race` needs cgo and a C compiler.
- Tests use in-memory SQLite. To run them on MariaDB or PostgreSQL, as CI does, set `TEST_DB_CONNECTION` (`mariadb`, `pgsql`) and `TEST_DATABASE_URL` to a database the user may create copies of. They never read `DATABASE_URL` from `.env`. Use throwaway databases only.
- Don't use `InsertReturning`, `DeleteReturning`, or `SharedLock` with `SkipLocked` or `NoWait`: MySQL rejects them, and CI doesn't run on MySQL.
- Frontend: `pnpm run typecheck`, `pnpm run check` (fix with `pnpm run check:fix`), `pnpm exec vp test run` (one file: add its path), `pnpm run build`
- Run everything while developing: `pnpm run dev`. It builds `./koel` once after each change and restarts the server and the queue worker from it; when a build fails, they keep running the last one. The page loads the frontend from Vite's dev server while that runs, and from the binary otherwise, so run `pnpm run build` before `go build` or `go run . serve` without Vite. Go tests don't need a frontend build.
- `schema:dump` doesn't work on SQLite, since `sqliteFileURL` in `config/database.go` makes the file look like an in-memory
  database. `sqlite-schema.sql` is wrapped in `BEGIN` and `COMMIT` by hand, so a failed installation leaves no tables: keep
  them when you replace the file.
- Build the release archives: `scripts/build-release.sh`
- Run app commands: `go run . <command>` (e.g. `go run . migrate`, `go run . list`)

## Conventions

- Check the framework's docs first, in the module cache: `$(go env GOMODCACHE)/go.laravel.com@<version>/docs`. Read the docs for the version in `go.mod`, never the ones on GitHub's main branch, and read the framework's source before writing a layer. Use what it offers (`model`, `db`, `factory`, `str`, `crypt`, `mail`, `laraveltest`) rather than hand-rolling it.
- When the framework lacks something, look for a maintained, non-archived Go library before writing your own.
- Never write raw SQL where the query builder or the models can say it, in tests too.
- Port behavior from PHP Koel, and check koel-rust for how it was ported. Keep the same environment variables, defaults, table names, column names, morph names and JSON shapes.
- Don't give `repositories.Viewer` or a model a method that names `model.Builder[...]` in its signature, unless the framework needs it, as it does `SearchIndexed`: every package that sees the type would compile the whole builder (golang/go#56718). Write a function instead, such as `accessibleAlbums(viewer)`, which returns a scope.
- Nullable columns are pointer fields. Models with ULID keys fill them lowercase in a `Creating` hook (`ensureULID`), as PHP Koel stores them.
- Keep handlers thin: parse input, authorize, call a repository or service, and shape the response with a resource.
- Lists the app running Koel changes by name are `support.NamedList`s, each owned by the package that runs it and registered with `app.Services` in `bootstrap/app.go`'s `register`. The app registers a changed copy in its own `Register`, after Koel's. Listeners are the exception: `listeners.All()` feeds `Options.Listeners`.
- Routes that change how a user signs in, the services their account is connected to, or other users go in `accountRoutes` in `routes/api.go`, behind `middleware.SelfOnly`.
- Handlers use the standard resource actions (`Index`, `Show`, `Store`, `Update`, `Destroy`). Use a custom action name only when a resource noun would be forced; the Subsonic API keeps its own names.
- Write idiomatic Go: clear domain names, short functions, shallow packages. No explanatory comments in code or tests; a doc comment on an exported name only where it says something the name does not, and short.
- Tests: one test per branch our code takes, named for the behavior. Don't test the framework, and don't cover the same branch twice.
- Never open a network connection in a test, not even to `127.0.0.1` or a Unix socket: fake it with `httpclienttest`, an in-memory `http.RoundTripper` or `net.Pipe`. Only the test databases are exempt.
- A change to how admins set Koel up goes into `MIGRATE.md`, and an improvement over PHP Koel into `CHANGELOG.md`, in the same commit.
- Commits and PR titles use Conventional Commits. Never mention any hosted service anywhere: code, comments, docs, commits or PRs. The README's and the docs' existing 'Koel in the cloud' promotion is the one exception; don't add others. No AI attribution in commits or PRs.

## Skills

Skills live in `.agents/skills/`.

- `upgrading-laravel-go` — upgrades `go.laravel.com` to a new release and applies its upgrade guide.
