// Package video lays Kicker's picture out for the window: the original
// upright screen, or the widescreen layout that moves the read-outs from the
// top of the tube into the side bars, with the Kicker+ stats.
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

// Widescreen: the 224 x 216 play field (upright rows 32..247, below the
// four fixed status rows) in the middle of a 384 x 216 (16:9) canvas, with
// an 80 pixel bar either side.
const (
	LandW    = 384
	LandH    = 216
	SideW    = 80
	FieldTop = 32
	FieldH   = 216
	FieldY   = 0
	RightX   = SideW + ScreenW
)

// HUD pieces of the upright picture.
var (
	HudScore  = Rect{0, 0, 72, 8}   // 1P / 2P score
	HudHigh   = Rect{72, 0, 80, 8}  // HI and the high score
	HudStep   = Rect{152, 8, 64, 8} // STEP n
	HudLives  = Rect{0, 8, 56, 24}  // reserve Lees
	HudDamage = Rect{68, 8, 84, 24} // the foe's face and DAMAGE 1 2 3 OUT
)

// Top and bottom of the free space in each bar, for the stats.
const (
	LeftTop, LeftBottom   = 42, LandH - 24
	RightTop, RightBottom = 62, LandH - 6
)

// Landscape builds the widescreen picture. hud is the upright picture
// without sprites, which the read-outs are lifted from.
func Landscape(dst, up, hud *image.RGBA) {
	frame(dst, up)
	l1, r0 := SideW-1, RightX+1
	clipBlit(dst, hud, HudScore, 2, 4, 0, l1)
	clipBlit(dst, hud, HudLives, 4, 14, 0, l1)
	clipBlit(dst, hud, HudHigh, RightX-2, 4, r0, LandW)
	clipBlit(dst, hud, HudStep, RightX+4, 16, r0, LandW)
	clipBlit(dst, hud, HudDamage, RightX-1, 26, r0, LandW)
	dividers(dst)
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
