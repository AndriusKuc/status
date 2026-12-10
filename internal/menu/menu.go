// Package menu holds the kafana's menu: one Balkan dish per HTTP status code.
package menu

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
)

type Item struct {
	Code  int    `json:"code"`
	Title string `json:"title"`
	Dish  Dish   `json:"dish"`
	Note  string `json:"note"`
	Photo Photo  `json:"photo"`
}

type Dish struct {
	Name  string `json:"name"`
	About string `json:"about"`
}

type Photo struct {
	Author     string `json:"author"`
	License    string `json:"license"`
	LicenseURL string `json:"license_url,omitempty"`
	Source     string `json:"source"`
}

// Course describes one class of status codes, 1xx through 5xx.
type Course struct {
	Class       int    `json:"class"`
	Name        string `json:"name"`
	Saying      string `json:"saying"`
	Translation string `json:"translation"`
}

func (c Course) Label() string { return fmt.Sprintf("%dxx", c.Class) }

type Section struct {
	Course Course
	Items  []Item
}

type Menu struct {
	courses []Course
	items   []Item
	index   map[int]int
}

func Parse(r io.Reader) (*Menu, error) {
	var doc struct {
		Courses []Course `json:"courses"`
		Items   []Item   `json:"items"`
	}
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("menu: decode: %w", err)
	}

	m := &Menu{
		courses: doc.Courses,
		items:   doc.Items,
		index:   make(map[int]int, len(doc.Items)),
	}
	slices.SortFunc(m.courses, func(a, b Course) int { return a.Class - b.Class })
	slices.SortFunc(m.items, func(a, b Item) int { return a.Code - b.Code })

	if err := m.validate(); err != nil {
		return nil, err
	}
	for i, it := range m.items {
		m.index[it.Code] = i
	}
	return m, nil
}

func (m *Menu) validate() error {
	if len(m.items) == 0 {
		return errors.New("menu: no items")
	}
	classes := make(map[int]bool, len(m.courses))
	for _, c := range m.courses {
		if classes[c.Class] {
			return fmt.Errorf("menu: duplicate course %s", c.Label())
		}
		if c.Name == "" {
			return fmt.Errorf("menu: course %s has no name", c.Label())
		}
		classes[c.Class] = true
	}
	for i, it := range m.items {
		switch {
		case it.Code < 100 || it.Code > 999:
			return fmt.Errorf("menu: code %d is not a three digit status code", it.Code)
		case i > 0 && m.items[i-1].Code == it.Code:
			return fmt.Errorf("menu: duplicate code %d", it.Code)
		case !classes[it.Code/100]:
			return fmt.Errorf("menu: code %d has no course", it.Code)
		case it.Title == "" || it.Dish.Name == "" || it.Dish.About == "" || it.Note == "":
			return fmt.Errorf("menu: code %d is missing a title, dish or note", it.Code)
		case it.Photo.Author == "" || it.Photo.License == "" || it.Photo.Source == "":
			return fmt.Errorf("menu: code %d is missing a photo credit", it.Code)
		}
	}
	return nil
}

func (m *Menu) Items() []Item { return slices.Clone(m.items) }

func (m *Menu) Len() int { return len(m.items) }

func (m *Menu) Find(code int) (Item, bool) {
	i, ok := m.index[code]
	if !ok {
		return Item{}, false
	}
	return m.items[i], true
}

// Neighbours returns the items listed before and after code, wrapping around
// at both ends of the menu.
func (m *Menu) Neighbours(code int) (prev, next Item, ok bool) {
	i, ok := m.index[code]
	if !ok {
		return Item{}, Item{}, false
	}
	n := len(m.items)
	return m.items[(i+n-1)%n], m.items[(i+1)%n], true
}

func (m *Menu) Course(code int) Course {
	for _, c := range m.courses {
		if c.Class == code/100 {
			return c
		}
	}
	return Course{}
}

func (m *Menu) Sections() []Section {
	sections := make([]Section, 0, len(m.courses))
	for _, c := range m.courses {
		s := Section{Course: c}
		for _, it := range m.items {
			if it.Code/100 == c.Class {
				s.Items = append(s.Items, it)
			}
		}
		if len(s.Items) > 0 {
			sections = append(sections, s)
		}
	}
	return sections
}
