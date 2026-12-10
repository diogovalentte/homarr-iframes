// Package assets embeds static files served by the API
package assets

import (
	"embed"
	"net/http"
)

//go:embed cinemark
var files embed.FS

// FS returns the embedded assets as an http.FileSystem
func FS() http.FileSystem {
	return http.FS(files)
}
