// Package web has the built files of the Devroom window.
package web

import "embed"

//go:embed all:dist
var Files embed.FS
