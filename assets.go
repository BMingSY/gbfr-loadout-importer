package main

import (
	"embed"
	"io/fs"
)

//go:embed frontend/dist
var frontendAssets embed.FS

var assets = func() fs.FS {
	content, err := fs.Sub(frontendAssets, "frontend/dist")
	if err != nil {
		panic(err)
	}
	return content
}()
