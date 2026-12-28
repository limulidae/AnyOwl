// Package adapters carries the adapters that come with ai-porter. Each is one file; see README.md here.
package adapters

import "embed"

//go:embed */v*.json
var Files embed.FS
