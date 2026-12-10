// Package poster paints a photograph and a status code into the classic
// black-framed poster.
package poster

import (
	"fmt"
	"image"
	"image/color"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	Width  = 1000
	Height = 875
)

const (
	frameWidth  = 2
	minFontSize = 12
)

var (
	frame = image.Rect(33, 48, 967, 672)

	white = color.RGBA{0xff, 0xff, 0xff, 0xff}
	grey  = color.RGBA{0xb8, 0xb8, 0xb8, 0xff}
)

type Fonts struct {
	Display []byte
	Text    []byte
	Bold    []byte
}

type Caption struct {
	Code  string
	Title string
	Dish  string
	Brand string
}

type Painter struct {
	display *opentype.Font
	text    *opentype.Font
	bold    *opentype.Font
}

func NewPainter(f Fonts) (*Painter, error) {
	parse := func(name string, ttf []byte) (*opentype.Font, error) {
		parsed, err := opentype.Parse(ttf)
		if err != nil {
			return nil, fmt.Errorf("poster: parse %s font: %w", name, err)
		}
		return parsed, nil
	}

	display, err := parse("display", f.Display)
	if err != nil {
		return nil, err
	}
	text, err := parse("text", f.Text)
	if err != nil {
		return nil, err
	}
	bold, err := parse("bold", f.Bold)
	if err != nil {
		return nil, err
	}
	return &Painter{display: display, text: text, bold: bold}, nil
}

func (p *Painter) Paint(photo image.Image, c Caption) (*image.RGBA, error) {
	canvas := image.NewRGBA(image.Rect(0, 0, Width, Height))
	draw.Draw(canvas, canvas.Bounds(), image.Black, image.Point{}, draw.Src)

	draw.Draw(canvas, frame, image.NewUniform(white), image.Point{}, draw.Src)
	window := frame.Inset(frameWidth)
	draw.CatmullRom.Scale(canvas, window, photo, cover(photo.Bounds(), window), draw.Src, nil)

	lines := []line{
		{p.bold, c.Dish, 22, 34, left, white},
		{p.text, c.Brand, 20, 34, right, grey},
		{p.display, c.Code, 104, 784, center, white},
		{p.text, c.Title, 38, 840, center, white},
	}
	for _, l := range lines {
		if err := l.draw(canvas); err != nil {
			return nil, err
		}
	}
	return canvas, nil
}

// Resize scales img to the given width, keeping its aspect ratio.
func Resize(img image.Image, width int) *image.RGBA {
	b := img.Bounds()
	height := b.Dy() * width / b.Dx()
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Src, nil)
	return dst
}

// cover returns the largest centered part of src with the aspect ratio of dst.
func cover(src, dst image.Rectangle) image.Rectangle {
	w, h := src.Dx(), src.Dy()
	if w*dst.Dy() > h*dst.Dx() {
		w = h * dst.Dx() / dst.Dy()
	} else {
		h = w * dst.Dy() / dst.Dx()
	}
	x := src.Min.X + (src.Dx()-w)/2
	y := src.Min.Y + (src.Dy()-h)/2
	return image.Rect(x, y, x+w, y+h)
}

type alignment int

const (
	left alignment = iota
	center
	right
)

// line is one piece of text on the poster, aligned within the frame's width.
type line struct {
	font     *opentype.Font
	text     string
	size     float64
	baseline int
	align    alignment
	fill     color.Color
}

func (l line) draw(dst draw.Image) error {
	if l.text == "" {
		return nil
	}
	face, err := fit(l.font, l.text, l.size, frame.Dx())
	if err != nil {
		return err
	}
	defer face.Close()

	width := font.MeasureString(face, l.text).Ceil()
	x := frame.Min.X
	switch l.align {
	case center:
		x = (Width - width) / 2
	case right:
		x = frame.Max.X - width
	}
	d := font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(l.fill),
		Face: face,
		Dot:  fixed.P(x, l.baseline),
	}
	d.DrawString(l.text)
	return nil
}

// fit returns a face for text, shrunk as needed to stay within maxWidth.
func fit(f *opentype.Font, text string, size float64, maxWidth int) (font.Face, error) {
	for {
		face, err := opentype.NewFace(f, &opentype.FaceOptions{
			Size:    size,
			DPI:     72,
			Hinting: font.HintingFull,
		})
		if err != nil {
			return nil, fmt.Errorf("poster: font face: %w", err)
		}
		if font.MeasureString(face, text).Ceil() <= maxWidth || size <= minFontSize {
			return face, nil
		}
		face.Close()
		size--
	}
}
