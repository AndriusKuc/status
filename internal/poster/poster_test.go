package poster

import (
	"image"
	"image/color"
	"image/draw"
	"io/fs"
	"testing"

	"github.com/AndriusKuc/status/assets"
)

func painter(t *testing.T) *Painter {
	t.Helper()
	read := func(name string) []byte {
		ttf, err := fs.ReadFile(assets.FS(), "static/fonts/"+name)
		if err != nil {
			t.Fatal(err)
		}
		return ttf
	}
	p, err := NewPainter(Fonts{
		Display: read("Anton-Regular.ttf"),
		Text:    read("CourierPrime-Regular.ttf"),
		Bold:    read("CourierPrime-Bold.ttf"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPaint(t *testing.T) {
	green := color.RGBA{0x10, 0xa0, 0x30, 0xff}
	photo := image.NewRGBA(image.Rect(0, 0, 300, 200))
	draw.Draw(photo, photo.Bounds(), image.NewUniform(green), image.Point{}, draw.Src)

	img, err := painter(t).Paint(photo, Caption{
		Code:  "418",
		Title: "I'm a teapot",
		Dish:  "Džezva",
		Brand: "http kafana",
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := img.Bounds().Size(); got != image.Pt(Width, Height) {
		t.Fatalf("size = %v, want %dx%d", got, Width, Height)
	}

	pixels := []struct {
		name string
		at   image.Point
		want color.RGBA
	}{
		{"background", image.Pt(5, 5), color.RGBA{0, 0, 0, 0xff}},
		{"frame", frame.Min, white},
		{"photo", image.Pt(Width/2, (frame.Min.Y+frame.Max.Y)/2), green},
	}
	for _, px := range pixels {
		if got := img.RGBAAt(px.at.X, px.at.Y); got != px.want {
			t.Errorf("%s pixel at %v = %v, want %v", px.name, px.at, got, px.want)
		}
	}

	if !inked(img, image.Rect(frame.Min.X, 690, frame.Max.X, 800)) {
		t.Error("the status code was not drawn below the photo")
	}
	if !inked(img, image.Rect(frame.Min.X, 10, frame.Max.X, 44)) {
		t.Error("the dish and brand were not drawn above the photo")
	}
}

func TestPaintShrinksLongTitles(t *testing.T) {
	photo := image.NewRGBA(image.Rect(0, 0, 30, 20))
	long := "A status title that is far too long to fit on a single line of the poster at full size"

	img, err := painter(t).Paint(photo, Caption{Code: "431", Title: long})
	if err != nil {
		t.Fatal(err)
	}
	for _, margin := range []image.Rectangle{
		image.Rect(0, 800, frame.Min.X, Height),
		image.Rect(frame.Max.X, 800, Width, Height),
	} {
		if inked(img, margin) {
			t.Errorf("title spilled into the margin %v", margin)
		}
	}
}

func TestCover(t *testing.T) {
	window := image.Rect(0, 0, 300, 200)
	tests := []struct {
		name string
		src  image.Rectangle
		want image.Rectangle
	}{
		{"same ratio", image.Rect(0, 0, 600, 400), image.Rect(0, 0, 600, 400)},
		{"too wide", image.Rect(0, 0, 800, 400), image.Rect(100, 0, 700, 400)},
		{"too tall", image.Rect(0, 0, 300, 400), image.Rect(0, 100, 300, 300)},
		{"offset origin", image.Rect(10, 10, 810, 410), image.Rect(110, 10, 710, 410)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cover(tt.src, window); got != tt.want {
				t.Errorf("cover(%v) = %v, want %v", tt.src, got, tt.want)
			}
		})
	}
}

func TestResizeKeepsAspectRatio(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	if got := Resize(img, 400).Bounds().Size(); got != image.Pt(400, 350) {
		t.Errorf("size = %v, want 400x350", got)
	}
}

func inked(img *image.RGBA, area image.Rectangle) bool {
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			if c := img.RGBAAt(x, y); c.R > 0x80 && c.G > 0x80 && c.B > 0x80 {
				return true
			}
		}
	}
	return false
}
