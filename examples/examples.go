// Package examples holds the pages of the examples, so that the built-in demo shows the same pages.
package examples

import "embed"

//go:embed chat-site/public
var Files embed.FS
