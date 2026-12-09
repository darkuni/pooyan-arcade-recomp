// probe plays Pooyan with a scripted player and logs sound commands, with
// the frame, for working out what the game is doing.
package main

import (
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/pooyan-arcade-recomp/internal/assets"
	"github.com/darkuni/pooyan-arcade-recomp/internal/board"
)

func main() {
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	frames, _ := strconv.Atoi(os.Args[2])
	b := board.New(r)
	g := board.NewGfx(r.PROM[:], r.Tiles[:], r.Sprites[:])
	frame := 0
	b.OnSound = func(c byte) {
		if c != 0 {
			fmt.Printf("f%05d snd %02x\n", frame, c)
		}
	}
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
			// fire every 20 frames, move up and down in a 240-frame cycle
			if frame%20 < 3 {
				b.In1 &^= board.JoyFire
			}
			if frame%240 < 120 {
				b.In1 &^= board.JoyDown
			} else {
				b.In1 &^= board.JoyUp
			}
		}
		b.RunFrame()
		b.DrainSamples()
		if frame%300 == 299 {
			b.Render(g, raw)
			board.Rotate(raw, rot)
			f, _ := os.Create(fmt.Sprintf("/tmp/pooyan/p-%05d.png", frame+1))
			png.Encode(f, rot)
			f.Close()
			fmt.Printf("f%05d RAM 8800: % x\n", frame, b.RAM[:0x40])
		}
	}
}
