// Package migrations embeds the append-only SQL migrations so the server
// binary can migrate without copying files into the runtime image.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
