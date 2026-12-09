package board

import (
	"image"
	"image/color"
)

// The picture: a 32 x 32 map of 8 x 8 tiles (the left four columns fixed,
// the rest scrolling vertically together) and 24 16 x 16 sprites, on a
// 256 x 256 raster of which lines 16..239 are shown. The monitor is turned
// 90 degrees: the player sees it 224 wide and 256 tall.
const (
	RawW    = 256
	RawH    = 224
	ScreenW = RawH
	ScreenH = RawW
	firstLn = 16
)

// Gfx is the decoded graphics and colours.
type Gfx struct {
	Tiles   [512][64]byte
	Sprites [256][256]byte
	Palette [256]color.RGBA // the three colour PROMs
	CharLUT [256]byte       // colour*16 + pixel -> low nibble of the colour
	SprLUT  [256]byte
}

func bit(r []byte, n int) byte { return r[n>>3] >> (7 - uint(n&7)) & 1 }

// decode reads 4-plane Konami graphics: planes {half+4, half, 4, 0}.
func decode(r []byte, size int) [][]byte {
	half := len(r) * 8 / 2
	planes := [4]int{half + 4, half, 4, 0}
	var xo, yo []int
	for i := 0; i < size/4; i++ {
		for j := 0; j < 4; j++ {
			xo = append(xo, i*64+j)
		}
	}
	for y := 0; y < 8; y++ {
		yo = append(yo, y*8)
	}
	if size == 16 {
		for y := 0; y < 8; y++ {
			yo = append(yo, 256+y*8)
		}
	}
	inc := size * size * 2
	out := make([][]byte, half/inc)
	for c := range out {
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

// weights is MAME's compute_resistor_weights for outputs into 470 ohm,
// scaled so all resistors on gives 255.
func weights(rs []float64) []float64 {
	w := make([]float64, len(rs))
	sum := 0.0
	for i := range rs {
		g := 1 / 470.0
		for j, r := range rs {
			if j != i {
				g += 1 / r
			}
		}
		r0 := 1 / g
		w[i] = r0 / (r0 + rs[i])
		sum += w[i]
	}
	for i := range w {
		w[i] *= 255 / sum
	}
	return w
}

// NewGfx decodes the graphics ROMs and colour PROMs.
func NewGfx(tiles, sprites, prom []byte) *Gfx {
	g := &Gfx{}
	for i, t := range decode(tiles, 8) {
		copy(g.Tiles[i][:], t)
	}
	for i, s := range decode(sprites, 16) {
		copy(g.Sprites[i][:], s)
	}
	w := weights([]float64{2200, 1000, 470, 220})
	gun := func(v byte) uint8 {
		f := 0.0
		for n := 0; n < 4; n++ {
			if v>>n&1 != 0 {
				f += w[n]
			}
		}
		return uint8(f + 0.5)
	}
	for i := 0; i < 256; i++ {
		g.Palette[i] = color.RGBA{gun(prom[i]), gun(prom[0x100+i]), gun(prom[0x200+i]), 255}
		g.CharLUT[i] = prom[0x300+i] & 0x0f
		g.SprLUT[i] = prom[0x400+i] & 0x0f
	}
	return g
}

// Render draws the frame into dst (RawW x RawH, unrotated).
func (b *Board) Render(g *Gfx, dst *image.RGBA) { b.render(g, dst, false) }

// RenderHUD draws the frame without sprites (and anything else that moves
// over the read-outs), for lifting the HUD into the side bars.
func (b *Board) RenderHUD(g *Gfx, dst *image.RGBA) { b.render(g, dst, true) }

func (b *Board) render(g *Gfx, dst *image.RGBA, hud bool) {
	bank := int(b.PalBank) << 5
	for y := 0; y < RawH; y++ {
		line := y + firstLn
		o := dst.PixOffset(0, y)
		for col := 0; col < 32; col++ {
			ty := line
			if col >= 4 {
				ty = (line + int(b.Scroll) + 1) & 0xff
			}
			i := (ty>>3)*32 + col
			attr := b.ColorRAM[i]
			code := int(b.VideoRAM[i]) | int(attr&0x40)<<2
			row := ty & 7
			if attr&0x20 != 0 {
				row = 7 - row
			}
			t := &g.Tiles[code]
			lut := int(attr&0x0f) * 16
			for x := 0; x < 8; x++ {
				c := g.Palette[bank|0x10|int(g.CharLUT[lut+int(t[row*8+x])])]
				q := dst.Pix[o+4*(col*8+x):]
				q[0], q[1], q[2], q[3] = c.R, c.G, c.B, 255
			}
		}
	}
	if hud {
		return
	}
	s0, s1 := &b.SpriteRAM[0], &b.SpriteRAM[1]
	for offs := 23 * 2; offs >= 0; offs -= 2 {
		code := int(s1[offs+1])
		lut := int(s0[offs]&0x0f) * 16
		fx := s0[offs]&0x40 == 0
		fy := s0[offs]&0x80 != 0
		sx := int(s1[offs])
		sy := 241 - int(s0[offs+1])
		spr := &g.Sprites[code]
		for y := 0; y < 16; y++ {
			py := sy + y - firstLn
			if py < 0 || py >= RawH {
				continue
			}
			ty := y
			if fy {
				ty = 15 - y
			}
			for x := 0; x < 16; x++ {
				px := sx + x
				if px >= RawW {
					break
				}
				tx := x
				if fx {
					tx = 15 - x
				}
				n := g.SprLUT[lut+int(spr[ty*16+tx])]
				if n == 0 {
					continue
				}
				c := g.Palette[bank|int(n)]
				o := dst.PixOffset(px, py)
				dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = c.R, c.G, c.B, 255
			}
		}
	}
}

// Rotate turns the raw frame the way the monitor shows it (90 degrees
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
