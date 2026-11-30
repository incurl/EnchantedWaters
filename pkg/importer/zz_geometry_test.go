package importer

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestGeometrySearch searches for the arrangement of the three patches of
// a cell that yields a coherent world map.
//
// The scoring is the number of connected land masses: a world map has a
// handful of continents, and a wrong arrangement shatters them into
// thousands of islands.
func TestGeometrySearch(t *testing.T) {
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
	f, err := ParseLS(data)
	if err != nil {
		t.Fatalf("parsing the world map: %v", err)
	}
	strips, err := DecodeLS(f, data)
	if err != nil {
		t.Fatalf("decoding the world map: %v", err)
	}

	// The candidate arrangements of the three patches of a cell.
	// Each is a list of (x, y) offsets in the 24 by 24 cell.
	type arrangement struct {
		name  string
		quads [3][2]int
	}
	arrangements := []arrangement{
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

	const width = WorldMapColumns * WorldMapCellSize
	const height = WorldMapRows * WorldMapCellSize

	for _, a := range arrangements {
		land := make([]byte, width*height)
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
					base := (row*WorldMapCellSize+r)*width + col*WorldMapCellSize
					for c := 0; c < WorldMapCellSize; c++ {
						if cell[r][c] == 0x0f {
							land[base+c] = 1
						}
					}
				}
			}
		}
		comps, biggest := countComponents(land, width, height)
		big := largeComponents(land, width, height, 200)
		// The land must be in the right places: the Sahara, Arabia, the
		// Americas and the north of Asia are land, and the middle of the
		// Atlantic, of the Pacific and of the Indian Ocean is sea.
		landScore := 0
		for _, probe := range landProbes {
			x, y := probe.x, probe.y
			if x < 0 || y < 0 || x >= width || y >= height {
				continue
			}
			isLand := land[y*width+x] != 0
			if isLand == probe.land {
				landScore++
			}
		}
		// The coastline must run on across the cell boundaries. A wrong
		// arrangement breaks the land at every boundary of the grid.
		joined := joinCount(land, width, height)
		t.Logf("%-12s components %5d  the biggest %8d  the large ones %4d  the probes %2d/%d  the joins %6d",
			a.name, comps, biggest, len(big), landScore, len(landProbes), joined)
	}
}

// joinCount counts the land that touches itself across the vertical cell
// boundaries of the map.
//
// The map is a grid of cells, and the land of a coastline runs from one
// cell into the next. When the patches of a cell are put in the wrong
// place, the land is cut at every boundary of the grid, and the count of
// the joins falls.
func joinCount(land []byte, width, height int) int {
	const cell = WorldMapCellSize
	joins := 0
	for y := 0; y < height; y++ {
		for x := 0; x+cell < width; x += cell {
			// the last column of this cell and the first of the next
			left := y*width + x + cell - 1
			right := y*width + x + cell
			if land[left] != 0 && land[right] != 0 {
				joins++
			}
		}
	}
	return joins
}

// landProbe is a point of the map whose colour is known: the middle of
// the Sahara is land and the middle of the Atlantic is sea.
type landProbe struct {
	x, y int
	land bool
}

// landProbes are the points of the map that decide the geometry.
//
// The points are in the pixels of the map of 2160 by 1080 pixels, and they
// are places that every chart of the world agrees on. The ports of the
// release fix the projection: Cairo at (376, 428) is in the Sahara and
// Changan at (840, 388) is in China, so the Sahara lies around x = 400,
// Arabia around x = 500, the China sea around x = 900, and the Atlantic
// around x = 60 to 70.
var landProbes = []landProbe{
	{420, 500, true},   // the Sahara, west of Cairo
	{400, 560, true},   // the Sahara, south of Cairo
	{440, 620, true},   // the Sahara
	{500, 470, true},   // Arabia, west of Basra
	{520, 490, true},   // Arabia, near Hormuz
	{900, 420, true},   // China
	{1000, 440, true},  // China, east
	{700, 330, true},   // central Asia
	{300, 620, true},   // central Africa
	{280, 700, true},   // central Africa, south
	{200, 780, true},   // Brazil
	{100, 800, true},   // Brazil, west
	{1900, 500, true},  // the United States
	{2000, 620, true},  // the United States, east
	{60, 420, false},   // the Atlantic
	{80, 600, false},   // the Atlantic, west
	{40, 800, false},   // the Pacific
	{120, 960, false},  // the Pacific, south
	{1600, 800, false}, // the Indian Ocean
	{2100, 800, false}, // the Pacific, east
	{220, 350, false},  // the Mediterranean
	{300, 370, false},  // the Mediterranean, east
	{160, 300, false},  // the Bay of Biscay
	{320, 760, false},  // the Gulf of Guinea
	{1000, 980, false}, // the Southern Ocean
	{700, 950, false},  // the Southern Ocean, south
}

// largeComponents counts the connected land masses that are at least
// minSize pixels in area.
//
// The coast lines of the map are drawn in other colours, and they break the
// land into many small pieces. Only the large masses are of interest.
func largeComponents(land []byte, width, height int, minSize int) []int {
	seen := make([]byte, len(land))
	stack := make([]int, 0, 4096)
	var sizes []int
	for start := range land {
		if land[start] == 0 || seen[start] != 0 {
			continue
		}
		size := 0
		stack = append(stack[:0], start)
		seen[start] = 1
		for len(stack) > 0 {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			size++
			y, x := i/width, i%width
			for _, n := range [][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
				nx, ny := n[0], n[1]
				if nx < 0 || ny < 0 || nx >= width || ny >= height {
					continue
				}
				j := ny*width + nx
				if land[j] != 0 && seen[j] == 0 {
					seen[j] = 1
					stack = append(stack, j)
				}
			}
		}
		if size >= minSize {
			sizes = append(sizes, size)
		}
	}
	return sizes
}

// le16 reads a little endian sixteen bit number.
func le16(b []byte) uint16 {
	if len(b) < 2 {
		return 0
	}
	return uint16(b[0]) | uint16(b[1])<<8
}

// countComponents counts the connected land masses of a mask.
func countComponents(land []byte, width, height int) (int, int) {
	seen := make([]byte, len(land))
	stack := make([]int, 0, 4096)
	comps := 0
	biggest := 0
	for start := range land {
		if land[start] == 0 || seen[start] != 0 {
			continue
		}
		comps++
		size := 0
		stack = append(stack[:0], start)
		seen[start] = 1
		for len(stack) > 0 {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			size++
			y, x := i/width, i%width
			for _, n := range [][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
				nx, ny := n[0], n[1]
				if nx < 0 || ny < 0 || nx >= width || ny >= height {
					continue
				}
				j := ny*width + nx
				if land[j] != 0 && seen[j] == 0 {
					seen[j] = 1
					stack = append(stack, j)
				}
			}
		}
		if size > biggest {
			biggest = size
		}
	}
	return comps, biggest
}

// decodeCellWith decodes a cell with an explicit arrangement.
func decodeCellWith(rec []byte, patterns [worldMapPatternCount]WorldMapPattern, quads [3][2]int) (WorldMapCell, int, error) {
	var cell WorldMapCell
	p := 0
	for patch := 0; patch < 3; patch++ {
		if p >= len(rec) {
			return cell, p, fmt.Errorf("the record ends inside a patch")
		}
		ctrl := rec[p]
		p++
		low := ctrl & 0x7f
		if low < worldMapPatternControl {
			continue
		}
		index := int(low) - worldMapPatternControl
		if index >= worldMapPatternCount {
			return cell, p, fmt.Errorf("the control byte 0x%02x names a base pattern that does not exist", ctrl)
		}
		var mask [worldMapMaskBytes]byte
		if ctrl&0x80 == 0 {
			if p+worldMapMaskBytes > len(rec) {
				return cell, p, fmt.Errorf("the mask of a patch runs past the end of the record")
			}
			copy(mask[:], rec[p:p+worldMapMaskBytes])
			p += worldMapMaskBytes
		}
		x0, y0 := quads[patch][0], quads[patch][1]
		for r := 0; r < WorldMapPatchSize; r++ {
			for c := 0; c < WorldMapPatchSize; c++ {
				value := patterns[index][r][c]
				k := r*WorldMapPatchSize + c
				if ctrl&0x80 == 0 && mask[k>>3]&(0x80>>uint(k&7)) != 0 {
					if p >= len(rec) {
						return cell, p, fmt.Errorf("the literals of a patch run past the end of the record")
					}
					value = rec[p]
					p++
				}
				cell[y0+r][x0+c] = value
			}
		}
	}
	return cell, p, nil
}
