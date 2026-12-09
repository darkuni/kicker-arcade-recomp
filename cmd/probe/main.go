// probe is a development tool: it runs Kicker headless and prints a PC
// histogram and disassembly, or RAM snapshots for finding the stats.
package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"

	"github.com/darkuni/kicker-arcade-recomp/internal/assets"
	"github.com/darkuni/kicker-arcade-recomp/internal/board"
	"github.com/darkuni/kicker-arcade-recomp/internal/m6809"
)

func main() {
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b := board.New(r)
	mode := os.Args[2]
	switch mode {
	case "pc": // probe zip pc frames
		n, _ := strconv.Atoi(os.Args[3])
		for i := 0; i < n; i++ {
			b.RunFrame()
		}
		hist := map[uint16]int{}
		b.Hook = func(pc uint16) { hist[pc]++ }
		b.RunFrame()
		type kv struct {
			pc uint16
			n  int
		}
		var l []kv
		for k, v := range hist {
			l = append(l, kv{k, v})
		}
		sort.Slice(l, func(i, j int) bool { return l[i].n > l[j].n })
		fmt.Printf("CC %02x\n", b.CPU.CC)
		for _, e := range l[:min(200, len(l))] {
			fmt.Printf("%04x %d\n", e.pc, e.n)
		}
	case "ram": // probe zip ram frame...: scripted game, RAM at each frame
		coin := 700
		if os.Getenv("NOCOIN") != "" {
			coin = 1 << 30
		}
		frame := 0
		for _, a := range os.Args[3:] {
			want, _ := strconv.Atoi(a)
			for ; frame < want; frame++ {
				b.System, b.P1 = 0xff, 0xff
				switch {
				case frame >= coin && frame < coin+4:
					b.System &^= board.SysCoin1
				case frame >= coin+30 && frame < coin+34:
					b.System &^= board.SysStart1
				}
				if frame > coin+60 {
					if frame%20 < 3 {
						b.P1 &^= board.JoyKick
					}
					if frame%90 < 3 {
						b.P1 &^= board.JoyJump
					}
					if frame%300 < 150 {
						b.P1 &^= board.JoyLeft
					} else {
						b.P1 &^= board.JoyRight
					}
				}
				if os.Getenv("HOLDLIVES") != "" && frame > 800 {
					b.SpriteRAM[0][0x278] = 3
				}
				b.RunFrame()
			}
			fmt.Printf("F%d ", frame)
			for i := 0; i < 0x400; i++ {
				fmt.Printf("%02x", b.SpriteRAM[0][i])
			}
			for i := 0; i < 0x400; i++ {
				fmt.Printf("%02x", b.SpriteRAM[1][i])
			}
			fmt.Println()
		}
	case "dis": // probe zip dis addr count
		a, _ := strconv.ParseUint(os.Args[3], 16, 16)
		n, _ := strconv.Atoi(os.Args[4])
		pc := uint16(a)
		for i := 0; i < n; i++ {
			s, l := m6809.Disasm(func(x uint16) byte { return b.ROM.Main[x] }, pc)
			fmt.Printf("%04x  %s\n", pc, s)
			pc += uint16(l)
		}
	}
}
