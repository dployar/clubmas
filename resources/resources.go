package resources

import (
	"embed"
	"io/fs"
)

//go:embed views content
var files embed.FS

var Views, _ = fs.Sub(files, "views")
var Content, _ = fs.Sub(files, "content")
