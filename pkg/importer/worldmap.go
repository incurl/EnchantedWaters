package importer

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
)

// This file implements the decoder of the world map of the original game.
//
// The map is the file WORLDMAP.LZW. It is an LS11 file of three blocks,
// and the three blocks are the three vertical strips of the world: the map
// is 90 columns of 24 by 24 pixels wide and 45 rows of them tall, and a
// strip is 30 columns wide.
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
// A cell record holds three sub-records, and each of them paints a patch
// of twelve by twelve pixels. The sub-records are the four quadrants of
// the cell, and the three of them that are not empty are the three
// quadrants that the original data uses.
//
// A sub-record begins with a control byte:
//
//	- the low seven bits, when they are 0x78 or more, select one of the
//	  eight base patterns of twelve by twelve pixels; the index is the low
//	  seven bits minus 0x78;
//	- bit 7 set means that the whole patch is the base pattern and
//	  nothing else follows;
//	- bit 7 clear means that twelve mask bytes follow, one per row of
//	  the patch, and then one literal byte for every set bit of the mask,
//	  in reading order, most significant bit first;
//	- a control byte whose low seven bits are below 0x78 leaves the
//	  sub-record empty.
//
// The eight base patterns live in the data segment of MAIN.EXE and not in
// a file of the release. The decoder of the release reaches them at
// DS:0x6C94 and adds the index times 144, and because the control byte of
// a base pattern is 0x78 to 0x7F, the eight patterns are at
// DS:0x6C94 + 0x78 * 144 = DS:0xB014 and 144 bytes apart. This project
// reads them out of the executable.

// The geometry of the map of the release.
const (
	// WorldMapCellSize is the size of a cell of the map in pixels.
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
const (
	// WorldMapPatchSize is the size of a patch in pixels.
	WorldMapPatchSize = 12
	// worldMapPatches is the number of patches in a cell.
	worldMapPatches = 4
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
// The cell is twenty four pixels square and holds palette indices.
type WorldMapCell [WorldMapCellSize][WorldMapCellSize]byte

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
		_ = used
		// The strip holds the columns 30 * index to 30 * index + 29.
		column := (i % WorldMapStripColumns) + WorldMapStripColumns*index
		row := i / WorldMapStripColumns
		m.Cells[row*WorldMapColumns+column] = cell
	}
	return nil
}

// decodeCell decodes one cell of the map.
//
// The record of a cell holds one, two or three sub-records, and the record
// ends where the record of the next cell begins. A sub-record is a patch of
// the cell: a control byte, then the mask and the literals of the patch.
//
// The function returns the cell and the number of bytes it used.
func (m *WorldMap) decodeCell(rec []byte) (WorldMapCell, int, error) {
	var cell WorldMapCell
	p := 0
	for patch := 0; p < len(rec); patch++ {
		if patch >= worldMapPatches {
			return cell, p, fmt.Errorf("the record holds more than %d patches", worldMapPatches)
		}
		ctrl := rec[p]
		p++
		low := ctrl & 0x7f
		if low < worldMapPatternControl {
			// An empty patch: the quadrant is left alone.
			continue
		}
		index := int(low) - worldMapPatternControl
		if index >= worldMapPatternCount {
			return cell, p, fmt.Errorf("the control byte 0x%02x names a base pattern that does not exist", ctrl)
		}
		// The mask of the patch: eighteen bytes, which is one bit for
		// each of the one hundred and forty four pixels of the patch.
		// The bits run on from the first byte to the last, most
		// significant bit first, so the bit of the pixel k is the bit
		// k of the mask.
		var mask [worldMapMaskBytes]byte
		if ctrl&0x80 == 0 {
			if p+worldMapMaskBytes > len(rec) {
				return cell, p, fmt.Errorf("the mask of a patch runs past the end of the record")
			}
			copy(mask[:], rec[p:p+worldMapMaskBytes])
			p += worldMapMaskBytes
		}
		// The quadrant of the cell that the patch covers. The three
		// patches of a record are the three quadrants that the original
		// data uses, and they are laid out as the two halves of the
		// left column and then the two halves of the right column.
		x0, y0 := patch&1, (patch>>1)&1
		x0 *= WorldMapPatchSize
		y0 *= WorldMapPatchSize
		for r := 0; r < WorldMapPatchSize; r++ {
			for c := 0; c < WorldMapPatchSize; c++ {
				value := m.Patterns[index][r][c]
				// The bit of the pixel in the mask is the bit of the
				// one hundred and forty four, counted from the top
				// left of the patch.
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

// ExportWorldMap decodes the world map and writes it as a picture.
//
// The function needs the palette of the original game, and it writes the
// picture as a PNG.
func ExportWorldMap(rawDir, outDir string, mainEXE []byte, pal *Palette, log Logger) (string, error) {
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
		make(color.Palette, 256))
	if pal != nil {
		for i := 0; i < len(pal.Colors) && i < len(img.Palette); i++ {
			img.Palette[i] = pal.Colors[i]
		}
	}
	for row := 0; row < WorldMapRows; row++ {
		for column := 0; column < WorldMapColumns; column++ {
			cell, ok := m.Cell(column, row)
			if !ok {
				continue
			}
			for r := 0; r < WorldMapCellSize; r++ {
				for c := 0; c < WorldMapCellSize; c++ {
					img.SetColorIndex(column*WorldMapCellSize+c, row*WorldMapCellSize+r, cell[r][c])
				}
			}
		}
	}
	path := filepath.Join(outDir, WorldMapFile)
	if err := writePNG(path, img); err != nil {
		return "", err
	}
	log.Info("the world map: %d cells of %d by %d pixels, %d by %d pixels in all",
		len(m.Cells), WorldMapCellSize, WorldMapCellSize,
		WorldMapColumns*WorldMapCellSize, WorldMapRows*WorldMapCellSize)
	return path, nil
}
