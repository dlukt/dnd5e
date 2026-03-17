// Package embeddata embeds the 5e SRD JSON data files.
package embeddata

import (
	"embed"
)

// Data2014 contains the 2014 SRD JSON files.
//
//go:embed 2014/*.json
var Data2014 embed.FS

// Data2024 contains the 2024 SRD JSON files.
//
//go:embed 2024/*.json
var Data2024 embed.FS
