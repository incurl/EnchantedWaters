package importer

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestRenderMap(t *testing.T) {
	exe, err := os.ReadFile(filepath.Join(releaseDir, "MAIN.EXE"))
	if err != nil {
		t.Skip(err)
	}
	data, err := os.ReadFile(filepath.Join(releaseDir, "WORLDMAP.LZW"))
	if err != nil {
		t.Skip(err)
	}
	patterns, err := ReadWorldMapPatterns(exe)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := ParseLS(data)
	strips, err := DecodeLS(f, data)
	if err != nil {
		t.Fatal(err)
	}
	// The palette of the game: black, green, brown, tan, blue, cyan,
	// magenta, white.  The index of a pixel is 0..15 and the high bit
	// selects the bright half.
	base := [8][3]uint8{
		{0x00, 0x00, 0x00}, {0x00, 0xA0, 0x60}, {0xD0, 0x40, 0x00}, {0xF0, 0xA0, 0x60},
		{0x00, 0x40, 0xD0}, {0x00, 0xA0, 0xF0}, {0xD0, 0x60, 0xA0}, {0xF0, 0xE0, 0xD0},
	}
	pal := make(color.Palette, 256)
	for i := range pal {
		c := base[i%8]
		pal[i] = color.RGBA{c[0], c[1], c[2], 0xff}
	}
	arrs := map[string][3][2]int{
		"tl_tr_bl": {{0, 0}, {12, 0}, {0, 12}},
		"tl_tr_br": {{0, 0}, {12, 0}, {12, 12}},
	}
	for name, quads := range arrs {
		const width = WorldMapColumns * WorldMapCellSize
		const height = WorldMapRows * WorldMapCellSize
		img := image.NewPaletted(image.Rect(0, 0, width, height), pal)
		for s, strip := range strips {
			for i := 0; i < 1350; i++ {
				col := (i % 30) + 30*s
				row := i / 30
				rec := strip[2700+int(le16(strip[2*i:])):]
				cell, _, err := decodeCellWith(rec, patterns, quads)
				if err != nil {
					continue
				}
				for r := 0; r < WorldMapCellSize; r++ {
					for c := 0; c < WorldMapCellSize; c++ {
						img.SetColorIndex(col*WorldMapCellSize+c, row*WorldMapCellSize+r, cell[r][c])
					}
				}
			}
		}
		out := filepath.Join("/tmp", "hp_"+name+".png")
		if err := writePNG(out, img); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", out)
	}
}
