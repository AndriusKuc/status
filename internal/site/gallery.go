package site

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image/jpeg"
	"io/fs"
	"strconv"
	"strings"
	"sync"

	"github.com/AndriusKuc/status/internal/menu"
	"github.com/AndriusKuc/status/internal/poster"
)

type Size int

const (
	Full Size = iota
	Small
)

const smallWidth = 400

// Poster is an encoded poster together with a fingerprint of its bytes.
type Poster struct {
	JPEG []byte
	Sum  string
}

// gallery paints posters on first request and keeps them for the lifetime of
// the process.
type gallery struct {
	menu    *menu.Menu
	photos  fs.FS
	painter *poster.Painter

	mu      sync.Mutex
	posters map[posterKey]*posterEntry
}

type posterKey struct {
	code int
	size Size
}

type posterEntry struct {
	once   sync.Once
	poster Poster
	err    error
}

func newGallery(m *menu.Menu, photos fs.FS, painter *poster.Painter) *gallery {
	return &gallery{
		menu:    m,
		photos:  photos,
		painter: painter,
		posters: make(map[posterKey]*posterEntry),
	}
}

func (g *gallery) poster(code int, size Size) (Poster, error) {
	item, ok := g.menu.Find(code)
	if !ok {
		return Poster{}, ErrNotFound
	}

	key := posterKey{code, size}
	g.mu.Lock()
	entry, ok := g.posters[key]
	if !ok {
		entry = &posterEntry{}
		g.posters[key] = entry
	}
	g.mu.Unlock()

	entry.once.Do(func() {
		entry.poster, entry.err = g.paint(item, size)
	})
	return entry.poster, entry.err
}

func (g *gallery) paint(item menu.Item, size Size) (Poster, error) {
	name := strconv.Itoa(item.Code) + ".jpg"
	f, err := g.photos.Open(name)
	if err != nil {
		return Poster{}, fmt.Errorf("site: open photo: %w", err)
	}
	defer f.Close()

	photo, err := jpeg.Decode(f)
	if err != nil {
		return Poster{}, fmt.Errorf("site: decode photo %s: %w", name, err)
	}

	img, err := g.painter.Paint(photo, poster.Caption{
		Code:  strconv.Itoa(item.Code),
		Title: item.Title,
		Dish:  item.Dish.Name,
		Brand: strings.ToLower(Name),
	})
	if err != nil {
		return Poster{}, err
	}
	if size == Small {
		img = poster.Resize(img, smallWidth)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 88}); err != nil {
		return Poster{}, fmt.Errorf("site: encode poster %d: %w", item.Code, err)
	}
	sum := sha256.Sum256(buf.Bytes())
	return Poster{JPEG: buf.Bytes(), Sum: hex.EncodeToString(sum[:8])}, nil
}
