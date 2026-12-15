// Package docs embeds the repository's Markdown documentation files.
package docs

import "embed"

// Files holds every Markdown guide in docs/*.md.
//
//go:embed *.md
var Files embed.FS
