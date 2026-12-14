package main

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"

	"app/bootstrap"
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

	laravel.Run(bootstrap.Options(services.Files{Public: files, ExampleEnv: exampleEnv}))
}
