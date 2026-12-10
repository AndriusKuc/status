package main

import (
	"io"
	"text/template"

	"github.com/AndriusKuc/status/assets"
	"github.com/AndriusKuc/status/internal/menu"
	"github.com/AndriusKuc/status/internal/site"
)

var creditsPage = template.Must(template.New("credits").Parse(`# Photo credits

Every photograph comes from [Wikimedia Commons](https://commons.wikimedia.org/)
and is used under the licence listed below. Photos were cropped to 3:2 and
resized; the posters built from them are shared under the same licence as the
photo they contain.

This file is generated from ` + "`assets/menu.json`" + ` with ` + "`make credits`" + `.

| Code | Dish | Photographer | Licence | Source |
| --- | --- | --- | --- | --- |
{{range . -}}
| {{.Code}} | {{.Dish.Name}} | {{.Photo.Author}} | {{if .Photo.LicenseURL}}[{{.Photo.License}}]({{.Photo.LicenseURL}}){{else}}{{.Photo.License}}{{end}} | [Commons]({{.Photo.Source}}) |
{{end}}`))

func credits(stdout io.Writer) error {
	s, err := site.New(assets.FS())
	if err != nil {
		return err
	}
	return writeCredits(stdout, s.Menu().Items())
}

func writeCredits(w io.Writer, items []menu.Item) error {
	return creditsPage.Execute(w, items)
}
