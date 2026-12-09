package cabinet

import (
	"github.com/darkuni/pooyan-arcade-recomp/internal/achieve"
	"github.com/darkuni/pooyan-arcade-recomp/internal/board"
)

// Pooyan's achievements are the RetroAchievements arcade set (23
// achievements, 300 points, by KloggMonkey), which plays on the 3-lives
// setting: the same titles, descriptions, points and order.
const achievementGame = "pooyan"

var achievementList = []achieve.Def{
	{ID: 1, Title: "Points!", Desc: "Score 75k points", Points: 10},
	{ID: 2, Title: "More Points!", Desc: "Score 150k points", Points: 25},
	{ID: 3, Title: "Saved the Bacon I", Desc: "Complete round 2", Points: 5, Kind: "progression"},
	{ID: 4, Title: "Saved the Bacon II", Desc: "Complete round 4", Points: 10, Kind: "progression"},
	{ID: 5, Title: "Saved the Bacon III", Desc: "Complete round 6", Points: 25, Kind: "progression"},
	{ID: 6, Title: "Saved the Bacon IV", Desc: "Complete round 8", Points: 25, Kind: "progression"},
	{ID: 7, Title: "Saved the Bacon V", Desc: "Complete round 10", Points: 50, Kind: "win"},
	{ID: 8, Title: "Meat Miser Bonus 9000", Desc: "Take out 15 wolves with 5 meat in the bonus round and score 9000", Points: 10},
	{ID: 9, Title: "Fruit Fanatic Bonus", Desc: "Get a perfect score on the 1st fruit bonus round", Points: 10},
	{ID: 10, Title: "Ladder Wolf Pack", Desc: "Complete a tree round with the ladder full of wolves", Points: 5},
	{ID: 11, Title: "Impending Doom", Desc: "Complete a cliff round with the rock at the end of the ledge", Points: 5},
	{ID: 12, Title: "Ladderific", Desc: "Complete a tree level with no wolves on the ladder", Points: 5},
	{ID: 13, Title: "Rock Solid", Desc: "Complete a rock level with no wolves on the ledge", Points: 5},
	{ID: 14, Title: "Wolfgang Chuck I", Desc: "Use the meat to take out 5 wolves in one shot in a non-bonus stage", Points: 5},
	{ID: 15, Title: "Wolfgang Chuck II", Desc: "Use the meat to take out at least 4 wolves in one shot in non-bonus stages 10 times before game over", Points: 10},
	{ID: 16, Title: "Vegetarian I", Desc: "Complete an odd numbered round without using the meat", Points: 10},
	{ID: 17, Title: "Vegetarian II", Desc: "Complete an even numbered round without using the meat", Points: 10},
	{ID: 18, Title: "Piggy Bank", Desc: "Have 3 lives in reserve", Points: 10},
	{ID: 19, Title: "We Have the Meats", Desc: "Collect the meat 25 times before game over, excluding the bonus level", Points: 10},
	{ID: 20, Title: "Rocky Defense", Desc: "Shoot 15 rocks without dying", Points: 10},
	{ID: 21, Title: "Gondola Gong", Desc: "Let 10 rocks hit the gondola in a single life", Points: 10},
	{ID: 22, Title: "Pooyan Tell", Desc: "Shoot 10 fruit in a non-bonus level without dying", Points: 10},
	{ID: 23, Title: "Wolf's Bane", Desc: "Complete rounds 1-4 without missing a wolf", Points: 25},
}

// Memory, from the RetroAchievements set's code notes (their 0x0200-0x09ff
// is work RAM at 0x8800, 0x1200-0x15ff video RAM, 0x0000-0x00ff sprite RAM).
const (
	ramStage     = 0x0ba // 0x72 tree, 0x0b rock, 0x39 meat bonus, 0xce fruit bonus
	ramLeft      = 0x101 // wolves left in the round
	ramOnTop     = 0x102 // wolves on top of the cliff pushing the rock
	ramLives     = 0x108 // lives, the one in play included
	ramLanded    = 0x131 // wolves that got past in a tree round
	ramMeatReady = 0x299 // 1 for a moment when the meat is picked up
	ramGongA     = 0x3fb // 0x5d: a rock bounced off the gondola
	ramGongB     = 0x413
	ramMeatCombo = 0x545 // wolves the thrown meat has taken out
	ramLadder    = 0x718 // wolves on the ladder
	ramFruit     = 0x752 // fruit shot, this life and level
	ramBonusMeat = 0x75d // meat used in the meat bonus round
	ramBonusWolf = 0x75e // wolves shot in the meat bonus round
	vramDone     = 0x0f7 // 0x75 odd (tree) round done, 0x37 even (rock) round done
	ladderFull   = 4
	rockAtEdge   = 8
)

const (
	stTree  = 0x72
	stRock  = 0x0b
	stMeat  = 0x39
	stFruit = 0xce
)

type achRun struct {
	frames    int
	stage     int  // the last settled stage
	inStage   int  // frames since it settled
	left      byte // wolves left in the round last frame
	ladder    byte // wolves on the ladder, and on the cliff top, when the
	onTop     byte // round's last wolf went down
	lives     int
	rounds    int  // rounds completed
	done      byte // the round-complete flag last frame
	meatRound bool // the meat was picked up this round
	missed    bool // a wolf got past in rounds 1-4
	meats     int  // meat picked up this game (not in bonus rounds)
	combo     int  // the meat combo last frame
	chucks    int  // meat throws of 4+ wolves this game
	rocks     int  // rocks shot this life
	rockSpr   [3]byte
	gong      [2]byte
	gongs     int // rocks off the gondola this life
	fruitDone bool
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
	r, v := &a.b.RAM, &a.b.VideoRAM
	run := &a.run
	lives := int(r[ramLives])
	if run.frames == 0 {
		*run = achRun{lives: lives, done: v[vramDone]}
	}
	run.frames++
	switch st := int(r[ramStage]); st {
	case stTree, stRock, stMeat, stFruit:
		if st != run.stage && run.stage == stFruit {
			run.fruitDone = true // the first fruit bonus round is over
		}
		if st != run.stage {
			run.inStage = 0
		}
		run.stage = st
	}
	run.inStage++
	play := run.stage == stTree || run.stage == stRock
	if lives < run.lives { // a life lost
		run.rocks, run.gongs = 0, 0
	}
	run.lives = lives
	if lives >= 4 { // the one in play and 3 in reserve
		a.ach.Unlock(18)
	}

	// during a round
	if play {
		if l := r[ramLeft]; l == 0 && run.left > 0 {
			run.ladder, run.onTop = r[ramLadder], r[ramOnTop]
		}
		run.left = r[ramLeft]
		if run.stage == stTree && r[ramLanded] > 0 || run.stage == stRock && r[ramOnTop] > 0 {
			if run.rounds < 4 {
				run.missed = true
			}
		}
		if r[ramMeatReady] == 1 && !run.meatRound {
			run.meatRound = true
			if run.meats++; run.meats >= 25 {
				a.ach.Unlock(19)
			}
		}
		c := int(r[ramMeatCombo])
		if c >= 5 {
			a.ach.Unlock(14)
		}
		if c >= 4 && run.combo < 4 {
			if run.chucks++; run.chucks >= 10 {
				a.ach.Unlock(15)
			}
		}
		run.combo = c
		if r[ramFruit] >= 10 {
			a.ach.Unlock(22)
		}
	}
	// rocks shot (the explosion sprite) and rocks off the gondola
	for k, off := range []int{0x19, 0x1b, 0x1d} {
		c := a.b.SpriteRAM[0][off]
		if c == 0x37 && run.rockSpr[k] != 0x37 && play {
			if run.rocks++; run.rocks >= 15 {
				a.ach.Unlock(20)
			}
		}
		run.rockSpr[k] = c
	}
	for k, off := range []int{ramGongA, ramGongB} {
		c := r[off]
		if c == 0x5d && run.gong[k] != 0x5d {
			if run.gongs++; run.gongs >= 10 {
				a.ach.Unlock(21)
			}
		}
		run.gong[k] = c
	}

	// bonus rounds
	if run.stage == stMeat && r[ramBonusWolf] >= 15 && r[ramBonusMeat] <= 5 {
		a.ach.Unlock(8)
	}
	// Fruit Fanatic (ID 9) waits on the fruit bonus round's perfect count,
	// which still has to be measured.

	// a round completed
	d := v[vramDone]
	// (the flag is also drawn at the start of a game: only a round that has
	// been played counts)
	if (d == 0x75 && run.stage == stTree || d == 0x37 && run.stage == stRock) && d != run.done && run.inStage > 600 {
		run.rounds++
		tree := d == 0x75
		for _, c := range []struct{ n, id int }{{2, 3}, {4, 4}, {6, 5}, {8, 6}, {10, 7}} {
			if run.rounds >= c.n {
				a.ach.Unlock(c.id)
			}
		}
		if tree {
			switch n := run.ladder; {
			case n >= ladderFull:
				a.ach.Unlock(10)
			case n == 0:
				a.ach.Unlock(12)
			}
		} else {
			switch n := run.onTop; {
			case n >= rockAtEdge:
				a.ach.Unlock(11)
			case n == 0:
				a.ach.Unlock(13)
			}
		}
		if !run.meatRound {
			if tree {
				a.ach.Unlock(16)
			} else {
				a.ach.Unlock(17)
			}
		}
		if run.rounds == 4 && !run.missed {
			a.ach.Unlock(23)
		}
		run.meatRound = false
	}
	run.done = d

	switch s := a.tr.Score; {
	case s >= 150000:
		a.ach.Unlock(2)
		fallthrough
	case s >= 75000:
		a.ach.Unlock(1)
	}
}
