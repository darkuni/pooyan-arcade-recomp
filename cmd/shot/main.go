// shot runs Pooyan headless and saves the picture as PNGs, for checking the
// port without a window: shot pooyan.zip out-prefix frame [frame...]
// Optional input script via SHOT_COIN=frame (insert a coin and start).
package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"strconv"

	"github.com/darkuni/pooyan-arcade-recomp/internal/assets"
	"github.com/darkuni/pooyan-arcade-recomp/internal/board"
	"github.com/darkuni/pooyan-arcade-recomp/internal/stats"
	"github.com/darkuni/pooyan-arcade-recomp/internal/video"
)

func main() {
	if len(os.Args) < 4 {
		log.Fatal("usage: shot pooyan.zip out-prefix frame...")
	}
	r, err := assets.Load(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	b := board.New(r)
	g := board.NewGfx(r.PROM[:], r.Tiles[:], r.Sprites[:])
	raw := image.NewRGBA(image.Rect(0, 0, board.RawW, board.RawH))
	rot := image.NewRGBA(image.Rect(0, 0, board.ScreenW, board.ScreenH))
	coin, _ := strconv.Atoi(os.Getenv("SHOT_COIN"))
	tr := stats.New()
	tr.Attach(b)
	land := image.NewRGBA(image.Rect(0, 0, video.LandW, video.LandH))
	var samples int
	var wav []float32
	var peak float32
	frame := 0
	for _, a := range os.Args[3:] {
		want, _ := strconv.Atoi(a)
		for ; frame < want; frame++ {
			b.In0 = 0xff
			if coin > 0 {
				switch {
				case frame >= coin && frame < coin+4:
					b.In0 &^= board.In0Coin1
				case frame >= coin+30 && frame < coin+34:
					b.In0 &^= board.In0Start1
				}
			}
			b.In1 = 0xff
			if coin > 0 && frame > coin+60 {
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
			tr.Frame()
			s := b.DrainSamples()
			samples += len(s) / 2
			if os.Getenv("SHOT_WAV") != "" {
				wav = append(wav, s...)
			}
			for _, v := range s {
				if v > peak {
					peak = v
				}
			}
		}
		b.Render(g, raw)
		board.Rotate(raw, rot)
		hud := image.NewRGBA(rot.Bounds())
		b.RenderHUD(g, raw)
		board.Rotate(raw, hud)
		b.Render(g, raw)
		video.Landscape(land, rot, hud)
		stats.DrawPanels(land, tr)
		f, _ := os.Create(fmt.Sprintf("%s-%05d.png", os.Args[2], frame))
		png.Encode(f, land)
		f.Close()
	}
	if p := os.Getenv("SHOT_WAV"); p != "" {
		f, _ := os.Create(p)
		for _, v := range wav {
			binary.Write(f, binary.LittleEndian, v)
		}
		f.Close()
	}
	fmt.Printf("frames %d, audio samples %d (%.1f s), peak %.3f\n", frame, samples, float64(samples)/48000, peak)
}
