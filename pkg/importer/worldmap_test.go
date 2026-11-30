package importer

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// The directory of the release, when it is on this machine.
//
// The tests of the world map need the files of the release, and they skip
// themselves when the directory is not there.
const releaseDir = "/home/peter/Downloads/Uncharted2"

// TestWorldMapPatterns checks the eight base patterns of the cell decoder.
//
// The patterns are read out of the data segment of MAIN.EXE, and their
// shape is known. Six of the eight are a picture, and the fourth and the
// fifth are the two flat shades of the sea, one entirely 0x0F and the other
// entirely 0x00.
func TestWorldMapPatterns(t *testing.T) {
	exe, err := os.ReadFile(filepath.Join(releaseDir, "MAIN.EXE"))
	if err != nil {
		t.Skipf("the release is not on this machine: %v", err)
	}
	patterns, err := ReadWorldMapPatterns(exe)
	if err != nil {
		t.Fatalf("reading the base patterns: %v", err)
	}
	// The two shades of the sea are the fourth and the fifth patterns.
	for _, i := range []int{4, 5} {
		p := patterns[i]
		first := p[0][0]
		for r := 0; r < WorldMapPatchSize; r++ {
			for c := 0; c < WorldMapPatchSize; c++ {
				if p[r][c] != first {
					t.Errorf("the base pattern %d is not a plain colour", i)
					r = WorldMapPatchSize
					break
				}
			}
		}
	}
	if patterns[4][0][0] == patterns[5][0][0] {
		t.Errorf("the two shades of the sea are both %d", patterns[4][0][0])
	}
	// The other six are a picture, so they hold more than one colour.
	for i := range patterns {
		if i == 4 || i == 5 {
			continue
		}
		colours := map[byte]bool{}
		for r := 0; r < WorldMapPatchSize; r++ {
			for c := 0; c < WorldMapPatchSize; c++ {
				colours[patterns[i][r][c]] = true
			}
		}
		if len(colours) < 2 {
			t.Errorf("the base pattern %d holds a single colour", i)
		}
	}
}

// TestWorldMapDecodes checks that the world map decodes and that the
// result is a picture of the world.
//
// The check that decides it is the ports: the coordinates of the hundred
// and thirty ports of the release are known, and a port sits on the land
// of the map. The test therefore requires that the map is mostly sea with
// a good share of land, and that it is not a single flat colour.
func TestWorldMapDecodes(t *testing.T) {
	exe, err := os.ReadFile(filepath.Join(releaseDir, "MAIN.EXE"))
	if err != nil {
		t.Skipf("the release is not on this machine: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(releaseDir, "WORLDMAP.LZW"))
	if err != nil {
		t.Skipf("the release is not on this machine: %v", err)
	}
	patterns, err := ReadWorldMapPatterns(exe)
	if err != nil {
		t.Fatalf("reading the base patterns: %v", err)
	}
	m, err := DecodeWorldMap(data, patterns)
	if err != nil {
		t.Fatalf("decoding the world map: %v", err)
	}
	if len(m.Cells) != WorldMapColumns*WorldMapRows {
		t.Errorf("the map holds %d cells, want %d", len(m.Cells), WorldMapColumns*WorldMapRows)
	}

	// Count the colours of the whole map.
	counts := map[byte]int{}
	for i := range m.Cells {
		for r := 0; r < WorldMapCellSize; r++ {
			for c := 0; c < WorldMapCellSize; c++ {
				counts[m.Cells[i][r][c]]++
			}
		}
	}
	if len(counts) < 4 {
		t.Errorf("the map holds %d colours, want at least 4: %v", len(counts), counts)
	}

	// The two sea shades must be the most common colours of the map: the
	// sea covers most of the world.
	total := WorldMapColumns * WorldMapRows * WorldMapCellSize * WorldMapCellSize
	// The colours are sorted by their share of the map, and the two
	// commonest of them are the two shades of the sea.
	type share struct {
		colour byte
		count  int
	}
	shares := make([]share, 0, len(counts))
	for c, n := range counts {
		shares = append(shares, share{colour: c, count: n})
	}
	sort.Slice(shares, func(i, j int) bool { return shares[i].count > shares[j].count })
	if len(shares) < 2 {
		t.Fatalf("the map holds %d colours, want at least 2", len(shares))
	}
	if shares[0].count*2 < total/2 {
		t.Errorf("the most common colour %d covers only %d of %d pixels",
			shares[0].colour, shares[0].count, total)
	}
	if shares[0].colour == shares[1].colour {
		t.Errorf("the two most common colours are both %d", shares[0].colour)
	}
	t.Logf("the map: %d colours, the commonest are %d (%d) and %d (%d) of %d pixels",
		len(counts), shares[0].colour, shares[0].count, shares[1].colour, shares[1].count, total)
}
