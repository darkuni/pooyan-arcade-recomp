package cabinet

import (
	"github.com/darkuni/pooyan-arcade-recomp/internal/achieve"
	"github.com/darkuni/pooyan-arcade-recomp/internal/board"
)

// Pooyan's achievements follow the RetroAchievements arcade set (23
// achievements by KloggMonkey, played on the 3-lives setting). The two
// score achievements are that set's; the rest of its list could not be
// read when this was written (its meat and fruit bonus-round achievements
// need RAM work still to do), so the others here are written in its style.
const achievementGame = "pooyan"

var achievementList = []achieve.Def{
	{ID: 1, Title: "Points!", Desc: "Score 75k points", Points: 10},
	{ID: 2, Title: "More Points!", Desc: "Score 150k points", Points: 25},
	{ID: 3, Title: "Rescue Begins", Desc: "Clear a round", Points: 3, Kind: "progression"},
	{ID: 4, Title: "Up and Over", Desc: "Clear 2 rounds", Points: 5, Kind: "progression"},
	{ID: 5, Title: "Family Reunion", Desc: "Clear 4 rounds", Points: 10, Kind: "progression"},
	{ID: 6, Title: "Mama Knows Best", Desc: "Clear 6 rounds", Points: 25, Kind: "progression"},
	{ID: 7, Title: "Not a Hair on My Chinny Chin Chin", Desc: "Clear a round without losing a life", Points: 10},
	{ID: 8, Title: "Hundred Wolf Night", Desc: "Beat 100 wolves in one game", Points: 10},
	{ID: 9, Title: "Straight Shooter", Desc: "Clear a round with 20+ arrows and 75% accuracy", Points: 10},
}

// RAM (work RAM at 0x8800).
const (
	ramRound = 0x107 // rounds cleared
	ramLives = 0x108 // lives
)

type achRun struct {
	frames           int
	round0, round    int
	lives            int
	died             bool // since the round began
	arrows0, wolves0 int  // at the round's start
}

// stockDIPs: lives, bonus and difficulty at the factory setting (coinage,
// cabinet and demo sounds don't change the game).
func (a *Cabinet) stockDIPs() (bool, string) {
	if a.b.DSW1&0x7b != board.DefaultDSW1&0x7b {
		return false, "ACHIEVEMENTS NEED FACTORY DIP SWITCHES"
	}
	return true, ""
}

func (a *Cabinet) checkAchievements() {
	r := &a.b.RAM
	round, lives := int(r[ramRound]), int(r[ramLives])
	g := a.tr.Game
	if a.run.frames == 0 {
		a.run = achRun{round0: round, round: round, lives: lives, arrows0: g.Arrows, wolves0: g.Wolves}
	}
	a.run.frames++
	if lives < a.run.lives {
		a.run.died = true
	}
	a.run.lives = lives
	if round > a.run.round { // a round was cleared
		if !a.run.died && a.run.frames > 60 {
			a.ach.Unlock(7)
		}
		if arrows := g.Arrows - a.run.arrows0; arrows >= 20 && (g.Wolves-a.run.wolves0)*100 >= arrows*75 {
			a.ach.Unlock(9)
		}
		a.run.round, a.run.died = round, false
		a.run.arrows0, a.run.wolves0 = g.Arrows, g.Wolves
	}
	switch n := a.run.round - a.run.round0; {
	case n >= 6:
		a.ach.Unlock(6)
		fallthrough
	case n >= 4:
		a.ach.Unlock(5)
		fallthrough
	case n >= 2:
		a.ach.Unlock(4)
		fallthrough
	case n >= 1:
		a.ach.Unlock(3)
	}
	if g.Wolves >= 100 {
		a.ach.Unlock(8)
	}
	switch s := a.tr.Score; {
	case s >= 150000:
		a.ach.Unlock(2)
		fallthrough
	case s >= 75000:
		a.ach.Unlock(1)
	}
}
