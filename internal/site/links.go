package site

import (
	"fmt"
	"strings"
)

// Links builds every URL the site hands out, relative to a base such as
// "https://example.com" or "https://example.github.io/status". An empty base
// yields root-relative links.
type Links struct {
	base string
}

func NewLinks(base string) Links {
	return Links{base: strings.TrimRight(base, "/")}
}

func (l Links) Home() string { return l.base + "/" }

func (l Links) Page(code int) string { return fmt.Sprintf("%s/%d", l.base, code) }

func (l Links) Image(code int) string { return fmt.Sprintf("%s/%d.jpg", l.base, code) }

func (l Links) Small(code int) string { return fmt.Sprintf("%s/small/%d.jpg", l.base, code) }

func (l Links) JSON(code int) string { return fmt.Sprintf("%s/%d.json", l.base, code) }

func (l Links) Menu() string { return l.base + "/menu.json" }

func (l Links) Static(name string) string { return l.base + "/static/" + name }

// Pattern is the URL shape shown in usage examples.
func (l Links) Pattern(suffix string) string { return l.base + "/[code]" + suffix }
