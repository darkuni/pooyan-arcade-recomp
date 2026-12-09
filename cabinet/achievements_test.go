package cabinet

import (
	"os"
	"testing"

	"github.com/darkuni/pooyan-arcade-recomp/internal/achieve"
	"github.com/darkuni/pooyan-arcade-recomp/internal/assets"
	"github.com/darkuni/pooyan-arcade-recomp/internal/board"
	"github.com/darkuni/pooyan-arcade-recomp/internal/stats"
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
	for f := 0; f < 30000; f++ {
		b.In0, b.In1 = 0xff, 0xff
		switch {
		case f >= 100 && f < 104:
			b.In0 &^= board.In0Coin1
		case f >= 130 && f < 134:
			b.In0 &^= board.In0Start1
		}
		if f > 200 {
			if f%20 < 3 {
				b.In1 &^= board.JoyFire
			}
			if f%240 < 120 {
				b.In1 &^= board.JoyDown
			} else {
				b.In1 &^= board.JoyUp
			}
		}
		if f < 28000 && f%2000 != 0 {
			b.RAM[0x108] = 3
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
