// Package schema embeds the schema dumps of PHP Koel's migrations, one per database driver.
package schema

import "embed"

//go:embed *.sql
var Dumps embed.FS
