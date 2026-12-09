package cabinet

import (
	"github.com/darkuni/kicker-arcade-recomp/internal/achieve"
	"github.com/darkuni/kicker-arcade-recomp/internal/board"
)

// RetroAchievements lists Shao-Lin's Road but has no achievements for it
// yet; this set is written in RA's style, on default settings. Score goals
// follow the Arcade Archives release's (30k / 60k / 90k).
const achievementGame = "kicker"

var achievementList = []achieve.Def{
	{ID: 1, Title: "First Step", Desc: "Defeat the first boss and clear step 1", Points: 5, Kind: "progression"},
	{ID: 2, Title: "Three Steps Up", Desc: "Clear step 3", Points: 10, Kind: "progression"},
	{ID: 3, Title: "Road Warrior", Desc: "Clear step 5", Points: 25, Kind: "progression"},
	{ID: 4, Title: "Iron Body", Desc: "Clear step 1 without losing a life", Points: 10},
	{ID: 5, Title: "Untouchable", Desc: "Clear steps 1 to 3 without losing a life", Points: 25},
	{ID: 6, Title: "Kicker", Desc: "Score 30,000 points", Points: 5},
	{ID: 7, Title: "High Kicker", Desc: "Score 60,000 points", Points: 10},
	{ID: 8, Title: "Grand Master", Desc: "Score 90,000 points", Points: 25},
	{ID: 9, Title: "Twenty Down", Desc: "Beat 20 foes in one game", Points: 5},
	{ID: 10, Title: "Hundred Fists", Desc: "Beat 100 foes in one game", Points: 10},
}

// RAM (the direct page at 0x2a00, sprite RAM bank 0).
const (
	ramLives = 0x278 // lives
	ramSteps = 0x279 // steps cleared
)

type achRun struct {
	frames        int
	lives         int
	died          bool
	steps0, steps int
}

// stockDIPs: lives, bonus and difficulty at the factory setting, service
// mode off (coinage, cabinet, controls and demo sounds don't count).
func (a *Cabinet) stockDIPs() (bool, string) {
	if a.b.DSW2&0x7b != board.DefaultDSW2&0x7b || a.b.DSW3&0x04 == 0 {
		return false, "ACHIEVEMENTS NEED FACTORY DIP SWITCHES"
	}
	return true, ""
}

func (a *Cabinet) checkAchievements() {
	r := &a.b.SpriteRAM[0]
	lives, steps := int(r[ramLives]), int(r[ramSteps])
	if a.run.frames == 0 {
		a.run = achRun{lives: lives, steps0: steps, steps: steps}
	}
	a.run.frames++
	if lives < a.run.lives {
		a.run.died = true
	}
	a.run.lives = lives
	if steps > a.run.steps {
		a.run.steps = steps
		n := steps - a.run.steps0
		if !a.run.died {
			if n >= 1 {
				a.ach.Unlock(4)
			}
			if n >= 3 {
				a.ach.Unlock(5)
			}
		}
	}
	switch n := a.run.steps - a.run.steps0; {
	case n >= 5:
		a.ach.Unlock(3)
		fallthrough
	case n >= 3:
		a.ach.Unlock(2)
		fallthrough
	case n >= 1:
		a.ach.Unlock(1)
	}
	if f := a.tr.Game.Foes; f >= 100 {
		a.ach.Unlock(10)
		a.ach.Unlock(9)
	} else if f >= 20 {
		a.ach.Unlock(9)
	}
	switch s := a.tr.Score; {
	case s >= 90000:
		a.ach.Unlock(8)
		fallthrough
	case s >= 60000:
		a.ach.Unlock(7)
		fallthrough
	case s >= 30000:
		a.ach.Unlock(6)
	}
}
