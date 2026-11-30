package importer

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestOrient2(t *testing.T) {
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
	quads := [3][2]int{{0, 0}, {12, 0}, {0, 12}}
	_ = quads
	base := make([]byte, width*height)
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
					base[(row*WorldMapCellSize+r)*width+col*WorldMapCellSize+c] = cell[r][c]
				}
			}
		}
	}
	// The eight orientations of the map.
	type ori struct {
		name                 string
		tr, fx, fy, swapCell bool
	}
	for _, o := range []ori{
		{"normal", false, false, false, false},
		{"transpose", true, false, false, false},
		{"flipX", false, true, false, false},
		{"flipY", false, false, true, false},
		{"flipXY", false, true, true, false},
		{"transpose+flipX", true, true, false, false},
		{"transpose+flipY", true, false, true, false},
		{"transpose+flipXY", true, true, true, false},
		{"normal+swapcell", false, false, false, true},
		{"transpose+swapcell", true, false, false, true},
	} {
		img := make([]byte, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				nx, ny := x, y
				if o.tr {
					nx, ny = y, x
				}
				if o.fx {
					nx = width - 1 - nx
				}
				if o.fy {
					ny = height - 1 - ny
				}
				if nx < 0 || ny < 0 || nx >= width || ny >= height {
					continue
				}
				img[ny*width+nx] = base[y*width+x]
			}
		}
		// Score the ports: a port sits on the coast, so it must have both
		// a 0x00 and a 0x0f pixel within three pixels.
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
		t.Logf("%-20s the coastal ports %3d of %d", o.name, coast, len(ports))
	}
}
