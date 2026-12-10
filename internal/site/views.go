package site

import (
	"encoding/json"
	"io"

	"github.com/AndriusKuc/status/internal/menu"
)

type page struct {
	Name    string
	Tagline string
	Links   Links
}

func newPage(base string) page {
	return page{Name: Name, Tagline: Tagline, Links: NewLinks(base)}
}

// Slip is a labelled address a visitor can copy.
type Slip struct {
	Label string
	URL   string
}

type homeView struct {
	page
	Sections []menu.Section
	Count    int
	Sample   menu.Item
	Usage    Slip
}

type itemView struct {
	page
	Item   menu.Item
	Course menu.Course
	Prev   menu.Item
	Next   menu.Item
	Slips  []Slip
}

// Document is the JSON representation of one menu item.
type Document struct {
	StatusCode int        `json:"status_code"`
	Title      string     `json:"title"`
	Class      string     `json:"class"`
	Dish       menu.Dish  `json:"dish"`
	Note       string     `json:"note"`
	URL        string     `json:"url"`
	Image      Images     `json:"image"`
	Photo      menu.Photo `json:"photo"`
}

type Images struct {
	JPG   string `json:"jpg"`
	Small string `json:"small"`
}

func (s *Site) JSON(w io.Writer, base string, code int) error {
	item, ok := s.menu.Find(code)
	if !ok {
		return ErrNotFound
	}
	return encode(w, s.document(NewLinks(base), item))
}

func (s *Site) MenuJSON(w io.Writer, base string) error {
	links := NewLinks(base)
	items := s.menu.Items()
	docs := make([]Document, len(items))
	for i, item := range items {
		docs[i] = s.document(links, item)
	}
	return encode(w, docs)
}

func (s *Site) document(links Links, item menu.Item) Document {
	return Document{
		StatusCode: item.Code,
		Title:      item.Title,
		Class:      s.menu.Course(item.Code).Name,
		Dish:       item.Dish,
		Note:       item.Note,
		URL:        links.Page(item.Code),
		Image: Images{
			JPG:   links.Image(item.Code),
			Small: links.Small(item.Code),
		},
		Photo: item.Photo,
	}
}

func encode(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
