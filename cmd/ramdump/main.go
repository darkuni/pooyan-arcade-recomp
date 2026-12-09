// ramdump plays Pooyan with a scripted player and prints work RAM every
// 30 frames (hex), for finding the addresses the achievements read.
// ramdump pooyan.zip frames [hold=addr:value,...]
package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/darkuni/pooyan-arcade-recomp/internal/assets"
	"github.com/darkuni/pooyan-arcade-recomp/internal/board"
)

func main() {
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	frames, _ := strconv.Atoi(os.Args[2])
	type hold struct {
		a int
		v byte
	}
	var holds []hold
	if len(os.Args) > 3 {
		for _, h := range strings.Split(os.Args[3], ",") {
			p := strings.Split(h, ":")
			a, _ := strconv.ParseInt(p[0], 16, 32)
			v, _ := strconv.ParseInt(p[1], 16, 32)
			holds = append(holds, hold{int(a), byte(v)})
		}
	}
	b := board.New(r)
	frame := 0
	b.OnSound = func(c byte) {
		if c != 0 && os.Getenv("SND") != "" {
			fmt.Printf("S%d %02x\n", frame, c)
		}
	}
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
		b.RunFrame()
		b.DrainSamples()
		if frame%30 == 0 {
			fmt.Printf("F%d %x\n", frame, b.RAM[:])
		}
	}
}
