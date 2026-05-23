package embedfs

import "embed"

// FS contains all bundled project templates.
//
//go:embed all:templates
var FS embed.FS
