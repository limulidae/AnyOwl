// Package adapters carries the adapters that come with AnyOwl. Each is one file; see README.md here.
package adapters

import "embed"

//go:embed */v*.json
var Files embed.FS
