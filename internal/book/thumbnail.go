package book

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"io"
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

//go:embed ghost_cover.jpg
var ghostCoverJPEG []byte

// WriteThumbnail renders a 300x450 JPEG: the embedded cover when there is
// one, otherwise a typographic placeholder. Used by the library grid.
func WriteThumbnail(file, fileType, dst string) error {
	_, err := WriteThumbnailInfo(file, fileType, dst)
	return err
}

// WriteThumbnailInfo also reports whether an embedded cover was used, so the
// caller can tell a real cover from a fallback when applying cover assignments.
func WriteThumbnailInfo(file, fileType, dst string) (bool, error) {
	if fileType == "ghost" {
		return false, WriteGhostCover(dst)
	}
	res, _ := Read(file, fileType)
	canvas := image.NewRGBA(image.Rect(0, 0, thumbW, thumbH))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.RGBA{18, 20, 26, 255}), image.Point{}, draw.Src)

	if len(res.Cover) > 0 {
		if src, _, err := image.Decode(bytes.NewReader(res.Cover)); err == nil {
			fitCover(canvas, src)
			return true, writeJPEG(canvas, dst)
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
	return false, writeJPEG(canvas, dst)
}

// WriteGhostCover renders the shared cover used by metadata-only books.
func WriteGhostCover(dst string) error {
	src, _, err := image.Decode(bytes.NewReader(ghostCoverJPEG))
	if err != nil {
		return err
	}
	canvas := image.NewRGBA(image.Rect(0, 0, thumbW, thumbH))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.RGBA{18, 20, 26, 255}), image.Point{}, draw.Src)
	fillCover(canvas, src)
	return writeJPEG(canvas, dst)
}

// WriteCustomCover normalizes a user-supplied cover image into the 300x450
// thumbnail format used everywhere in the UI.
func WriteCustomCover(src io.Reader, dst string) error {
	img, _, err := image.Decode(src)
	if err != nil {
		return err
	}
	canvas := image.NewRGBA(image.Rect(0, 0, thumbW, thumbH))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(color.RGBA{18, 20, 26, 255}), image.Point{}, draw.Src)
	fitCover(canvas, img)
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

func fillCover(canvas *image.RGBA, src image.Image) {
	b := src.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return
	}
	scale := max(float64(thumbW)/float64(b.Dx()), float64(thumbH)/float64(b.Dy()))
	w, h := int(float64(b.Dx())*scale), int(float64(b.Dy())*scale)
	x, y := (thumbW-w)/2, (thumbH-h)/2
	xdraw.CatmullRom.Scale(canvas, image.Rect(x, y, x+w, y+h), src, b, xdraw.Over, nil)
}

func drawPlaceholder(canvas *image.RGBA, meta Metadata) {
	// Soft vertical gradient instead of a flat card.
	top, bottom := color.RGBA{25, 29, 39, 255}, color.RGBA{14, 17, 24, 255}
	for y := 0; y < thumbH; y++ {
		t := float64(y) / float64(thumbH)
		mix := func(a, b uint8) uint8 { return uint8(float64(a)*(1-t) + float64(b)*t) }
		row := color.RGBA{mix(top.R, bottom.R), mix(top.G, bottom.G), mix(top.B, bottom.B), 255}
		draw.Draw(canvas, image.Rect(0, y, thumbW, y+1), image.NewUniform(row), image.Point{}, draw.Src)
	}
	titleFace := newFace(23)
	metaFace := newFace(12)
	lines := wrapFace(titleFace, meta.Title, thumbW-60)
	if len(lines) > 7 {
		lines = lines[:7]
	}
	y := 104
	for _, line := range lines {
		drawLeft(canvas, titleFace, line, 30, y, color.RGBA{238, 241, 248, 255})
		y += 32
	}
	if meta.Author != "" {
		drawLeft(canvas, metaFace, truncate(meta.Author, 32), 30, thumbH-58, color.RGBA{160, 170, 190, 255})
	}
}

func drawLeft(dst *image.RGBA, face font.Face, text string, x, baseline int, col color.RGBA) {
	d := font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(x, baseline),
	}
	d.DrawString(text)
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
