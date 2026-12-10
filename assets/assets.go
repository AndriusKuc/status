// Package assets embeds everything the kafana serves: the menu, the
// photographs, the fonts and the web templates.
package assets

import (
	"embed"
	"io/fs"
)

//go:embed menu.json photos templates static
var files embed.FS

func FS() fs.FS { return files }
