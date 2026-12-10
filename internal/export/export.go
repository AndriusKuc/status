// Package export writes the whole site to disk as static files, ready for
// hosts such as GitHub Pages or Cloudflare Pages.
package export

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/AndriusKuc/status/internal/site"
)

func Write(s *site.Site, dir, base string) error {
	out := writer{dir: dir}

	out.file("index.html", func(w io.Writer) error { return s.Home(w, base) })
	out.file("menu.json", func(w io.Writer) error { return s.MenuJSON(w, base) })
	out.file(".nojekyll", func(io.Writer) error { return nil })

	for _, item := range s.Menu().Items() {
		code := item.Code
		name := strconv.Itoa(code)

		out.file(name+".html", func(w io.Writer) error { return s.Page(w, base, code) })
		out.file(name+".json", func(w io.Writer) error { return s.JSON(w, base, code) })
		out.file(name+".jpg", poster(s, code, site.Full))
		out.file(filepath.Join("small", name+".jpg"), poster(s, code, site.Small))
	}

	out.tree("static", s.Static())
	return out.err
}

func poster(s *site.Site, code int, size site.Size) func(io.Writer) error {
	return func(w io.Writer) error {
		p, err := s.Poster(code, size)
		if err != nil {
			return err
		}
		_, err = w.Write(p.JPEG)
		return err
	}
}

// writer remembers the first error so a run of writes needs a single check.
type writer struct {
	dir string
	err error
}

func (o *writer) file(name string, fill func(io.Writer) error) {
	if o.err != nil {
		return
	}
	o.err = o.create(name, fill)
}

func (o *writer) create(name string, fill func(io.Writer) error) error {
	path := filepath.Join(o.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("export: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("export: %w", err)
	}
	if err := fill(f); err != nil {
		f.Close()
		return fmt.Errorf("export: write %s: %w", name, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("export: %w", err)
	}
	return nil
}

func (o *writer) tree(prefix string, files fs.FS) {
	if o.err != nil {
		return
	}
	o.err = fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return o.create(filepath.Join(prefix, path), func(w io.Writer) error {
			src, err := files.Open(path)
			if err != nil {
				return err
			}
			defer src.Close()
			_, err = io.Copy(w, src)
			return err
		})
	})
}
