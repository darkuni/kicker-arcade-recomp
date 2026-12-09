// Package assets loads Kicker's ROM set (MAME "kicker", or the Japanese
// "shaolins" - Shao-lin's Road) from the player's own zip files. None of
// Konami's data is part of this program.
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
	Main    [0x10000]byte // 477l03 at 6000, l04 at 8000, l05 at c000
	Tiles   [0x4000]byte  // k06 (or j06) k07 (or j07)
	Sprites [0x8000]byte  // k02 k01
	PROM    [0x500]byte   // red, green, blue, char lookup, sprite lookup
	// Shaolins is true for the Japanese Shao-lin's Road character set.
	Shaolins bool
}

type part struct {
	names []string // first match wins; names are compared without dashes
	dst   func(r *ROMs) []byte
	size  int
}

var parts = []part{
	{[]string{"477l03.d9"}, func(r *ROMs) []byte { return r.Main[0x6000:] }, 0x2000},
	{[]string{"477l04.d10"}, func(r *ROMs) []byte { return r.Main[0x8000:] }, 0x4000},
	{[]string{"477l05.d11"}, func(r *ROMs) []byte { return r.Main[0xc000:] }, 0x4000},
	{[]string{"477k06.a10", "477j06.a10"}, func(r *ROMs) []byte { return r.Tiles[0x0000:] }, 0x2000},
	{[]string{"477k07.a11", "477j07.a11"}, func(r *ROMs) []byte { return r.Tiles[0x2000:] }, 0x2000},
	{[]string{"477k02.h15", "477j02.h15"}, func(r *ROMs) []byte { return r.Sprites[0x0000:] }, 0x4000},
	{[]string{"477k01.h14", "477j01.h14"}, func(r *ROMs) []byte { return r.Sprites[0x4000:] }, 0x4000},
	{[]string{"477j10.a12"}, func(r *ROMs) []byte { return r.PROM[0x000:] }, 0x100},
	{[]string{"477j11.a13"}, func(r *ROMs) []byte { return r.PROM[0x100:] }, 0x100},
	{[]string{"477j12.a14"}, func(r *ROMs) []byte { return r.PROM[0x200:] }, 0x100},
	{[]string{"477j09.b8"}, func(r *ROMs) []byte { return r.PROM[0x300:] }, 0x100},
	{[]string{"477j08.f16"}, func(r *ROMs) []byte { return r.PROM[0x400:] }, 0x100},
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
				files[strings.ReplaceAll(strings.ToLower(filepath.Base(f.Name)), "-", "")] = b
			}
		}
		zr.Close()
	}
	r := &ROMs{}
	var missing []string
	for _, pt := range parts {
		var b []byte
		for _, n := range pt.names {
			if f, ok := files[n]; ok && len(f) >= pt.size {
				b = f
				if n == "477j06.a10" {
					r.Shaolins = true
				}
				break
			}
		}
		if b == nil {
			missing = append(missing, pt.names[0])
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
