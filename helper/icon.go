package helper

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
)

// Tiny 3x5 pixel font, drawn scaled 2x.
var glyphs = map[rune][5]uint8{ // each row: 3 bits, MSB = left pixel
	'0': {7, 5, 5, 5, 7}, '1': {2, 6, 2, 2, 7}, '2': {7, 1, 7, 4, 7},
	'3': {7, 1, 7, 1, 7}, '4': {5, 5, 7, 1, 1}, '5': {7, 4, 7, 1, 7},
	'6': {7, 4, 7, 5, 7}, '7': {7, 1, 1, 1, 1}, '8': {7, 5, 7, 5, 7},
	'9': {7, 5, 7, 1, 7},
	'C': {7, 4, 4, 4, 7}, 'R': {6, 5, 6, 5, 5},
	' ': {0, 0, 0, 0, 0},
}

const (
	iconSize = 32
	scale    = 2
	glyphW   = 3*scale + scale // glyph + 1 logical px spacing
)

// level is the text colour for a usage percentage.
func level(p float64) color.RGBA {
	switch {
	case p >= 90:
		return color.RGBA{255, 85, 85, 255} // red
	case p >= 70:
		return color.RGBA{255, 184, 76, 255} // amber
	default:
		return color.RGBA{255, 255, 255, 255} // white
	}
}

func drawRow(img *image.RGBA, y int, label rune, p float64) {
	s := fmt.Sprintf("%c%2d", label, int(p+0.5))
	if p >= 99.5 {
		s = fmt.Sprintf("%c%d", label, int(p+0.5)) // "C100"
	}
	col := level(p)
	x := 0
	for _, r := range s {
		g, ok := glyphs[r]
		if !ok {
			g = glyphs[' ']
		}
		c := col
		if r == label {
			c = color.RGBA{150, 200, 255, 255} // label tint
		}
		for row := 0; row < 5; row++ {
			for bit := 0; bit < 3; bit++ {
				if g[row]&(1<<(2-bit)) == 0 {
					continue
				}
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.SetRGBA(x+bit*scale+dx, y+row*scale+dy, c)
					}
				}
			}
		}
		x += glyphW
	}
}

// RenderIcon draws the square two-row icon as a PNG.
func RenderIcon(cpu, ram float64) []byte {
	img := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))
	rowH := 5*scale + 1
	top := (iconSize - (2*rowH - 1)) / 2 // centre the two rows vertically
	drawRow(img, top, 'C', cpu)
	drawRow(img, top+rowH, 'R', ram)
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
