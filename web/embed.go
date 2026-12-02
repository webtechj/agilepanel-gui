package web

import "embed"

// AssetsFS embeds all frontend web assets (HTML, CSS, JS) into the binary.
//
//go:embed assets
var AssetsFS embed.FS
