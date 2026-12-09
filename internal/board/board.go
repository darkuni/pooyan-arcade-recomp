// Package board is Konami's Pooyan PCB (GX320): a Z80 main CPU with the tile
// and sprite video, and the Time Pilot sound board (a second Z80, two
// AY-3-8910s and six switchable RC filters).
package board

import (
	"github.com/darkuni/pooyan-arcade-recomp/internal/assets"
	"github.com/darkuni/pooyan-arcade-recomp/internal/ay8910"
	"github.com/darkuni/pooyan-arcade-recomp/internal/z80"
)

// Timing: an 18.432 MHz crystal. The pixel clock is 6.144 MHz with 384 x 264
// pixels per frame (about 60.6 Hz); the main CPU runs at half the pixel
// clock, so 192 cycles a line. The sound board has its own 14.318 MHz / 8.
const (
	MainHz       = 3072000
	SoundHz      = 1789772
	LinesPerFrm  = 264
	CyclesPerLn  = 192
	FrameHz      = 6144000.0 / (384 * 264)
	vblankLine   = 240 // visible lines are 16..239
	soundPerLine = float64(SoundHz) / MainHz * CyclesPerLn
)

// Input bits (all active low).
const (
	In0Coin1  = 0x01
	In0Coin2  = 0x02
	In0Svc    = 0x04
	In0Start1 = 0x08
	In0Start2 = 0x10
	JoyUp     = 0x04
	JoyDown   = 0x08
	JoyFire   = 0x10
)

// Board is the whole machine.
type Board struct {
	ROM   *assets.ROMs
	Main  *z80.CPU
	Sound *z80.CPU
	AY    [2]*ay8910.Chip

	RAM       [0x800]byte // 8800-8fff
	ColorRAM  [0x400]byte // 8000-83ff
	VideoRAM  [0x400]byte // 8400-87ff
	SpriteRAM [2][0x100]byte
	SoundRAM  [0x400]byte

	In0, In1, In2 byte // inputs, active low
	DSW0, DSW1    byte

	latch     byte // the LS259 at 0xa180-0xa187
	nmiEnable bool
	soundCmd  byte
	soundIRQ  bool   // held until the sound CPU takes it
	Filter    uint16 // sound filter latch (address bits of the last 8000-ffff write)
	Mute      bool

	snd sound

	// Hook, if set, runs before each main-CPU instruction (statistics).
	Hook func(pc uint16)
	// OnSound, if set, sees every sound command the main CPU sends.
	OnSound func(cmd byte)
	// Frames counts emulated frames.
	Frames uint64

	frameMain  uint64  // main-CPU cycle count at the start of the frame
	frameSound float64 // sound-CPU cycle count (fractional) at the start
}

// Default DIP switches: 1 coin 1 credit; 3 lives, upright, bonus at 50K and
// every 80K, difficulty 1 (easiest), demo sounds on.
const (
	DefaultDSW0 = 0xff
	DefaultDSW1 = 0x7b
)

// New builds the board around a ROM set and powers it on.
func New(r *assets.ROMs) *Board {
	b := &Board{ROM: r, DSW0: DefaultDSW0, DSW1: DefaultDSW1}
	b.In0, b.In1, b.In2 = 0xff, 0xff, 0xff
	b.Main = &z80.CPU{Bus: mainBus{b}}
	b.Sound = &z80.CPU{Bus: soundBus{b}}
	b.AY[0], b.AY[1] = ay8910.New(), ay8910.New()
	b.AY[0].PortARead = func() byte { return b.soundCmd }
	b.AY[0].PortBRead = func() byte { return ayTimer[(b.Sound.Cycles/512)%10] }
	b.snd.init()
	b.Reset()
	return b
}

// ayTimer is what the sound board's divider chain reads back on AY 1 port B.
var ayTimer = [10]byte{0x00, 0x10, 0x20, 0x30, 0x40, 0x90, 0xa0, 0xb0, 0xa0, 0xd0}

// Reset is the PCB reset: both CPUs restart; RAM keeps its contents.
func (b *Board) Reset() {
	b.Main.Reset()
	b.Sound.Reset()
	b.frameMain, b.frameSound = b.Main.Cycles, float64(b.Sound.Cycles)
	b.latch = 0
	b.nmiEnable = false
	b.soundIRQ = false
	b.Mute = false
}

// PowerOn clears every RAM as well, like switching the cabinet off and on.
func (b *Board) PowerOn() {
	b.RAM = [0x800]byte{}
	b.ColorRAM = [0x400]byte{}
	b.VideoRAM = [0x400]byte{}
	b.SpriteRAM = [2][0x100]byte{}
	b.SoundRAM = [0x400]byte{}
	b.Reset()
}

// RunFrame runs one video frame (264 lines), the sound board alongside.
// Both CPUs run to absolute targets, so an instruction that overruns a line
// is paid back on the next one and the clocks never drift.
func (b *Board) RunFrame() {
	start := b.frameMain
	sStart := b.frameSound
	for line := 0; line < LinesPerFrm; line++ {
		if line == vblankLine && b.nmiEnable {
			b.Main.NMI()
		}
		target := start + uint64(line+1)*CyclesPerLn
		for b.Main.Cycles < target {
			if b.Hook != nil {
				b.Hook(b.Main.PC)
			}
			b.Main.Step()
		}
		st := uint64(sStart + float64(line+1)*soundPerLine)
		for b.Sound.Cycles < st {
			before := b.Sound.Cycles
			if b.soundIRQ && b.Sound.IRQ(0xff) {
				b.soundIRQ = false
			}
			b.Sound.Step()
			b.snd.run(b, int(b.Sound.Cycles-before))
		}
	}
	b.frameMain = start + LinesPerFrm*CyclesPerLn
	b.frameSound = sStart + float64(LinesPerFrm)*soundPerLine
	b.Frames++
}

// ---- main CPU bus ---------------------------------------------------------

type mainBus struct{ b *Board }

func (m mainBus) Read(a uint16) uint8 {
	b := m.b
	switch {
	case a < 0x8000:
		return b.ROM.Main[a]
	case a < 0x8400:
		return b.ColorRAM[a&0x3ff]
	case a < 0x8800:
		return b.VideoRAM[a&0x3ff]
	case a < 0x9000:
		return b.RAM[a&0x7ff]
	case a < 0xa000:
		if a&0x0400 == 0 {
			return b.SpriteRAM[0][a&0xff]
		}
		return b.SpriteRAM[1][a&0xff]
	default:
		switch a & 0xa1e0 {
		case 0xa080:
			return b.In0
		case 0xa0a0:
			return b.In1
		case 0xa0c0:
			return b.In2
		case 0xa0e0:
			return b.DSW0
		}
		if a&0xa180 == 0xa000 {
			return b.DSW1
		}
	}
	return 0xff
}

func (m mainBus) Write(a uint16, v uint8) {
	b := m.b
	switch {
	case a < 0x8000:
	case a < 0x8400:
		b.ColorRAM[a&0x3ff] = v
	case a < 0x8800:
		b.VideoRAM[a&0x3ff] = v
	case a < 0x9000:
		b.RAM[a&0x7ff] = v
	case a < 0xa000:
		if a&0x0400 == 0 {
			b.SpriteRAM[0][a&0xff] = v
		} else {
			b.SpriteRAM[1][a&0xff] = v
		}
	default:
		switch a & 0xa180 {
		case 0xa000: // watchdog
		case 0xa100:
			b.soundCmd = v
			if b.OnSound != nil {
				b.OnSound(v)
			}
		case 0xa180:
			b.setLatch(int(a&7), v&1 != 0)
		}
	}
}

// setLatch drives one output of the LS259: 0 NMI enable, 1 sound IRQ
// trigger, 2 audio mute, 3/4 coin counters, 7 flip screen (not used here).
func (b *Board) setLatch(bit int, on bool) {
	old := b.latch>>bit&1 != 0
	if on {
		b.latch |= 1 << bit
	} else {
		b.latch &^= 1 << bit
	}
	switch bit {
	case 0:
		b.nmiEnable = on
	case 1:
		if on && !old { // rising edge
			b.soundIRQ = true
		}
	case 2:
		b.Mute = on
	}
}

func (m mainBus) In(uint16) uint8    { return 0xff }
func (m mainBus) Out(uint16, uint8)  {}
func (s soundBus) In(uint16) uint8   { return 0xff }
func (s soundBus) Out(uint16, uint8) {}

// ---- sound CPU bus ---------------------------------------------------------

type soundBus struct{ b *Board }

func (s soundBus) Read(a uint16) uint8 {
	b := s.b
	switch a >> 12 {
	case 0, 1:
		return b.ROM.Sound[a&0x1fff]
	case 2:
		return 0xff // ROM socket left empty on this board
	case 3:
		return b.SoundRAM[a&0x3ff]
	case 4:
		return b.AY[0].Read()
	case 6:
		return b.AY[1].Read()
	}
	return 0xff
}

func (s soundBus) Write(a uint16, v uint8) {
	b := s.b
	switch a >> 12 {
	case 3:
		b.SoundRAM[a&0x3ff] = v
	case 4:
		b.snd.sync(b)
		b.AY[0].Write(v)
	case 5:
		b.AY[0].Address(v)
	case 6:
		b.snd.sync(b)
		b.AY[1].Write(v)
	case 7:
		b.AY[1].Address(v)
	default:
		if a >= 0x8000 {
			b.Filter = a & 0x0fff
		}
	}
}
