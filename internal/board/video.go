package board

import (
	"image"
	"image/color"
)

// The picture: a 32 x 32 map of 8 x 8 tiles and 24 16 x 16 sprites, drawn
// on a 256 x 256 raster of which lines 16..239 are shown. The monitor is
// turned 90 degrees, so the player sees it 224 wide and 256 tall.
const (
	RawW = 256
	RawH = 224
	// ScreenW, ScreenH is the picture as the player sees it (rotated).
	ScreenW = RawH
	ScreenH = RawW
)

// Gfx is the decoded graphics and colours.
type Gfx struct {
	Tiles   [256][64]byte  // 4-bit pixels
	Sprites [64][256]byte  // 4-bit pixels
	Palette [32]color.RGBA // the colour PROM
	TileLUT [256]byte      // colour*16 + pixel -> palette index (16..31)
	SprLUT  [256]byte      // colour*16 + pixel -> palette index (0..15)
}

// bit reads bit n of a region, counting from the top bit of byte 0 (the
// order MAME's graphics layouts use).
func bit(r []byte, n int) byte { return r[n>>3] >> (7 - uint(n&7)) & 1 }

// DecodeGfx turns the ROMs into pixels. Both regions hold their 4 planes as
// two halves of 2 planes each: plane offsets {half+4, half+0, 4, 0}.
func DecodeGfx(r []byte, size int) [][]byte {
	half := len(r) * 8 / 2
	planes := [4]int{half + 4, half, 4, 0}
	var xo, yo []int
	var inc int
	if size == 8 {
		xo = []int{0, 1, 2, 3, 64, 65, 66, 67}
		for y := 0; y < 8; y++ {
			yo = append(yo, y*8)
		}
		inc = 16 * 8
	} else {
		xo = []int{0, 1, 2, 3, 64, 65, 66, 67, 128, 129, 130, 131, 192, 193, 194, 195}
		for y := 0; y < 8; y++ {
			yo = append(yo, y*8)
		}
		for y := 0; y < 8; y++ {
			yo = append(yo, 256+y*8)
		}
		inc = 64 * 8
	}
	n := half / inc
	out := make([][]byte, n)
	for c := 0; c < n; c++ {
		px := make([]byte, size*size)
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				v := byte(0)
				for p := 0; p < 4; p++ {
					v |= bit(r, c*inc+planes[p]+yo[y]+xo[x]) << (3 - uint(p))
				}
				px[y*size+x] = v
			}
		}
		out[c] = px
	}
	return out
}

// NewGfx decodes the graphics ROMs and colour PROMs.
func NewGfx(r []byte, tiles, sprites []byte) *Gfx {
	g := &Gfx{}
	for i, t := range DecodeGfx(tiles, 8) {
		copy(g.Tiles[i][:], t)
	}
	for i, s := range DecodeGfx(sprites, 16) {
		copy(g.Sprites[i][:], s)
	}
	// palette: red 3 bits (1k, 470, 220 ohm), green 3 bits, blue 2 bits
	for i := 0; i < 32; i++ {
		v := r[i]
		b := func(n uint) int { return int(v>>n) & 1 }
		red := 0x21*b(0) + 0x47*b(1) + 0x97*b(2)
		grn := 0x21*b(3) + 0x47*b(4) + 0x97*b(5)
		blu := 0x51*b(6) + 0xae*b(7)
		g.Palette[i] = color.RGBA{uint8(red), uint8(grn), uint8(blu), 255}
	}
	for i := 0; i < 256; i++ {
		g.TileLUT[i] = r[0x20+i]&0x0f + 0x10
		g.SprLUT[i] = r[0x120+i] & 0x0f
	}
	return g
}

// Render draws the frame into dst (RawW x RawH, unrotated).
func (b *Board) Render(g *Gfx, dst *image.RGBA) { b.render(g, dst, false) }

// RenderHUD draws the frame without sprites (and anything else that moves
// over the read-outs), for lifting the HUD into the side bars.
func (b *Board) RenderHUD(g *Gfx, dst *image.RGBA) { b.render(g, dst, true) }

func (b *Board) render(g *Gfx, dst *image.RGBA, hud bool) {
	for row := 0; row < 32; row++ {
		for col := 0; col < 32; col++ {
			i := row*32 + col
			attr := b.ColorRAM[i]
			code := b.VideoRAM[i]
			pal := int(attr&0x0f) * 16
			fx, fy := attr&0x40 != 0, attr&0x80 != 0
			t := &g.Tiles[code]
			for y := 0; y < 8; y++ {
				sy := row*8 + y - 16
				if sy < 0 || sy >= RawH {
					continue
				}
				ty := y
				if fy {
					ty = 7 - y
				}
				o := dst.PixOffset(col*8, sy)
				for x := 0; x < 8; x++ {
					tx := x
					if fx {
						tx = 7 - x
					}
					c := g.Palette[g.TileLUT[pal+int(t[ty*8+tx])]]
					p := dst.Pix[o+4*x : o+4*x+4 : o+4*x+4]
					p[0], p[1], p[2], p[3] = c.R, c.G, c.B, 255
				}
			}
		}
	}
	s0, s1 := &b.SpriteRAM[0], &b.SpriteRAM[1]
	if hud {
		return
	}
	for offs := 0x10; offs < 0x40; offs += 2 {
		sx := int(s0[offs])
		code := int(s0[offs+1]) % 64
		sy := 240 - int(s1[offs+1]) - 16
		attr := s1[offs]
		pal := int(attr&0x0f) * 16
		fx := attr&0x40 == 0
		fy := attr&0x80 != 0
		spr := &g.Sprites[code]
		for y := 0; y < 16; y++ {
			py := sy + y
			if py < 0 || py >= RawH {
				continue
			}
			ty := y
			if fy {
				ty = 15 - y
			}
			for x := 0; x < 16; x++ {
				px := (sx + x) & 0xff
				tx := x
				if fx {
					tx = 15 - x
				}
				pen := g.SprLUT[pal+int(spr[ty*16+tx])]
				if pen == 0 {
					continue
				}
				c := g.Palette[pen]
				o := dst.PixOffset(px, py)
				dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = c.R, c.G, c.B, 255
			}
		}
	}
}

// Rotate turns the raw frame to the way the monitor shows it (90 degrees
// clockwise): src is RawW x RawH, dst ScreenW x ScreenH.
func Rotate(src, dst *image.RGBA) {
	for y := 0; y < ScreenH; y++ {
		for x := 0; x < ScreenW; x++ {
			so := src.PixOffset(y, RawH-1-x)
			do := dst.PixOffset(x, y)
			copy(dst.Pix[do:do+4], src.Pix[so:so+4])
		}
	}
}
