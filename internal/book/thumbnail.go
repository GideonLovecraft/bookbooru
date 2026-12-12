package book

import (
	"bytes"
	"crypto/sha1"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	_ "golang.org/x/image/webp"
)

const (
	thumbW = 300
	thumbH = 450
)

// WriteThumbnail renders a 300x450 JPEG: the embedded cover when there is
// one, otherwise a typographic placeholder. Used by the library grid.
func WriteThumbnail(file, fileType, dst string) error {
	res, _ := Read(file, fileType)
	canvas := image.NewRGBA(image.Rect(0, 0, thumbW, thumbH))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.RGBA{18, 20, 26, 255}), image.Point{}, draw.Src)

	if len(res.Cover) > 0 {
		if src, _, err := image.Decode(bytes.NewReader(res.Cover)); err == nil {
			fitCover(canvas, src)
			return writeJPEG(canvas, dst)
		}
	}

	meta := res.Meta
	if meta.Title == "" {
		_, title, author := ParseFilename(strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)))
		meta.Title, meta.Author = title, author
	}
	if meta.Title == "" {
		meta.Title = "Untitled"
	}
	drawPlaceholder(canvas, meta)
	return writeJPEG(canvas, dst)
}

// WritePlaceholder renders the typographic cover without a file behind it.
func WritePlaceholder(m Metadata, dst string) error {
	canvas := image.NewRGBA(image.Rect(0, 0, thumbW, thumbH))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.RGBA{18, 20, 26, 255}), image.Point{}, draw.Src)
	drawPlaceholder(canvas, m)
	return writeJPEG(canvas, dst)
}

func writeJPEG(img image.Image, dst string) error {
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(f, img, &jpeg.Options{Quality: 85}); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func fitCover(canvas *image.RGBA, src image.Image) {
	b := src.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return
	}
	scale := min(float64(thumbW)/float64(b.Dx()), float64(thumbH)/float64(b.Dy()))
	w, h := int(float64(b.Dx())*scale), int(float64(b.Dy())*scale)
	x, y := (thumbW-w)/2, (thumbH-h)/2
	xdraw.CatmullRom.Scale(canvas, image.Rect(x, y, x+w, y+h), src, b, xdraw.Over, nil)
}

var accentPalette = []color.RGBA{
	{109, 40, 217, 255}, {14, 116, 144, 255}, {4, 120, 87, 255},
	{180, 83, 9, 255}, {185, 28, 28, 255}, {190, 24, 93, 255}, {79, 70, 229, 255},
}

func drawPlaceholder(canvas *image.RGBA, meta Metadata) {
	sum := sha1.Sum([]byte(meta.Title + "\x00" + meta.Author))
	accent := accentPalette[int(sum[0])%len(accentPalette)]
	draw.Draw(canvas, image.Rect(0, 0, thumbW, 10), image.NewUniform(accent), image.Point{}, draw.Src)
	draw.Draw(canvas, image.Rect(26, 26, thumbW-26, thumbH-26), image.NewUniform(color.RGBA{30, 33, 42, 255}), image.Point{}, draw.Src)

	titleFace := newFace(20)
	authorFace := newFace(12)
	drawCentered(canvas, titleFace, "BOOK", 66, accent)
	lines := wrapFace(titleFace, meta.Title, thumbW-64)
	if len(lines) > 6 {
		lines = lines[:6]
	}
	y := 130
	for _, line := range lines {
		drawCentered(canvas, titleFace, line, y, color.RGBA{243, 244, 246, 255})
		y += 30
	}
	if meta.Author != "" {
		drawCentered(canvas, authorFace, truncate(meta.Author, 34), min(y+24, 404), color.RGBA{203, 213, 225, 255})
	}
}

func drawCentered(dst *image.RGBA, face font.Face, text string, baseline int, col color.RGBA) {
	w := font.MeasureString(face, text).Ceil()
	d := font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(max((thumbW-w)/2, 0), baseline),
	}
	d.DrawString(text)
}

func wrapFace(face font.Face, text string, maxWidth int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	line := words[0]
	for _, w := range words[1:] {
		candidate := line + " " + w
		if font.MeasureString(face, candidate).Ceil() <= maxWidth {
			line = candidate
			continue
		}
		lines = append(lines, line)
		line = w
	}
	return append(lines, line)
}

var (
	goFontOnce sync.Once
	goFont     *opentype.Font
)

func newFace(size float64) font.Face {
	goFontOnce.Do(func() {
		parsed, err := opentype.Parse(goregular.TTF)
		if err == nil {
			goFont = parsed
		}
	})
	if goFont == nil {
		return basicfont.Face7x13
	}
	f, err := opentype.NewFace(goFont, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return basicfont.Face7x13
	}
	return f
}
