// Package stats is Pooyan+: it watches the game and keeps statistics for the
// widescreen side bars (this game and all time).
package stats

import (
	"encoding/json"
	"os"

	"github.com/darkuni/pooyan-arcade-recomp/internal/board"
)

// RAM the tracker reads (offsets into work RAM at 0x8800).
const (
	ramPlaying    = 0x006 // 1 in a game, 0 in the attract demo
	ramScore      = 0x0a2 // player 1 score, 3 bytes BCD, high byte first
	ramWolvesLeft = 0x101 // wolves still to beat in the round
	soundArrow    = 0x01  // the sound command for an arrow shot
)

// Counts are totals for this game or for all time.
type Counts struct {
	Games     int
	Arrows    int
	Wolves    int
	BestScore int
	BestAcc   int // best accuracy, per mille (games of 20 arrows or more)
}

// Tracker follows the game.
type Tracker struct {
	b          *board.Board
	Active     bool // a real (not attract-mode) game is running
	Game       Counts
	Life       Counts
	Score      int
	WolvesLeft int
	Dirty      bool // Life changed and should be saved
	prevLeft   int
}

// New makes a tracker.
func New() *Tracker { return &Tracker{} }

// Attach hooks the tracker onto a board (again after a new board).
func (t *Tracker) Attach(b *board.Board) {
	t.b = b
	b.OnSound = t.onSound
}

func (t *Tracker) onSound(cmd byte) {
	if t.Active && cmd == soundArrow {
		t.Game.Arrows++
		t.Life.Arrows++
		t.Dirty = true
	}
}

func bcd(b byte) int { return int(b>>4)*10 + int(b&15) }

// Frame updates the tracker once per frame.
func (t *Tracker) Frame() {
	if t.b == nil {
		return
	}
	r := &t.b.RAM
	playing := r[ramPlaying] == 1
	if playing && !t.Active {
		t.Game = Counts{}
		t.Life.Games++
		t.Dirty = true
		t.prevLeft = int(r[ramWolvesLeft])
	}
	if !playing && t.Active {
		t.endGame()
	}
	t.Active = playing
	if !playing {
		return
	}
	t.Score = bcd(r[ramScore])*10000 + bcd(r[ramScore+1])*100 + bcd(r[ramScore+2])
	left := int(r[ramWolvesLeft])
	if d := t.prevLeft - left; d > 0 && d <= 4 {
		t.Game.Wolves += d
		t.Life.Wolves += d
		t.Dirty = true
	}
	t.prevLeft = left
	t.WolvesLeft = left
	if t.Score > t.Game.BestScore {
		t.Game.BestScore = t.Score
	}
	if t.Score > t.Life.BestScore {
		t.Life.BestScore = t.Score
		t.Dirty = true
	}
}

func (t *Tracker) endGame() {
	if t.Game.Arrows >= 20 {
		if acc := Accuracy(t.Game); acc > t.Life.BestAcc {
			t.Life.BestAcc = acc
			t.Dirty = true
		}
	}
}

// Accuracy is wolves beaten per arrow, per mille (capped at 100%: the meat
// can take out several at once).
func Accuracy(c Counts) int {
	if c.Arrows == 0 {
		return 0
	}
	return min(1000, c.Wolves*1000/c.Arrows)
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
