// Package site turns the menu into the things a visitor can ask for: web
// pages, JSON documents and posters. It knows nothing about HTTP; the server
// and the static exporter are both thin layers on top of it.
package site

import (
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"

	"github.com/AndriusKuc/status/internal/menu"
	"github.com/AndriusKuc/status/internal/poster"
)

const (
	Name    = "HTTP Kafana"
	Tagline = "A Balkan dish for every HTTP status code."
)

var ErrNotFound = errors.New("site: status code is not on the menu")

type Site struct {
	menu    *menu.Menu
	pages   *template.Template
	static  fs.FS
	gallery *gallery
}

func New(files fs.FS) (*Site, error) {
	f, err := files.Open("menu.json")
	if err != nil {
		return nil, fmt.Errorf("site: open menu: %w", err)
	}
	defer f.Close()

	m, err := menu.Parse(f)
	if err != nil {
		return nil, err
	}

	pages, err := template.ParseFS(files, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("site: parse templates: %w", err)
	}

	static, err := fs.Sub(files, "static")
	if err != nil {
		return nil, fmt.Errorf("site: static files: %w", err)
	}
	photos, err := fs.Sub(files, "photos")
	if err != nil {
		return nil, fmt.Errorf("site: photos: %w", err)
	}

	fonts, err := readFonts(static)
	if err != nil {
		return nil, err
	}
	painter, err := poster.NewPainter(fonts)
	if err != nil {
		return nil, err
	}

	return &Site{
		menu:    m,
		pages:   pages,
		static:  static,
		gallery: newGallery(m, photos, painter),
	}, nil
}

func (s *Site) Menu() *menu.Menu { return s.menu }

func (s *Site) Static() fs.FS { return s.static }

func (s *Site) Home(w io.Writer, base string) error {
	p := newPage(base)
	return s.pages.ExecuteTemplate(w, "home.html", homeView{
		page:     p,
		Sections: s.menu.Sections(),
		Count:    s.menu.Len(),
		Sample:   s.sample(),
		Usage:    Slip{"Poster", p.Links.Pattern(".jpg")},
	})
}

func (s *Site) Page(w io.Writer, base string, code int) error {
	item, ok := s.menu.Find(code)
	if !ok {
		return ErrNotFound
	}
	prev, next, _ := s.menu.Neighbours(code)
	p := newPage(base)
	return s.pages.ExecuteTemplate(w, "item.html", itemView{
		page:   p,
		Item:   item,
		Course: s.menu.Course(code),
		Prev:   prev,
		Next:   next,
		Slips: []Slip{
			{"Poster", p.Links.Image(code)},
			{"Page", p.Links.Page(code)},
			{"JSON", p.Links.JSON(code)},
		},
	})
}

func (s *Site) Poster(code int, size Size) (Poster, error) {
	return s.gallery.poster(code, size)
}

// sample picks the dish shown in usage examples.
func (s *Site) sample() menu.Item {
	if item, ok := s.menu.Find(200); ok {
		return item
	}
	return s.menu.Items()[0]
}

func readFonts(static fs.FS) (poster.Fonts, error) {
	display, err1 := fs.ReadFile(static, "fonts/Anton-Regular.ttf")
	text, err2 := fs.ReadFile(static, "fonts/CourierPrime-Regular.ttf")
	bold, err3 := fs.ReadFile(static, "fonts/CourierPrime-Bold.ttf")
	if err := errors.Join(err1, err2, err3); err != nil {
		return poster.Fonts{}, fmt.Errorf("site: read fonts: %w", err)
	}
	return poster.Fonts{Display: display, Text: text, Bold: bold}, nil
}
