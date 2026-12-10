package export

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/AndriusKuc/status/assets"
	"github.com/AndriusKuc/status/internal/site"
)

func TestWrite(t *testing.T) {
	s, err := site.New(assets.FS())
	if err != nil {
		t.Fatal(err)
	}

	const base = "https://user.github.io/status"
	dir := t.TempDir()
	if err := Write(s, dir, base); err != nil {
		t.Fatal(err)
	}

	files := []string{"index.html", "menu.json", ".nojekyll", "static/style.css", "static/fonts/Anton-Regular.ttf"}
	for _, item := range s.Menu().Items() {
		code := strconv.Itoa(item.Code)
		files = append(files, code+".html", code+".json", code+".jpg", filepath.Join("small", code+".jpg"))
	}
	for _, name := range files {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("missing %s: %v", name, err)
			continue
		}
		if info.Size() == 0 && name != ".nojekyll" {
			t.Errorf("%s is empty", name)
		}
	}

	index, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), `href="`+base+`/404"`) {
		t.Error("index.html does not link to pages under the base URL")
	}
}

func TestWriteReportsUnwritableDirectory(t *testing.T) {
	s, err := site.New(assets.FS())
	if err != nil {
		t.Fatal(err)
	}

	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Write(s, filepath.Join(blocker, "dist"), ""); err == nil {
		t.Error("Write succeeded inside a regular file")
	}
}
