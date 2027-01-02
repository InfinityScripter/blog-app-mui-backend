// Package public embeds the pictures that the API serves: covers, avatars and other bundled images.
package public

import (
	"embed"
)

// Files has the folder assets.
//
//go:embed assets
var Files embed.FS
