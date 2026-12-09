package cabinet

import (
	"os"
	"testing"

	"github.com/darkuni/kicker-arcade-recomp/internal/achieve"
	"github.com/darkuni/kicker-arcade-recomp/internal/assets"
	"github.com/darkuni/kicker-arcade-recomp/internal/board"
	"github.com/darkuni/kicker-arcade-recomp/internal/stats"
)

// TestAchievementsPlay runs a scripted game (lives held) and
// lists what unlocks, and when. ROM: $ROM_ZIP.
func TestAchievementsPlay(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	b := board.New(r)
	a := &Cabinet{b: b, tr: stats.New()}
	a.tr.Attach(b)
	a.ach = achieve.New(achievementGame, achievementList, nil)
	for f := 0; f < 35000; f++ {
		b.System, b.P1 = 0xff, 0xff
		switch {
		case f >= 700 && f < 704:
			b.System &^= board.SysCoin1
		case f >= 730 && f < 734:
			b.System &^= board.SysStart1
		}
		if f > 760 {
			if f%20 < 3 {
				b.P1 &^= board.JoyKick
			}
			if f%90 < 3 {
				b.P1 &^= board.JoyJump
			}
			if f%300 < 150 {
				b.P1 &^= board.JoyLeft
			} else {
				b.P1 &^= board.JoyRight
			}
		}
		if f > 800 && f < 33000 {
			b.SpriteRAM[0][0x278] = 3
		}
		b.RunFrame()
		b.DrainSamples()
		a.tr.Frame()
		before := map[int]bool{}
		for _, d := range achievementList {
			before[d.ID] = a.ach.Has(d.ID)
		}
		a.updateAchievements()
		for _, d := range achievementList {
			if a.ach.Has(d.ID) && !before[d.ID] {
				t.Logf("frame %5d score %6d: %s", f, a.tr.Score, d.Title)
			}
		}
	}
	g, n, gp, np := a.ach.Count()
	t.Logf("%d / %d achievements, %d / %d points", g, n, gp, np)
}
