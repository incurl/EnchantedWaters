package importer

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// TestQuadrants scores every arrangement of the three patches of a cell
// by the number of ports that sit on a coast.
//
// A port of the original game is on the coast, so a correct arrangement
// puts both a sea pixel and a land pixel within a few pixels of it.
func TestQuadrants(t *testing.T) {
	exe, _ := os.ReadFile(filepath.Join(releaseDir, "MAIN.EXE"))
	data, _ := os.ReadFile(filepath.Join(releaseDir, "WORLDMAP.LZW"))
	patterns, _ := ReadWorldMapPatterns(exe)
	f, _ := ParseLS(data)
	strips, _ := DecodeLS(f, data)
	fh, _ := os.Open(filepath.Join("..", "..", "assets", "config", "original_ports.csv"))
	defer fh.Close()
	rd := csv.NewReader(fh)
	rd.Read()
	var ports [][2]int
	for {
		rec, err := rd.Read()
		if err != nil {
			break
		}
		x, _ := strconv.Atoi(rec[0])
		y, _ := strconv.Atoi(rec[1])
		ports = append(ports, [2]int{x, y})
	}
	const width = WorldMapColumns * WorldMapCellSize
	const height = WorldMapRows * WorldMapCellSize
	type arr struct {
		name  string
		quads [3][2]int
	}
	arrs := []arr{
		{"TL,TR,BL", [3][2]int{{0, 0}, {12, 0}, {0, 12}}},
		{"TL,TR,BR", [3][2]int{{0, 0}, {12, 0}, {12, 12}}},
		{"TL,BL,BR", [3][2]int{{0, 0}, {0, 12}, {12, 12}}},
		{"TR,BL,BR", [3][2]int{{12, 0}, {0, 12}, {12, 12}}},
		{"BL,TL,TR", [3][2]int{{0, 12}, {0, 0}, {12, 0}}},
		{"BL,BR,TL", [3][2]int{{0, 12}, {12, 12}, {0, 0}}},
		{"BR,TL,TR", [3][2]int{{12, 12}, {0, 0}, {12, 0}}},
		{"BR,BL,TL", [3][2]int{{12, 12}, {0, 12}, {0, 0}}},
		{"TR,TL,BL", [3][2]int{{12, 0}, {0, 0}, {0, 12}}},
		{"TR,BL,TL", [3][2]int{{12, 0}, {0, 12}, {0, 0}}},
		{"TL,BL,TR", [3][2]int{{0, 0}, {0, 12}, {12, 0}}},
		{"BR,TR,BL", [3][2]int{{12, 12}, {12, 0}, {0, 12}}},
		{"TR,BR,BL", [3][2]int{{12, 0}, {12, 12}, {0, 12}}},
		{"BL,TR,BR", [3][2]int{{0, 12}, {12, 0}, {12, 12}}},
		{"TR,TL,BR", [3][2]int{{12, 0}, {0, 0}, {12, 12}}},
		{"BL,BR,TR", [3][2]int{{0, 12}, {12, 12}, {12, 0}}},
	}
	for _, a := range arrs {
		img := make([]byte, width*height)
		for s, strip := range strips {
			for i := 0; i < 1350; i++ {
				col := (i % 30) + 30*s
				row := i / 30
				rec := strip[2700+int(le16(strip[2*i:])):]
				cell, _, err := decodeCellWith(rec, patterns, a.quads)
				if err != nil {
					continue
				}
				for r := 0; r < WorldMapCellSize; r++ {
					for c := 0; c < WorldMapCellSize; c++ {
						img[(row*WorldMapCellSize+r)*width+col*WorldMapCellSize+c] = cell[r][c]
					}
				}
			}
		}
		coast := 0
		for _, p := range ports {
			h0, hf := false, false
			for dy := -3; dy <= 3; dy++ {
				for dx := -3; dx <= 3; dx++ {
					x, y := p[0]+dx, p[1]+dy
					if x < 0 || y < 0 || x >= width || y >= height {
						continue
					}
					switch img[y*width+x] {
					case 0x00:
						h0 = true
					case 0x0f:
						hf = true
					}
				}
			}
			if h0 && hf {
				coast++
			}
		}
		t.Logf("%-12s the coastal ports %3d of %d", a.name, coast, len(ports))
	}
}
