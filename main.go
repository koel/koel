package main

import (
	"context"
	"embed"
	"errors"
	"io/fs"
	"os"
	"slices"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/web"

	"app/bootstrap"
	"app/database/migrations"
	"app/services"
)

// `pnpm run build` writes public/build and public/sw.js. Files that an installation adds to public/, and the one that
// Vite's dev server leaves there, stay out of the binary.
//
//go:embed all:public/build public/css public/img public/browserconfig.xml public/favicon.ico public/sw.js
var public embed.FS

//go:embed .env.example
var exampleEnv []byte

func main() {
	files, err := fs.Sub(public, "public")
	if err != nil {
		panic(err)
	}

	if err := run(bootstrap.Options(services.Files{Public: files, ExampleEnv: exampleEnv})); err != nil {
		exit(err)
	}
}

// run is laravel.Run, which ends the process itself after a failure, with a moment to send the last errors.
func run(options laravel.Options) error {
	if slices.Contains(os.Args[1:], "koel:service:install") {
		// It runs as root, which must not create log files that Koel's own user can't write later.
		if err := os.Setenv("LOG_CHANNEL", "stderr"); err != nil {
			return err
		}
	}

	app, err := laravel.New(options)
	if err != nil {
		return err
	}

	ctx := context.Background()
	if usesMigrations(os.Args[1:]) {
		err = migrations.AddMissingID(app.Context(ctx))
	}
	if err == nil {
		err = app.Run(ctx)
	}
	_ = app.Close()
	services.From(app.Context(ctx)).Errors.Flush()

	return err
}

func usesMigrations(arguments []string) bool {
	return slices.Contains(arguments, "migrate") || slices.Contains(arguments, "migrate:status")
}

func exit(err error) {
	code := 1
	if chosen, ok := errors.AsType[*console.ExitError](err); ok {
		code, err = chosen.Code, chosen.Err
	}

	if err != nil {
		console.New(nil, os.Stdout, os.Stderr).Error(err.Error())
	}

	if panicked, ok := errors.AsType[*web.PanicError](err); ok {
		_, _ = os.Stderr.Write(panicked.Stack)
	}

	os.Exit(code)
}
