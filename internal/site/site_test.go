package site

import (
	"bytes"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io/fs"
	"strconv"
	"strings"
	"testing"

	"github.com/AndriusKuc/status/assets"
	"github.com/AndriusKuc/status/internal/poster"
)

const base = "https://kafana.example/status"

func open(t *testing.T) *Site {
	t.Helper()
	s, err := New(assets.FS())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func TestEveryDishHasAPhotoAndACredit(t *testing.T) {
	s := open(t)

	for _, item := range s.Menu().Items() {
		name := "photos/" + strconv.Itoa(item.Code) + ".jpg"
		if _, err := fs.Stat(assets.FS(), name); err != nil {
			t.Errorf("%d %s: %v", item.Code, item.Dish.Name, err)
		}
		if !strings.HasPrefix(item.Photo.Source, "https://") {
			t.Errorf("%d %s: photo source %q is not a link", item.Code, item.Dish.Name, item.Photo.Source)
		}
	}
}

func TestMenuCoversTheCodesPeopleMeet(t *testing.T) {
	s := open(t)

	for _, code := range []int{200, 201, 204, 301, 302, 304, 400, 401, 403, 404, 418, 429, 500, 502, 503} {
		if _, ok := s.Menu().Find(code); !ok {
			t.Errorf("%d is not on the menu", code)
		}
	}
}

func TestHomeListsEveryDish(t *testing.T) {
	s := open(t)

	var page bytes.Buffer
	if err := s.Home(&page, base); err != nil {
		t.Fatal(err)
	}
	for _, item := range s.Menu().Items() {
		if link := `href="` + NewLinks(base).Page(item.Code) + `"`; !strings.Contains(page.String(), link) {
			t.Errorf("home page has no link to %d", item.Code)
		}
	}
}

func TestPage(t *testing.T) {
	s := open(t)

	var page bytes.Buffer
	if err := s.Page(&page, base, 404); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Not Found", base + "/404.jpg", base + "/404.json", base + "/static/style.css"} {
		if !strings.Contains(page.String(), want) {
			t.Errorf("page does not mention %q", want)
		}
	}

	if err := s.Page(&page, base, 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("Page(999) error = %v, want ErrNotFound", err)
	}
}

func TestJSON(t *testing.T) {
	s := open(t)

	var body bytes.Buffer
	if err := s.JSON(&body, base, 418); err != nil {
		t.Fatal(err)
	}
	var doc Document
	if err := json.Unmarshal(body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}

	if doc.StatusCode != 418 || doc.Title != "I'm a teapot" || doc.Class != "Client error" {
		t.Errorf("unexpected document: %+v", doc)
	}
	if doc.URL != base+"/418" || doc.Image.JPG != base+"/418.jpg" || doc.Image.Small != base+"/small/418.jpg" {
		t.Errorf("unexpected links: %q %+v", doc.URL, doc.Image)
	}
	if doc.Dish.Name == "" || doc.Photo.Author == "" {
		t.Errorf("document is missing its dish or credit: %+v", doc)
	}

	if err := s.JSON(&body, base, 999); !errors.Is(err, ErrNotFound) {
		t.Errorf("JSON(999) error = %v, want ErrNotFound", err)
	}
}

func TestMenuJSONListsEverything(t *testing.T) {
	s := open(t)

	var body bytes.Buffer
	if err := s.MenuJSON(&body, base); err != nil {
		t.Fatal(err)
	}
	var docs []Document
	if err := json.Unmarshal(body.Bytes(), &docs); err != nil {
		t.Fatal(err)
	}
	if len(docs) != s.Menu().Len() {
		t.Errorf("got %d documents, want %d", len(docs), s.Menu().Len())
	}
}

func TestPoster(t *testing.T) {
	s := open(t)

	sizes := []struct {
		size          Size
		width, height int
	}{
		{Full, poster.Width, poster.Height},
		{Small, 400, 350},
	}
	for _, tt := range sizes {
		p, err := s.Poster(200, tt.size)
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(p.JPEG))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Width != tt.width || cfg.Height != tt.height {
			t.Errorf("poster is %dx%d, want %dx%d", cfg.Width, cfg.Height, tt.width, tt.height)
		}

		again, _ := s.Poster(200, tt.size)
		if again.Sum != p.Sum || &again.JPEG[0] != &p.JPEG[0] {
			t.Error("the second request painted the poster again")
		}
	}

	if _, err := s.Poster(999, Full); !errors.Is(err, ErrNotFound) {
		t.Errorf("Poster(999) error = %v, want ErrNotFound", err)
	}
}

func TestLinks(t *testing.T) {
	tests := []struct {
		base string
		want string
	}{
		{"", "/200.jpg"},
		{"https://kafana.example", "https://kafana.example/200.jpg"},
		{"https://kafana.example/", "https://kafana.example/200.jpg"},
		{"https://user.github.io/status", "https://user.github.io/status/200.jpg"},
	}
	for _, tt := range tests {
		if got := NewLinks(tt.base).Image(200); got != tt.want {
			t.Errorf("NewLinks(%q).Image(200) = %q, want %q", tt.base, got, tt.want)
		}
	}
}
