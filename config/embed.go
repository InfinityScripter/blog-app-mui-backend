// Package config embeds the static configuration into the binary.
package config

import (
	"embed"
)

// Files has config.yaml and one config_vars.<environment>.yaml per environment.
//
//go:embed *.yaml
var Files embed.FS
