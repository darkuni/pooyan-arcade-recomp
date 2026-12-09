// explore plays Pooyan with a scripted player for RAM research.
// explore pooyan.zip frames
// env: HOLD=addr:val,..  SHOTS=f,f,..  WATCH=addr,addr,.. (print on change)
// SND=1 (log sound commands)  DIR=/tmp/px (shots)
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/darkuni/pooyan-arcade-recomp/internal/assets"
	"github.com/darkuni/pooyan-arcade-recomp/internal/board"
)

func _hexes(s string) []int {
	var o []int
	for _, p := range strings.Split(s, ",") {
		if p == "" {
			continue
		}
		v, _ := strconv.ParseInt(strings.Split(p, ":")[0], 16, 32)
		o = append(o, int(v))
	}
	return o
}

func main() {
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	frames, _ := strconv.Atoi(os.Args[2])
	b := board.New(r)
	g := board.NewGfx(r.PROM[:], r.Tiles[:], r.Sprites[:])
	frame := 0
	if os.Getenv("SND") != "" {
		b.OnSound = func(c byte) {
			if c != 0 {
				fmt.Printf("f%05d snd %02x\n", frame, c)
			}
		}
	}
	type hold struct {
		a int
		v byte
	}
	var holds []hold
	for _, h := range strings.Split(os.Getenv("HOLD"), ",") {
		if p := strings.Split(h, ":"); len(p) == 2 {
			a, _ := strconv.ParseInt(p[0], 16, 32)
			v, _ := strconv.ParseInt(p[1], 16, 32)
			holds = append(holds, hold{int(a), byte(v)})
		}
	}
	var caps []hold // CAP=addr:val keeps RAM[addr] at most val
	for _, h := range strings.Split(os.Getenv("CAP"), ",") {
		if p := strings.Split(h, ":"); len(p) == 2 {
			a, _ := strconv.ParseInt(p[0], 16, 32)
			v, _ := strconv.ParseInt(p[1], 16, 32)
			caps = append(caps, hold{int(a), byte(v)})
		}
	}
	type poke struct {
		f, a int
		v    byte
	}
	var pokes []poke // POKE=frame:addr:val,...
	for _, h := range strings.Split(os.Getenv("POKE"), ",") {
		if p := strings.Split(h, ":"); len(p) == 3 {
			f, _ := strconv.Atoi(p[0])
			a, _ := strconv.ParseInt(p[1], 16, 32)
			v, _ := strconv.ParseInt(p[2], 16, 32)
			pokes = append(pokes, poke{f, int(a), byte(v)})
		}
	}
	shots := map[int]bool{}
	for _, s := range strings.Split(os.Getenv("SHOTS"), ",") {
		if n, err := strconv.Atoi(s); err == nil {
			shots[n] = true
		}
	}
	// WATCH entries: work RAM offset, or s/t (sprite RAM banks), v (video RAM)
	type w struct {
		name string
		mem  []byte
		a    int
	}
	var watch []w
	for _, e := range strings.Split(os.Getenv("WATCH"), ",") {
		if e == "" {
			continue
		}
		mem, name := b.RAM[:], e
		switch e[0] {
		case 's':
			mem, e = b.SpriteRAM[0][:], e[1:]
		case 't':
			mem, e = b.SpriteRAM[1][:], e[1:]
		case 'v':
			mem, e = b.VideoRAM[:], e[1:]
		}
		a, _ := strconv.ParseInt(e, 16, 32)
		watch = append(watch, w{name, mem, int(a)})
	}
	prev := make([]int, len(watch))
	for i := range prev {
		prev[i] = -1
	}
	dir := os.Getenv("DIR")
	if dir == "" {
		dir = "/tmp/px"
	}
	os.MkdirAll(dir, 0o755)
	raw := image.NewRGBA(image.Rect(0, 0, board.RawW, board.RawH))
	rot := image.NewRGBA(image.Rect(0, 0, board.ScreenW, board.ScreenH))
	for ; frame < frames; frame++ {
		b.In0, b.In1 = 0xff, 0xff
		switch {
		case frame >= 100 && frame < 104:
			b.In0 &^= board.In0Coin1
		case frame >= 130 && frame < 134:
			b.In0 &^= board.In0Start1
		}
		if frame > 200 {
			if frame%20 < 3 {
				b.In1 &^= board.JoyFire
			}
			if frame%240 < 120 {
				b.In1 &^= board.JoyDown
			} else {
				b.In1 &^= board.JoyUp
			}
		}
		for _, h := range holds {
			b.RAM[h.a] = h.v
		}
		for _, p := range pokes {
			if p.f == frame {
				b.RAM[p.a] = p.v
			}
		}
		for _, h := range caps {
			if b.RAM[h.a] > h.v {
				b.RAM[h.a] = h.v
			}
		}
		b.RunFrame()
		b.DrainSamples()
		for i, x := range watch {
			if v := int(x.mem[x.a]); v != prev[i] {
				fmt.Printf("f%05d %s=%02x\n", frame, x.name, v)
				prev[i] = v
			}
		}
		if shots[frame] {
			b.Render(g, raw)
			board.Rotate(raw, rot)
			f, _ := os.Create(fmt.Sprintf("%s/s%05d.png", dir, frame))
			png.Encode(f, rot)
			f.Close()
		}
	}
}
