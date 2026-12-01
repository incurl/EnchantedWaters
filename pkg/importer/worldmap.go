package importer

import (
	"encoding/csv"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
)

// This file implements the decoder of the world map of the original game.
//
// The map is the file WORLDMAP.LZW. It is an LS11 file of three blocks,
// and the three blocks are the three vertical strips of the world: the map
// is 90 columns of cells wide and 45 rows of them tall, and a strip is 30
// columns wide.
//
// A strip is
//
//	bytes 0..2700    1350 little endian sixteen bit numbers
//	bytes 2700..     the records of the cells
//
// The numbers are the offsets of the 1350 cell records, relative to the
// end of the table, so the record of the cell i begins at table[i] + 2700.
// The cells run row by row, thirty to a row.
//
// A cell record holds one patch of twelve by twelve pixels, and the patch
// is doubled in both directions when the picture is drawn, so a cell is
// twenty four by twenty four pixels of the picture.
//
// A patch begins with a control byte:
//
//	- the low seven bits, when they are 0x78 or more, select one of the
//	  eight base patterns of twelve by twelve pixels; the index is the low
//	  seven bits minus 0x78;
//	- bit 7 set means that the whole patch is the base pattern and
//	  nothing else follows;
//	- bit 7 clear means that eighteen mask bytes follow, one bit for
//	  every pixel of the patch, and then one literal byte for every set
//	  bit of the mask, in reading order, most significant bit first;
//	- a control byte whose low seven bits are below 0x78 leaves the
//	  patch empty.
//
// The eight base patterns live in the data segment of MAIN.EXE and not in
// a file of the release. The decoder of the release reaches them at
// DS:0x6C94 and adds the index times 144, and because the control byte of
// a base pattern is 0x78 to 0x7F, the eight patterns are at
// DS:0x6C94 + 0x78 * 144 = DS:0xB014 and 144 bytes apart. This project
// reads them out of the executable.

// The geometry of the map of the release.
//
// A cell of the map is twelve by twelve pixels of the picture of the
// release, and it is doubled in both directions when it is drawn, so the
// picture of the whole world is 2160 by 1080 pixels.
const (
	// WorldMapCellSize is the size of a cell of the map in the pixels of
	// the picture of the release.
	WorldMapCellSize = 24
	// WorldMapColumns is the number of columns of the whole map.
	WorldMapColumns = 90
	// WorldMapRows is the number of rows of the whole map.
	WorldMapRows = 45
	// WorldMapStripColumns is the number of columns in one strip.
	WorldMapStripColumns = 30
	// WorldMapStripRows is the number of rows in one strip.
	WorldMapStripRows = 45
	// WorldMapStripCount is the number of strips.
	WorldMapStripCount = 3
	// worldMapCellsPerStrip is the number of cells in one strip.
	worldMapCellsPerStrip = WorldMapStripColumns * WorldMapStripRows
	// worldMapTableSize is the size of the offset table of a strip.
	worldMapTableSize = worldMapCellsPerStrip * 2
)

// The geometry of a cell.
//
// A cell holds one patch of twelve by twelve pixels. The decoder of the
// release writes the twelve rows of the patch into a buffer whose row has a
// stride of thirty six bytes, and it fills the buffer a group of three
// cells at a time, so a group of three cells covers one row of a block of
// three by three cells.
const (
	// WorldMapPatchSize is the size of a patch in pixels.
	WorldMapPatchSize = 12
	// worldMapMaskBytes is the size of the mask of a patch. The mask
	// holds one bit for every pixel of the patch, and the patch has a
	// hundred and forty four of them.
	worldMapMaskBytes = WorldMapPatchSize * WorldMapPatchSize / 8
)

// The base patterns of the cell decoder.
const (
	// worldMapPatternCount is the number of base patterns.
	worldMapPatternCount = 8
	// worldMapPatternSize is the size of one base pattern in bytes.
	worldMapPatternSize = WorldMapPatchSize * WorldMapPatchSize
	// worldMapPatternControl is the control byte of the first pattern.
	// The index of a pattern is the low seven bits of the control byte
	// minus this value.
	worldMapPatternControl = 0x78
)

// The offsets of the base patterns in the data segment of MAIN.EXE.
const (
	// worldMapPatternTable is the address the decoder of the release adds
	// the index times 144 to. It is the base of that arithmetic and not
	// the address of the first pattern, which is at this address plus
	// 0x78 times 144.
	worldMapPatternTable = 0x6C94
	// worldMapDataSegment is the paragraph address of the data segment.
	worldMapDataSegment = 0x3657
	// worldMapLoadModule is the file offset of the load module.
	worldMapLoadModule = 22016
)

// WorldMapFile is the name of the picture of the world map.
const WorldMapFile = "worldmap.png"

// WorldMapPattern is one of the eight base patterns of the cell decoder.
//
// The pattern holds the twelve rows of twelve pixels of a patch, each
// pixel being a palette index.
type WorldMapPattern [WorldMapPatchSize][WorldMapPatchSize]byte

// WorldMapCell is the picture of one cell of the map.
//
// The cell holds one patch of twelve by twelve pixels, in the resolution
// of the data of the release. The picture of the release doubles the cell
// in both directions, so a cell is twenty four by twenty four pixels of
// the picture.
type WorldMapCell [WorldMapPatchSize][WorldMapPatchSize]byte

// WorldMap is the decoded picture of the whole world map.
//
// The map is ninety columns of cells wide and forty five rows of them
// tall.
type WorldMap struct {
	// Cells holds the cells of the map, row by row.
	Cells []WorldMapCell
	// Patterns holds the eight base patterns of the decoder.
	Patterns [worldMapPatternCount]WorldMapPattern
}

// Cell returns the cell at a column and a row.
func (m *WorldMap) Cell(column, row int) (WorldMapCell, bool) {
	if column < 0 || column >= WorldMapColumns || row < 0 || row >= WorldMapRows {
		return WorldMapCell{}, false
	}
	i := row*WorldMapColumns + column
	if i >= len(m.Cells) {
		return WorldMapCell{}, false
	}
	return m.Cells[i], true
}

// ReadWorldMapPatterns reads the eight base patterns out of the data
// segment of MAIN.EXE.
//
// The function returns the patterns and the error. The executable is the
// only source of the patterns: they are not in any file of the release.
func ReadWorldMapPatterns(mainEXE []byte) ([worldMapPatternCount]WorldMapPattern, error) {
	var out [worldMapPatternCount]WorldMapPattern
	base, err := worldMapDataSegmentOffset(mainEXE)
	if err != nil {
		return out, err
	}
	for i := 0; i < worldMapPatternCount; i++ {
		off := base + worldMapPatternTable + (worldMapPatternControl+i)*worldMapPatternSize
		if off+worldMapPatternSize > len(mainEXE) {
			return out, fmt.Errorf("the base pattern %d lies past the end of the executable", i)
		}
		for r := 0; r < WorldMapPatchSize; r++ {
			for c := 0; c < WorldMapPatchSize; c++ {
				out[i][r][c] = mainEXE[off+r*WorldMapPatchSize+c]
			}
		}
	}
	return out, nil
}

// worldMapDataSegmentOffset returns the file offset of the image of the
// data segment of MAIN.EXE.
//
// The data segment is at the paragraph address 0x3657 relative to the load
// module, and the load module starts at the file offset 22016. The units of
// the program tile the load module exactly, so the image of the data
// segment is at 22016 + 0x3657 * 16.
func worldMapDataSegmentOffset(mainEXE []byte) (int, error) {
	if len(mainEXE) < 0x40 {
		return 0, fmt.Errorf("the executable is too short to hold a header")
	}
	// The header of the MZ format: e_cparhdr is the size of the header in
	// paragraphs.
	headerParas := int(mainEXE[0x08]) | int(mainEXE[0x09])<<8
	header := headerParas * 16
	if header <= 0 || header > len(mainEXE) {
		return 0, fmt.Errorf("the header of the executable is %d bytes, which is not sensible", header)
	}
	off := header + worldMapDataSegment*16
	if off >= len(mainEXE) {
		return 0, fmt.Errorf("the image of the data segment lies past the end of the executable")
	}
	return off, nil
}

// DecodeWorldMap decodes the picture of the world map.
//
// The map file is an LS11 file of three blocks, and the patterns are the
// eight base patterns of the cell decoder.
func DecodeWorldMap(mapFile []byte, patterns [worldMapPatternCount]WorldMapPattern) (*WorldMap, error) {
	f, err := ParseLS(mapFile)
	if err != nil {
		return nil, fmt.Errorf("the world map: %w", err)
	}
	if len(f.Blocks) != WorldMapStripCount {
		return nil, fmt.Errorf("the world map has %d strips, want %d", len(f.Blocks), WorldMapStripCount)
	}
	strips, err := DecodeLS(f, mapFile)
	if err != nil {
		return nil, fmt.Errorf("the world map: %w", err)
	}
	m := &WorldMap{Patterns: patterns}
	m.Cells = make([]WorldMapCell, WorldMapColumns*WorldMapRows)
	for i, strip := range strips {
		if err := m.decodeStrip(i, strip); err != nil {
			return nil, fmt.Errorf("strip %d: %w", i, err)
		}
	}
	return m, nil
}

// decodeStrip decodes one vertical strip of the map into the cells.
func (m *WorldMap) decodeStrip(index int, strip []byte) error {
	if len(strip) < worldMapTableSize {
		return fmt.Errorf("the strip holds %d bytes, want at least %d", len(strip), worldMapTableSize)
	}
	// The offset table.
	offsets := make([]int, worldMapCellsPerStrip)
	for i := range offsets {
		offsets[i] = int(strip[i*2]) | int(strip[i*2+1])<<8
	}
	// The base of the records.
	base := worldMapTableSize
	for i := 0; i < worldMapCellsPerStrip; i++ {
		start := base + offsets[i]
		if start > len(strip) {
			return fmt.Errorf("the record of the cell %d lies past the end of the strip", i)
		}
		// The record of a cell runs to the record of the next cell, and
		// the table gives the offset of each of them. The last record of
		// the strip runs to the end of the strip.
		end := len(strip)
		if i+1 < worldMapCellsPerStrip {
			end = base + offsets[i+1]
			if end > len(strip) {
				end = len(strip)
			}
		}
		if end < start {
			return fmt.Errorf("the record of the cell %d ends before it begins", i)
		}
		cell, used, err := m.decodeCell(strip[start:end])
		if err != nil {
			return fmt.Errorf("the cell %d: %w", i, err)
		}
		// The record of a cell holds exactly one patch, so the bytes that
		// are left over are a fault in the file. The check keeps a wrong
		// reading of the format from passing unnoticed.
		if used != end-start {
			return fmt.Errorf("the cell %d: the patch uses %d bytes of a record of %d", i, used, end-start)
		}
		// The strip holds the columns 30 * index to 30 * index + 29.
		column := (i % WorldMapStripColumns) + WorldMapStripColumns*index
		row := i / WorldMapStripColumns
		m.Cells[row*WorldMapColumns+column] = cell
	}
	return nil
}

// decodeCell decodes one cell of the map.
//
// The record of a cell holds exactly one patch: a control byte, then the
// mask of the patch and its literals. The mask is present only when the
// seventh bit of the control byte is clear, and it is one bit for every
// pixel of the patch, the bits running on from the first byte to the last,
// most significant bit first.
//
// The function returns the cell and the number of bytes it used.
func (m *WorldMap) decodeCell(rec []byte) (WorldMapCell, int, error) {
	var cell WorldMapCell
	if len(rec) == 0 {
		return cell, 0, fmt.Errorf("the record is empty")
	}
	p := 0
	ctrl := rec[p]
	p++
	low := ctrl & 0x7f
	if low < worldMapPatternControl {
		// An empty patch: the cell is left as it is.
		return cell, p, nil
	}
	index := int(low) - worldMapPatternControl
	if index >= worldMapPatternCount {
		return cell, p, fmt.Errorf("the control byte 0x%02x names a base pattern that does not exist", ctrl)
	}
	// The mask of the patch: eighteen bytes, which is one bit for each of
	// the one hundred and forty four pixels of the patch. The bits run on
	// from the first byte to the last, most significant bit first, so the
	// bit of the pixel k is the bit k of the mask.
	var mask [worldMapMaskBytes]byte
	if ctrl&0x80 == 0 {
		if p+worldMapMaskBytes > len(rec) {
			return cell, p, fmt.Errorf("the mask of a patch runs past the end of the record")
		}
		copy(mask[:], rec[p:p+worldMapMaskBytes])
		p += worldMapMaskBytes
	}
	for r := 0; r < WorldMapPatchSize; r++ {
		for c := 0; c < WorldMapPatchSize; c++ {
			value := m.Patterns[index][r][c]
			k := r*WorldMapPatchSize + c
			if ctrl&0x80 == 0 && mask[k>>3]&(0x80>>uint(k&7)) != 0 {
				if p >= len(rec) {
					return cell, p, fmt.Errorf("the literals of a patch run past the end of the record")
				}
				value = rec[p]
				p++
			}
			cell[r][c] = value
		}
	}
	return cell, p, nil
}

// ExportWorldMapFile decodes the world map and writes it as a picture.
//
// The function needs the executable of the release, because the eight base
// patterns of the decoder live in its data segment and not in a file of the
// release. The picture is written as a PNG into the directory of the
// pictures.
//
// The function returns the paths of the written files and the problems that
// stopped it, in the manner of the other exporters.
func ExportWorldMapFile(rawDir, outDir string, log Logger) (files, problems []string) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, []string{fmt.Sprintf("create %s: %v", outDir, err)}
	}
	mainEXE, err := os.ReadFile(filepath.Join(rawDir, "MAIN.EXE"))
	if err != nil {
		return nil, []string{fmt.Sprintf("the world map: %v", err)}
	}
	path, err := ExportWorldMap(rawDir, outDir, mainEXE, log)
	if err != nil {
		return nil, []string{fmt.Sprintf("the world map: %v", err)}
	}
	return []string{path}, nil
}

// ExportWorldMap decodes the world map and writes it as a picture.
//
// The function needs the palette of the original game, and it writes the
// picture as a PNG.
func ExportWorldMap(rawDir, outDir string, mainEXE []byte, log Logger) (string, error) {
	data, err := os.ReadFile(filepath.Join(rawDir, "WORLDMAP.LZW"))
	if err != nil {
		return "", fmt.Errorf("reading WORLDMAP.LZW: %w", err)
	}
	patterns, err := ReadWorldMapPatterns(mainEXE)
	if err != nil {
		return "", fmt.Errorf("reading the base patterns: %w", err)
	}
	m, err := DecodeWorldMap(data, patterns)
	if err != nil {
		return "", fmt.Errorf("decoding the world map: %w", err)
	}
	img := image.NewPaletted(
		image.Rect(0, 0, WorldMapColumns*WorldMapCellSize, WorldMapRows*WorldMapCellSize),
		worldMapPalette(m))
	// The cells of the data are twelve by twelve pixels, and the picture
	// of the release doubles them in both directions, so a cell covers
	// twenty four by twenty four pixels of the picture.
	for row := 0; row < WorldMapRows; row++ {
		for column := 0; column < WorldMapColumns; column++ {
			cell, ok := m.Cell(column, row)
			if !ok {
				continue
			}
			for r := 0; r < WorldMapPatchSize; r++ {
				for c := 0; c < WorldMapPatchSize; c++ {
					value := cell[r][c]
					for dy := 0; dy < 2; dy++ {
						for dx := 0; dx < 2; dx++ {
							img.SetColorIndex(
								column*WorldMapCellSize+c*2+dx,
								row*WorldMapCellSize+r*2+dy,
								value)
						}
					}
				}
			}
		}
	}
	path := filepath.Join(outDir, WorldMapFile)
	if err := writePNG(path, img); err != nil {
		return "", err
	}
	log.Info("the world map: %d cells of %d by %d pixels, %d by %d pixels in all",
		len(m.Cells), WorldMapPatchSize, WorldMapPatchSize,
		WorldMapColumns*WorldMapCellSize, WorldMapRows*WorldMapCellSize)
	return path, nil
}

// The colours of the picture of the world map.
//
// The colour of the map of the release is not in a file of the release: the
// game builds the palette of the VGA adapter at run time and draws the map
// with it. What the format does settle is the meaning of the colours, and
// the picture of this project follows that meaning.
//
// The colour 0x00 is the sea and the colour 0x0F is the land: the Sahara,
// Greenland and the Amazon hold the second and the middle of the Atlantic,
// the Pacific and the Indian Ocean hold the first. The colours 0x10 and
// 0x12 are the markers of the ports.
//
// The other colours of the map are the shading of the two grounds, and
// each of them belongs to the ground it touches most. The function
// worldMapPalette finds that out from the map itself and gives every
// colour a shade of the ground it belongs to.
const (
	// worldMapSea is the colour of the open sea.
	worldMapSea = 0x00
	// worldMapLand is the colour of the land.
	worldMapLand = 0x0f
	// worldMapMarkerA and worldMapMarkerB are the colours of the markers
	// of the ports. The release draws a marker on every one of its
	// hundred and thirty ports, and the marker stands on the coast.
	worldMapMarkerA = 0x10
	worldMapMarkerB = 0x12
)

// worldMapPalette builds the palette of the picture of the world map.
//
// The map is read twice: once to count, for every colour, how many of its
// pixels touch the sea and how many touch the land, and once to write the
// picture. A colour that touches more of the land than of the sea is a
// shade of the land, and the other way about.
func worldMapPalette(m *WorldMap) color.Palette {
	width := WorldMapColumns * WorldMapPatchSize
	height := WorldMapRows * WorldMapPatchSize

	// The colour of every pixel of the map.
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

	// The number of neighbours of the sea and of the land, for every
	// colour of the map.
	sea := map[byte]int{}
	land := map[byte]int{}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			value := pixels[y*width+x]
			if value == worldMapSea || value == worldMapLand {
				continue
			}
			for _, n := range [][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
				nx, ny := n[0], n[1]
				if nx < 0 || ny < 0 || nx >= width || ny >= height {
					continue
				}
				switch pixels[ny*width+nx] {
				case worldMapLand:
					land[value]++
				case worldMapSea:
					sea[value]++
				}
			}
		}
	}

	palette := make(color.Palette, 256)
	for i := range palette {
		palette[i] = worldMapShadeSea
	}
	palette[worldMapLand] = worldMapShadeLand
	palette[0x0e] = worldMapShadeLandLight
	palette[0x0d] = worldMapShadeMountain
	palette[0x10] = worldMapShadePort
	palette[0x12] = worldMapShadePortFar
	for value := range land {
		if value == worldMapLand || value == 0x0e || value == 0x0d ||
			value == 0x10 || value == 0x12 {
			continue
		}
		if land[value] > sea[value] {
			palette[value] = worldMapShadeLand
		}
	}
	return palette
}

// The shades of the picture of the world map.
var (
	worldMapShadeSea       = color.RGBA{0x1a, 0x33, 0x5c, 0xff}
	worldMapShadeSeaDeep   = color.RGBA{0x10, 0x22, 0x40, 0xff}
	worldMapShadeCoast     = color.RGBA{0x2f, 0x5c, 0x8a, 0xff}
	worldMapShadeLand      = color.RGBA{0x4a, 0x5d, 0x33, 0xff}
	worldMapShadeLandLight = color.RGBA{0x6b, 0x7a, 0x45, 0xff}
	worldMapShadeMountain  = color.RGBA{0x77, 0x77, 0x80, 0xff}
	worldMapShadePort      = color.RGBA{0xd8, 0x9b, 0x3c, 0xff}
	worldMapShadePortFar   = color.RGBA{0xc0, 0x50, 0x50, 0xff}
)

// The geometry of the land and sea mask of the world map.
//
// The mask of this project is coarse: it is a land and sea mask and not a
// picture, and one cell of it covers a block of the picture of the release.
const (
	// WorldMapTerrainCellSize is the size of one cell of the mask in the
	// pixels of the picture of the release.
	WorldMapTerrainCellSize = 20
)

// WorldMapTerrainRows is the number of rows of the mask.
const WorldMapTerrainRows = WorldMapRows * WorldMapCellSize / WorldMapTerrainCellSize

// WorldMapTerrainColumns is the number of columns of the mask.
const WorldMapTerrainColumns = WorldMapColumns * WorldMapCellSize / WorldMapTerrainCellSize

// WorldMapTerrainFile is the name of the file of the land and sea mask.
const WorldMapTerrainFile = "world_terrain.csv"

// ExportWorldMapTerrain writes the land and sea mask of the world map.
//
// The mask is the coastline of the release itself, and not a guess from
// the positions of the ports: a cell of the mask is land when the land of
// the map covers the greater part of it.
//
// The function returns the paths of the written files and the problems that
// stopped it, in the manner of the other exporters.
func ExportWorldMapTerrain(rawDir, outDir string, log Logger) (files, problems []string) {
	mainEXE, err := os.ReadFile(filepath.Join(rawDir, "MAIN.EXE"))
	if err != nil {
		return nil, []string{fmt.Sprintf("the coastline: %v", err)}
	}
	data, err := os.ReadFile(filepath.Join(rawDir, "WORLDMAP.LZW"))
	if err != nil {
		return nil, []string{fmt.Sprintf("the coastline: %v", err)}
	}
	patterns, err := ReadWorldMapPatterns(mainEXE)
	if err != nil {
		return nil, []string{fmt.Sprintf("the coastline: %v", err)}
	}
	m, err := DecodeWorldMap(data, patterns)
	if err != nil {
		return nil, []string{fmt.Sprintf("the coastline: %v", err)}
	}
	rows := worldMapTerrainRows(m)
	path := filepath.Join(outDir, WorldMapTerrainFile)
	if err := writeCSVTable(path, []string{"row", "terrain"}, rows); err != nil {
		return nil, []string{fmt.Sprintf("the coastline: %v", err)}
	}
	land := 0
	for _, r := range rows {
		for i := 0; i < len(r[1]); i++ {
			if r[1][i] == '#' {
				land++
			}
		}
	}
	log.Info("the coastline: %d cells of %d pixels, %d of them land",
		WorldMapTerrainColumns*WorldMapTerrainRows, WorldMapTerrainCellSize, land)
	return []string{path}, nil
}

// worldMapTerrainRows builds the rows of the land and sea mask.
//
// The map of the data is in the resolution of the data, that is half of
// the picture of the release in both directions, and the cell of the mask
// covers twenty pixels of the picture, that is ten of the data.
func worldMapTerrainRows(m *WorldMap) [][]string {
	const dataCell = WorldMapTerrainCellSize / 2
	rows := make([][]string, 0, WorldMapTerrainRows)
	for ty := 0; ty < WorldMapTerrainRows; ty++ {
		line := make([]byte, WorldMapTerrainColumns)
		for tx := 0; tx < WorldMapTerrainColumns; tx++ {
			land, sea := 0, 0
			for dy := 0; dy < dataCell; dy++ {
				for dx := 0; dx < dataCell; dx++ {
					// The mask is in the space of the picture of the
					// release, and the map of the data is half of
					// the picture in both directions.
					column := (tx*dataCell + dx) / WorldMapPatchSize
					row := (ty*dataCell + dy) / WorldMapPatchSize
					cell, ok := m.Cell(column, row)
					if !ok {
						continue
					}
					// The cell of the map is twelve by twelve pixels of
					// the data, and the mask counts the pixels of the
					// picture, that is four of them each.
					for r := 0; r < WorldMapPatchSize; r++ {
						for c := 0; c < WorldMapPatchSize; c++ {
							switch cell[r][c] {
							case worldMapLand:
								land++
							case worldMapSea:
								sea++
							case worldMapMarkerA, worldMapMarkerB:
								// A marker of a port stands on the
								// coast, so it counts for the sea
								// and for the land alike.
								land++
								sea++
							}
						}
					}
				}
			}
			if land > sea {
				line[tx] = '#'
			} else {
				line[tx] = '.'
			}
		}
		rows = append(rows, []string{strconv.Itoa(ty), string(line)})
	}
	return rows
}

// writeCSVTable writes a table as a CSV file.
//
// The file has a header row and one row for every record, and the rows are
// written in the order they are given.
func writeCSVTable(path string, header []string, rows [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer f.Close()
	cw := csv.NewWriter(f)
	cw.UseCRLF = false
	if err := cw.Write(header); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := cw.WriteAll(rows); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return cw.Error()
}
