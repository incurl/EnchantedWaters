package importer

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

// TestVariable decodes each cell by reading sub-records until the
// pointer reaches the next entry of the table, and paints them into the
// four quadrants of the cell in order.
func TestVariable(t *testing.T) {
	exe, _ := os.ReadFile(filepath.Join(releaseDir, "MAIN.EXE"))
	data, _ := os.ReadFile(filepath.Join(releaseDir, "WORLDMAP.LZW"))
	patterns, _ := ReadWorldMapPatterns(exe)
	f, _ := ParseLS(data)
	strips, _ := DecodeLS(f, data)
	const width = WorldMapColumns * WorldMapCellSize
	const height = WorldMapRows * WorldMapCellSize
	quads := [4][2]int{{0, 0}, {12, 0}, {0, 12}, {12, 12}}
	for _, order := range [][]int{
		{0, 1, 2, 3}, {0, 2, 1, 3}, {0, 1, 3, 2}, {1, 0, 2, 3},
	} {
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
				p := start
				q := 0
				for p < end && q < 4 {
					ctrl := strip[p]
					p++
					low := ctrl & 0x7f
					if low < worldMapPatternControl {
						continue
					}
					pi := int(low) - worldMapPatternControl
					if pi >= 8 {
						break
					}
					var mask [worldMapMaskBytes]byte
					if ctrl&0x80 == 0 {
						if p+worldMapMaskBytes > end {
							break
						}
						copy(mask[:], strip[p:p+worldMapMaskBytes])
						p += worldMapMaskBytes
					}
					ox, oy := quads[order[q]][0], quads[order[q]][1]
					for r := 0; r < 12; r++ {
						for c := 0; c < 12; c++ {
							k := r*12 + c
							v := patterns[pi][r][c]
							if ctrl&0x80 == 0 && mask[k>>3]&(0x80>>uint(k&7)) != 0 {
								if p >= end {
									break
								}
								v = strip[p]
								p++
							}
							img[(row*24+oy+r)*width+col*24+ox+c] = v
						}
					}
					q++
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
					c = color.RGBA{235, 235, 235, 255}
				default:
					c = color.RGBA{0, 140, 255, 255}
				}
				out.Set(x, y, c)
			}
		}
		name := "v"
		for _, o := range order {
			name += string(rune('0' + o))
		}
		p := filepath.Join("/tmp", "var_"+name+".png")
		if err := writePNG(p, out); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", p)
	}
}
