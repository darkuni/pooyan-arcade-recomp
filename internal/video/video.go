// Package video lays Pooyan's picture out for the window: the original
// upright screen, or the widescreen layout that moves the read-outs from the
// top and bottom of the tube into the side bars, with the Pooyan+ stats.
package video

import (
	"image"
	"image/color"
)

// Upright picture: 224 wide, 256 tall (the monitor is turned on its side).
const (
	ScreenW = 224
	ScreenH = 256
)

// Widescreen: the 224 x 224 play field (upright rows 16..239) in the middle
// of a 398 x 224 (16:9) canvas, with an 87 pixel bar either side.
const (
	LandW    = 398
	LandH    = 224
	SideW    = 87
	FieldTop = 16
	FieldH   = 224
	FieldY   = 0
	RightX   = SideW + ScreenW
)

// HUD pieces of the upright picture.
var (
	HudP1     = Rect{0, 0, 72, 16}    // 1UP and score
	HudHigh   = Rect{72, 0, 80, 16}   // HIGH SCORE
	HudP2     = Rect{152, 0, 72, 16}  // 2UP and score
	HudCredit = Rect{0, 248, 88, 8}   // CREDIT n
	HudLives  = Rect{88, 248, 56, 8}  // reserve pigs
	HudRound  = Rect{144, 248, 80, 8} // ROUND n
)

// Top and bottom of the free space in each bar, for the stats.
const (
	LeftTop, LeftBottom   = 26, LandH - 42
	RightTop, RightBottom = 46, LandH - 44
)

// Landscape builds the widescreen picture. hud is the upright picture
// without sprites, which the read-outs are lifted from.
// The read-outs sit on the field's blue sky; in the bars that colour is
// dropped so the text stands on black like everything else there.
func Landscape(dst, up, hud *image.RGBA) {
	frame(dst, up)
	l1, r0 := SideW-1, RightX+1
	keyBlit(dst, hud, HudP1, 0, 4, 0, l1)
	keyBlit(dst, hud, HudLives, 6, LandH-32, 0, l1)
	keyBlit(dst, hud, HudHigh, RightX+3, 4, r0, LandW)
	keyBlit(dst, hud, HudP2, RightX-6, 24, r0, LandW)
	keyBlit(dst, hud, HudCredit, RightX+1, LandH-34, r0, LandW)
	keyBlit(dst, hud, HudRound, RightX+3, LandH-20, r0, LandW)
	dividers(dst)
}

// keyBlit is clipBlit with the piece's background (its most common colour)
// turned black.
func keyBlit(dst, src *image.RGBA, r Rect, dx, dy, x0, x1 int) {
	count := map[color.RGBA]int{}
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			count[src.RGBAAt(x, y)]++
		}
	}
	var key color.RGBA
	best := -1
	for c, n := range count {
		if n > best {
			key, best = c, n
		}
	}
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			px := dx + x
			if px < x0 || px >= x1 {
				continue
			}
			c := src.RGBAAt(r.X+x, r.Y+y)
			if c == key {
				c = black
			}
			dst.SetRGBA(px, dy+y, c)
		}
	}
}

// Rect is a rectangle in pixels.
type Rect struct{ X, Y, W, H int }

// Fill paints a rectangle.
func Fill(dst *image.RGBA, r Rect, c color.RGBA) {
	for y := r.Y; y < r.Y+r.H; y++ {
		o := dst.PixOffset(r.X, y)
		for x := 0; x < r.W; x++ {
			dst.Pix[o+4*x], dst.Pix[o+4*x+1], dst.Pix[o+4*x+2], dst.Pix[o+4*x+3] = c.R, c.G, c.B, c.A
		}
	}
}

// Blit copies src rectangle r to (dx, dy) in dst.
func Blit(dst, src *image.RGBA, r Rect, dx, dy int) {
	for y := 0; y < r.H; y++ {
		so := src.PixOffset(r.X, r.Y+y)
		do := dst.PixOffset(dx, dy+y)
		copy(dst.Pix[do:do+r.W*4], src.Pix[so:so+r.W*4])
	}
}

// clipBlit copies src rectangle r to (dx, dy), keeping it inside the bar
// x0 .. x1-1.
func clipBlit(dst, src *image.RGBA, r Rect, dx, dy, x0, x1 int) {
	if dx < x0 {
		r.X += x0 - dx
		r.W -= x0 - dx
		dx = x0
	}
	if dx+r.W > x1 {
		r.W = x1 - dx
	}
	if r.W > 0 {
		Blit(dst, src, r, dx, dy)
	}
}

var (
	black   = color.RGBA{0, 0, 0, 255}
	divider = color.RGBA{30, 40, 90, 255}
)

// frame clears the canvas, places the play field and draws the dividers'
// background; the caller adds the read-outs, then dividers().
func frame(dst, up *image.RGBA) {
	Fill(dst, Rect{0, 0, LandW, LandH}, black)
	Blit(dst, up, Rect{0, FieldTop, ScreenW, FieldH}, SideW, FieldY)
}

func dividers(dst *image.RGBA) {
	Fill(dst, Rect{SideW - 1, 0, 1, LandH}, divider)
	Fill(dst, Rect{RightX, 0, 1, LandH}, divider)
}
