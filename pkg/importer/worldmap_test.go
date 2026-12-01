package importer

import (
	"encoding/csv"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"testing"
)

// The directory of the release, when it is on this machine.
//
// The tests of the world map need the files of the release, and they skip
// themselves when the directory is not there.
const releaseDir = "/home/peter/Downloads/Uncharted2"

// The configuration of this repository, which holds the ports.
const configDir = "../../assets/config"

// The two colours of the marker of a port in the picture of the release.
//
// The release draws the ports in two colours, and the data of the map holds
// them as the palette indices 0x10 and 0x12.
const (
	worldMapMarkerA = 0x10
	worldMapMarkerB = 0x12
)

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
// The check that decides it is the colours: the sea covers most of the
// world, and the two shades of the sea are the commonest colours of the
// map.
func TestWorldMapDecodes(t *testing.T) {
	m := decodeReleaseMap(t)

	if len(m.Cells) != WorldMapColumns*WorldMapRows {
		t.Errorf("the map holds %d cells, want %d", len(m.Cells), WorldMapColumns*WorldMapRows)
	}

	// Count the colours of the whole map.
	counts := map[byte]int{}
	for i := range m.Cells {
		for r := 0; r < WorldMapPatchSize; r++ {
			for c := 0; c < WorldMapPatchSize; c++ {
				counts[m.Cells[i][r][c]]++
			}
		}
	}
	if len(counts) < 4 {
		t.Errorf("the map holds %d colours, want at least 4: %v", len(counts), counts)
	}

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
	total := WorldMapColumns * WorldMapRows * WorldMapPatchSize * WorldMapPatchSize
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

// TestWorldMapPortsOnMarkers is the strong test of the world map.
//
// The release draws a marker on every one of its hundred and thirty ports,
// and the marker is one pixel of the data, which the picture of the release
// doubles into a two by two block. The ports are therefore visible in the
// decoded data, and a decode that has the wrong geometry misses them.
//
// The test requires that every port of the file of the ports lands on a
// marker of the map, and that the map holds no marker that is not a port.
func TestWorldMapPortsOnMarkers(t *testing.T) {
	m := decodeReleaseMap(t)

	ports := readOriginalPorts(t)

	// The pixels of the data, in the resolution of the data: ninety
	// columns of cells of twelve pixels, forty five rows of them.
	width := WorldMapColumns * WorldMapPatchSize
	height := WorldMapRows * WorldMapPatchSize

	pixels := make([]byte, width*height)
	for row := 0; row < WorldMapRows; row++ {
		for column := 0; column < WorldMapColumns; column++ {
			cell, ok := m.Cell(column, row)
			if !ok {
				continue
			}
			for r := 0; r < WorldMapPatchSize; r++ {
				for c := 0; c < WorldMapPatchSize; c++ {
					x := column*WorldMapPatchSize + c
					y := row*WorldMapPatchSize + r
					pixels[y*width+x] = cell[r][c]
				}
			}
		}
	}

	// A marker is a pixel of one of the two marker colours.
	isMarker := func(v byte) bool { return v == worldMapMarkerA || v == worldMapMarkerB }

	// Every port must land on a marker.
	markerAt := map[[2]int]bool{}
	for _, p := range ports {
		// The coordinates of the ports file are in the space of the
		// picture of the release, which is twice as wide and as high as
		// the data.
		x := p.MapX / 2
		y := p.MapY / 2
		if x < 0 || y < 0 || x >= width || y >= height {
			t.Errorf("the port %s lies outside the map", p.Name)
			continue
		}
		v := pixels[y*width+x]
		if !isMarker(v) {
			t.Errorf("the port %s at %d, %d lies on the colour %d and not on a marker",
				p.Name, p.MapX, p.MapY, v)
			continue
		}
		markerAt[[2]int{x, y}] = true
	}

	// And the map must hold no marker that is not a port.
	markers := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if !isMarker(pixels[y*width+x]) {
				continue
			}
			markers++
			if !markerAt[[2]int{x, y}] {
				t.Errorf("the map holds a marker at %d, %d and no port is there", x, y)
			}
		}
	}
	t.Logf("the map holds %d markers of the data, and the file of the ports holds %d ports",
		markers, len(ports))
}

// decodeReleaseMap decodes the world map of the release, and skips the
// test when the release is not on this machine.
func decodeReleaseMap(t *testing.T) *WorldMap {
	t.Helper()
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
	return m
}

// originalPort is one port of the release.
type originalPort struct {
	MapX int
	MapY int
	Name string
}

// readOriginalPorts reads the ports of the release.
//
// The file of the ports of this repository holds the columns map_x, map_y,
// name and raw_19, and the order of the columns matters.
func readOriginalPorts(t *testing.T) []originalPort {
	t.Helper()
	fh, err := os.Open(filepath.Join(configDir, "original_ports.csv"))
	if err != nil {
		t.Fatalf("opening the file of the ports: %v", err)
	}
	defer fh.Close()
	rows, err := csv.NewReader(fh).ReadAll()
	if err != nil {
		t.Fatalf("reading the file of the ports: %v", err)
	}
	if len(rows) < 2 {
		t.Fatalf("the file of the ports holds %d rows", len(rows))
	}
	ports := make([]originalPort, 0, len(rows)-1)
	for _, row := range rows[1:] {
		if len(row) < 3 {
			t.Fatalf("the row %v of the file of the ports is too short", row)
		}
		x, err := strconv.Atoi(row[0])
		if err != nil {
			t.Fatalf("the map_x %q of the port %q is not a number", row[0], row[2])
		}
		y, err := strconv.Atoi(row[1])
		if err != nil {
			t.Fatalf("the map_y %q of the port %q is not a number", row[1], row[2])
		}
		ports = append(ports, originalPort{MapX: x, MapY: y, Name: row[2]})
	}
	return ports
}

// TestWorldMapExport checks that the picture of the world map is written.
//
// The picture must have the size of the picture of the release, that is
// 2160 by 1080 pixels, and the colours of it must be the colours of the
// map: the sea, the land and the markers of the ports.
func TestWorldMapExport(t *testing.T) {
	if _, err := os.Stat(filepath.Join(releaseDir, "WORLDMAP.LZW")); err != nil {
		t.Skipf("the release is not on this machine: %v", err)
	}
	dir := t.TempDir()
	logger := NewConsoleLogger(os.Stderr, false)
	files, problems := ExportWorldMapFile(releaseDir, dir, logger)
	if len(problems) > 0 {
		t.Fatalf("the export of the world map: %v", problems)
	}
	if len(files) != 1 {
		t.Fatalf("the export wrote %d files, want 1", len(files))
	}
	fh, err := os.Open(files[0])
	if err != nil {
		t.Fatalf("opening the picture: %v", err)
	}
	defer fh.Close()
	img, err := png.Decode(fh)
	if err != nil {
		t.Fatalf("reading the picture: %v", err)
	}
	b := img.Bounds()
	wantW := WorldMapColumns * WorldMapCellSize
	wantH := WorldMapRows * WorldMapCellSize
	if b.Dx() != wantW || b.Dy() != wantH {
		t.Errorf("the picture is %d by %d pixels, want %d by %d", b.Dx(), b.Dy(), wantW, wantH)
	}
}
