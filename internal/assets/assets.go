// Package assets loads Pooyan's ROM set (MAME "pooyan") from the player's own
// zip files. None of Konami's data is part of this program.
package assets

import (
	"archive/zip"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// ROMs is the board's ROM content, laid out the way the hardware sees it.
type ROMs struct {
	Main    [0x8000]byte // 1.4a 2.5a 3.6a 4.7a
	Sound   [0x2000]byte // xx.7a xx.8a
	Tiles   [0x2000]byte // 8.10g 7.9g
	Sprites [0x2000]byte // 6.9a 5.8a
	PROM    [0x220]byte  // pooyan.pr1 (palette), .pr3 (tiles), .pr2 (sprites)
}

type part struct {
	name string
	dst  func(r *ROMs) []byte
	size int
}

var parts = []part{
	{"1.4a", func(r *ROMs) []byte { return r.Main[0x0000:] }, 0x2000},
	{"2.5a", func(r *ROMs) []byte { return r.Main[0x2000:] }, 0x2000},
	{"3.6a", func(r *ROMs) []byte { return r.Main[0x4000:] }, 0x2000},
	{"4.7a", func(r *ROMs) []byte { return r.Main[0x6000:] }, 0x2000},
	{"xx.7a", func(r *ROMs) []byte { return r.Sound[0x0000:] }, 0x1000},
	{"xx.8a", func(r *ROMs) []byte { return r.Sound[0x1000:] }, 0x1000},
	{"8.10g", func(r *ROMs) []byte { return r.Tiles[0x0000:] }, 0x1000},
	{"7.9g", func(r *ROMs) []byte { return r.Tiles[0x1000:] }, 0x1000},
	{"6.9a", func(r *ROMs) []byte { return r.Sprites[0x0000:] }, 0x1000},
	{"5.8a", func(r *ROMs) []byte { return r.Sprites[0x1000:] }, 0x1000},
	{"pooyan.pr1", func(r *ROMs) []byte { return r.PROM[0x000:] }, 0x20},
	{"pooyan.pr3", func(r *ROMs) []byte { return r.PROM[0x020:] }, 0x100},
	{"pooyan.pr2", func(r *ROMs) []byte { return r.PROM[0x120:] }, 0x100},
}

// MissingError lists the ROM files that could not be found.
type MissingError struct{ Missing []string }

func (e *MissingError) Error() string {
	return "missing ROM files: " + strings.Join(e.Missing, " ")
}

// Load reads the ROMs from one or more zips; files are matched by name, so a
// set can be spread over several zips.
func Load(paths ...string) (*ROMs, error) {
	files := map[string][]byte{}
	for _, p := range paths {
		zr, err := zip.OpenReader(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(p), err)
		}
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				continue
			}
			b, err := io.ReadAll(rc)
			rc.Close()
			if err == nil {
				files[strings.ToLower(filepath.Base(f.Name))] = b
			}
		}
		zr.Close()
	}
	r := &ROMs{}
	var missing []string
	for _, pt := range parts {
		b, ok := files[pt.name]
		if !ok || len(b) < pt.size {
			missing = append(missing, pt.name)
			continue
		}
		copy(pt.dst(r)[:pt.size], b[:pt.size])
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, &MissingError{missing}
	}
	return r, nil
}
