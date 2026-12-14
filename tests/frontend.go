package tests

import (
	"strings"
	"testing/fstest"

	"app/services"
)

// BuildID is the frontend build in tests.
const BuildID = "0123456789abcdef"

// files stand in for a frontend build, so the tests need neither Node nor a real one.
func files() services.Files {
	return services.Files{
		Public: fstest.MapFS{
			"build/build-id": {Data: []byte(BuildID + "\n")},
			"build/manifest.json": {Data: []byte(`{
				"resources/assets/js/app.ts": {"file": "assets/app-abc123.js", "isEntry": true, "imports": ["_shared.js"]},
				"resources/assets/js/remote/app.ts": {"file": "assets/remote-def456.js", "isEntry": true},
				"_shared.js": {"file": "assets/shared-789abc.js", "css": ["assets/shared-789abc.css"]}
			}`)},
			"build/assets/app-abc123.js":    {Data: []byte(strings.Repeat("console.log('koel');\n", 200))},
			"build/assets/app-abc123.js.br": {Data: []byte("a Brotli copy")},
			"browserconfig.xml":             {Data: []byte("<browserconfig/>")},
		},
		ExampleEnv: []byte("APP_NAME=Koel\nAPP_KEY=\n"),
	}
}
