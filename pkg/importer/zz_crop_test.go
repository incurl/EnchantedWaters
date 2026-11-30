package importer

import (
	"encoding/csv"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestCropMap(t *testing.T) {
	exe, _ := os.ReadFile(filepath.Join(releaseDir, "MAIN.EXE"))
	data, _ := os.ReadFile(filepath.Join(releaseDir, "WORLDMAP.LZW"))
	patterns, _ := ReadWorldMapPatterns(exe)
	f, _ := ParseLS(data)
	strips, _ := DecodeLS(f, data)
	const width = WorldMapColumns * WorldMapCellSize
	const height = WorldMapRows * WorldMapCellSize
	quads := [3][2]int{{0, 0}, {12, 0}, {0, 12}}
	img := make([]byte, width*height)
	for s, strip := range strips {
		for i := 0; i < 1350; i++ {
			col := (i % 30) + 30*s
			row := i / 30
			start := 2700 + int(le16(strip[2*i:]))
			end := len(strip)
			if i+1 < 1350 {
				end = 2700 + int(le16(strip[2*(i+1):]))
			}
			rec := strip[start:end]
			cell, _, err := decodeCellWith(rec, patterns, quads)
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
	// The ports.
	fh, _ := os.Open(filepath.Join("..", "..", "assets", "config", "original_ports.csv"))
	defer fh.Close()
	rd := csv.NewReader(fh)
	rd.Read()
	for {
		rec, err := rd.Read()
		if err != nil {
			break
		}
		x, _ := strconv.Atoi(rec[0])
		y, _ := strconv.Atoi(rec[1])
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				px, py := x+dx, y+dy
				if px < 0 || py < 0 || px >= width || py >= height {
					continue
				}
				if abs(dx)+abs(dy) <= 2 {
					img[py*width+px] = 0xff
				}
			}
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var c color.RGBA
			switch v := img[y*width+x]; {
			case v == 0x00:
				c = color.RGBA{0, 0, 0, 255}
			case v == 0x0f:
				c = color.RGBA{230, 230, 230, 255}
			case v == 0xff:
				c = color.RGBA{255, 0, 0, 255}
			default:
				c = color.RGBA{0, 120, 255, 255}
			}
			out.Set(x, y, c)
		}
	}
	p := filepath.Join("/tmp", "map_ports.png")
	if err := writePNG(p, out); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s", p)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
