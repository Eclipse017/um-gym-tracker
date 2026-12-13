package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const iconSize = 32

var (
	colGreen = color.NRGBA{0x1e, 0x8e, 0x3e, 0xff}
	colAmber = color.NRGBA{0xc7, 0x7c, 0x00, 0xff}
	colRed   = color.NRGBA{0xc5, 0x22, 0x1f, 0xff}
	colGrey  = color.NRGBA{0x5f, 0x63, 0x68, 0xff}
)

// levelColor maps occupancy to a background colour.
func levelColor(users, capacity int) color.NRGBA {
	if capacity <= 0 {
		return colGrey
	}
	switch pct := users * 100 / capacity; {
	case pct >= 90:
		return colRed
	case pct >= 60:
		return colAmber
	default:
		return colGreen
	}
}

// renderIcon draws up to two characters in white on a solid background.
func renderIcon(text string, bg color.NRGBA) *image.NRGBA {
	face := basicfont.Face7x13
	small := image.NewNRGBA(image.Rect(0, 0, iconSize/2, iconSize/2))
	w := font.MeasureString(face, text).Ceil()
	d := font.Drawer{
		Dst:  small,
		Src:  image.NewUniform(color.White),
		Face: face,
		Dot:  fixed.P((iconSize/2-w)/2, 13),
	}
	d.DrawString(text)

	img := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	draw.Draw(img, img.Bounds(), image.NewUniform(bg), image.Point{}, draw.Src)
	for y := 0; y < iconSize; y++ {
		for x := 0; x < iconSize; x++ {
			if small.NRGBAAt(x/2, y/2).A > 0x7f {
				img.SetNRGBA(x, y, color.NRGBA{0xff, 0xff, 0xff, 0xff})
			}
		}
	}
	return img
}

// encodeICO wraps a square image in a single-entry .ico using a 32-bit DIB,
// which every Windows version loads (PNG-compressed entries are not reliable at small sizes).
func encodeICO(img *image.NRGBA) []byte {
	n := img.Bounds().Dx()
	maskRow := ((n + 31) / 32) * 4
	dibSize := 40 + n*n*4 + maskRow*n

	var b bytes.Buffer
	le := binary.LittleEndian
	binary.Write(&b, le, [3]uint16{0, 1, 1})
	b.Write([]byte{byte(n), byte(n), 0, 0})
	binary.Write(&b, le, [2]uint16{1, 32})
	binary.Write(&b, le, [2]uint32{uint32(dibSize), 22})

	binary.Write(&b, le, struct {
		Size          uint32
		Width, Height int32
		Planes, Bits  uint16
		Rest          [6]uint32
	}{Size: 40, Width: int32(n), Height: int32(2 * n), Planes: 1, Bits: 32})
	for y := n - 1; y >= 0; y-- {
		for x := 0; x < n; x++ {
			c := img.NRGBAAt(x, y)
			b.Write([]byte{c.B, c.G, c.R, c.A})
		}
	}
	b.Write(make([]byte, maskRow*n))
	return b.Bytes()
}

func usageIcon(u Usage) []byte {
	text := "99"
	if u.Users < 100 {
		text = itoa2(u.Users)
	}
	return encodeICO(renderIcon(text, levelColor(u.Users, u.Cap)))
}

func errorIcon() []byte {
	return encodeICO(renderIcon("?", colGrey))
}

func itoa2(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string([]rune{rune('0' + n/10), rune('0' + n%10)})
}
