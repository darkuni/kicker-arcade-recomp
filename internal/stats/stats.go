// Package stats is Kicker+: it watches the game and keeps statistics for
// the widescreen side bars (this game and all time).
package stats

import (
	"encoding/json"
	"os"

	"github.com/darkuni/kicker-arcade-recomp/internal/board"
)

// RAM the tracker reads: the game keeps its variables in the direct page at
// 0x2a00 (sprite RAM bank 0, offset 0x200).
const (
	ramMode    = 0x202 // 2 title / game, 1 attract demo
	ramPlayers = 0x21e // players in the game (1 or 2) while one is running
	ramScore   = 0x282 // player 1 score, 3 bytes BCD, high byte first
)

// Counts are totals for this game or for all time.
type Counts struct {
	Games     int
	Kicks     int
	Jumps     int
	Foes      int // score awards: foes beaten (and the odd bonus)
	BestScore int
	BestFoes  int // most foes in one game
}

// Tracker follows the game.
type Tracker struct {
	b      *board.Board
	Active bool // a real (not attract-mode) game is running
	Game   Counts
	Life   Counts
	Score  int
	Dirty  bool // Life changed and should be saved
	prevP1 byte
}

// New makes a tracker.
func New() *Tracker { return &Tracker{} }

// Attach hooks the tracker onto a board (again after a new board).
func (t *Tracker) Attach(b *board.Board) { t.b = b }

func bcd(b byte) int { return int(b>>4)*10 + int(b&15) }

// Frame updates the tracker once per frame, after the board ran it.
func (t *Tracker) Frame() {
	if t.b == nil {
		return
	}
	r := &t.b.SpriteRAM[0]
	pl := r[ramPlayers]
	playing := r[ramMode] == 2 && (pl == 1 || pl == 2)
	if playing && !t.Active {
		t.Game = Counts{}
		t.Score = 0
		t.Life.Games++
		t.Dirty = true
	}
	t.Active = playing
	p1 := t.b.P1
	pressed := t.prevP1 &^ p1 // bits that went low this frame
	t.prevP1 = p1
	if !playing {
		return
	}
	if pressed&board.JoyKick != 0 {
		t.Game.Kicks++
		t.Life.Kicks++
		t.Dirty = true
	}
	if pressed&board.JoyJump != 0 {
		t.Game.Jumps++
		t.Life.Jumps++
		t.Dirty = true
	}
	score := bcd(r[ramScore])*10000 + bcd(r[ramScore+1])*100 + bcd(r[ramScore+2])
	if d := score - t.Score; d > 0 && d < 20000 {
		t.Game.Foes++
		t.Life.Foes++
		t.Dirty = true
		if t.Game.Foes > t.Life.BestFoes {
			t.Life.BestFoes = t.Game.Foes
		}
	}
	t.Score = score
	if t.Score > t.Game.BestScore {
		t.Game.BestScore = t.Score
	}
	if t.Score > t.Life.BestScore {
		t.Life.BestScore = t.Score
		t.Dirty = true
	}
}

// HitRate is foes beaten per kick, per mille.
func HitRate(c Counts) int {
	if c.Kicks > 0 {
		return min(1000, c.Foes*1000/c.Kicks)
	}
	return 0
}

// Save writes the all-time counts.
func (t *Tracker) Save(file string) error {
	d, err := json.MarshalIndent(t.Life, "", " ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(file, d, 0o644); err != nil {
		return err
	}
	t.Dirty = false
	return nil
}

// Load reads the all-time counts.
func (t *Tracker) Load(file string) {
	if d, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(d, &t.Life)
	}
}
