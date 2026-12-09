// Package board is Konami's GX477 PCB (Kicker / Shao-lin's Road): a 6809 at
// 1.536 MHz, a 32 x 32 tile map whose right 28 columns scroll together,
// 24 sprites, colour PROMs with eight palette banks, and two SN76489A sound
// chips the CPU writes directly.
package board

import (
	"github.com/darkuni/kicker-arcade-recomp/internal/assets"
	"github.com/darkuni/kicker-arcade-recomp/internal/m6809"
	"github.com/darkuni/kicker-arcade-recomp/internal/sn76489"
)

// Timing: an 18.432 MHz crystal; 6.144 MHz pixel clock, 384 x 264 pixels a
// frame (60.606 Hz); the CPU at 18.432 / 12.
const (
	CPUHz       = 1536000
	LinesPerFrm = 264
	CyclesPerLn = 96
	FrameHz     = 6144000.0 / (384 * 264)
	vblankLine  = 240
)

// SYSTEM / P1 bits (active low).
const (
	SysCoin1  = 0x01
	SysCoin2  = 0x02
	SysSvc    = 0x04
	SysStart1 = 0x08
	SysStart2 = 0x10
	JoyLeft   = 0x01
	JoyRight  = 0x02
	JoyUp     = 0x04
	JoyDown   = 0x08
	JoyKick   = 0x10 // button 1
	JoyJump   = 0x20 // button 2
)

// Board is the whole machine.
type Board struct {
	ROM *assets.ROMs
	CPU m6809.CPU
	SN  [2]*sn76489.Chip

	SpriteRAM [2][0x400]byte // 2800 and 3000: sprites and the work RAM
	ColorRAM  [0x400]byte
	VideoRAM  [0x400]byte

	System, P1, P2   byte // inputs, active low
	DSW1, DSW2, DSW3 byte

	nmiEnable byte
	irq       bool
	PalBank   byte
	Scroll    byte
	Flip      bool
	line      int

	snd sound

	Hook    func(pc uint16)
	OnWrite func(a uint16, v byte) // writes to work RAM (for the stats)
	Frames  uint64

	frame  uint64
	irqVec uint16
}

// Factory DIP settings (MAME's defaults).
const (
	DefaultDSW1 = 0xff
	DefaultDSW2 = 0x5a
	DefaultDSW3 = 0xff
)

// New builds the board around a ROM set and powers it on.
func New(r *assets.ROMs) *Board {
	b := &Board{ROM: r, DSW1: DefaultDSW1, DSW2: DefaultDSW2, DSW3: DefaultDSW3}
	b.System, b.P1, b.P2 = 0xff, 0xff, 0xff
	b.CPU.Bus = bus{b}
	b.irqVec = uint16(r.Main[0xfff8])<<8 | uint16(r.Main[0xfff9])
	b.SN[0], b.SN[1] = sn76489.New(), sn76489.New()
	b.snd.setRate(SampleRate)
	b.Reset()
	return b
}

// Reset is the PCB reset: the CPU restarts, RAM keeps its contents.
func (b *Board) Reset() {
	b.nmiEnable = 0
	b.irq = false
	b.CPU.IRQ = false
	b.CPU.Reset()
	b.frame = b.CPU.Cycles
}

// PowerOn clears every RAM as well.
func (b *Board) PowerOn() {
	b.SpriteRAM = [2][0x400]byte{}
	b.ColorRAM = [0x400]byte{}
	b.VideoRAM = [0x400]byte{}
	b.SN[0].Reset()
	b.SN[1].Reset()
	b.Reset()
}

// RunFrame runs one video frame (264 lines).
func (b *Board) RunFrame() {
	start := b.frame
	for line := 0; line < LinesPerFrm; line++ {
		b.line = line
		if line == vblankLine {
			b.irq = true // HOLD_LINE: until the CPU takes it
		}
		if line&0x1f == 0x10 && b.nmiEnable&0x02 != 0 {
			b.CPU.SetNMI(true)
			b.CPU.SetNMI(false)
		}
		target := start + uint64(line+1)*CyclesPerLn
		for b.CPU.Cycles < target {
			if b.Hook != nil {
				b.Hook(b.CPU.PC)
			}
			b.CPU.IRQ = b.irq
			before := b.CPU.Cycles
			b.CPU.Step()
			// the IRQ is acknowledged when the CPU vectors to it (an NMI in
			// the same instant goes first and leaves it pending)
			if b.irq && b.CPU.PC == b.irqVec && b.CPU.CC&m6809.CC_I != 0 {
				b.irq = false
				b.CPU.IRQ = false
			}
			b.snd.run(b, int(b.CPU.Cycles-before))
		}
	}
	b.frame = start + LinesPerFrm*CyclesPerLn
	b.Frames++
}

type bus struct{ b *Board }

func (m bus) Read(a uint16) byte {
	b := m.b
	switch {
	case a >= 0x6000:
		return b.ROM.Main[a]
	case a >= 0x4000:
		return b.ROM.Main[a] // the program checks for an extra ROM here
	case a >= 0x3c00:
		return b.VideoRAM[a&0x3ff]
	case a >= 0x3800:
		return b.ColorRAM[a&0x3ff]
	case a >= 0x3000 && a < 0x3400:
		return b.SpriteRAM[1][a&0x3ff]
	case a >= 0x2800 && a < 0x2c00:
		return b.SpriteRAM[0][a&0x3ff]
	case a >= 0x0200 && a < 0x0300:
		return byte(b.line)
	case a == 0x0500:
		return b.DSW2
	case a == 0x0600:
		return b.DSW3
	case a == 0x0700:
		return b.System
	case a == 0x0701:
		return b.P1
	case a == 0x0702:
		return b.P2
	case a == 0x0703:
		return b.DSW1
	}
	return 0xff
}

func (m bus) Write(a uint16, v byte) {
	b := m.b
	switch {
	case a >= 0x4000:
	case a >= 0x3c00:
		b.VideoRAM[a&0x3ff] = v
	case a >= 0x3800:
		b.ColorRAM[a&0x3ff] = v
	case a >= 0x3000 && a < 0x3400:
		b.SpriteRAM[1][a&0x3ff] = v
		if b.OnWrite != nil {
			b.OnWrite(a, v)
		}
	case a >= 0x2800 && a < 0x2c00:
		b.SpriteRAM[0][a&0x3ff] = v
		if b.OnWrite != nil {
			b.OnWrite(a, v)
		}
	case a == 0x0000:
		b.nmiEnable = v
		b.Flip = v&1 != 0
	case a == 0x0300:
		b.snd.sync(b)
		b.SN[0].Write(v)
	case a == 0x0400:
		b.snd.sync(b)
		b.SN[1].Write(v)
	case a == 0x1800:
		b.PalBank = v & 7
	case a == 0x2000:
		b.Scroll = v
	}
}
