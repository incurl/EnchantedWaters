package config

// This file declares the types of the tables that were imported from the
// original game assets.
//
// The data of the original game is *reference material*: it holds the
// original wording of the interface, the original dialogues, the names
// of the colonies and the descriptions of the items. It is imported by
// the asset importer and it is loaded by the runtime, exactly like the
// hand written tables.
//
// The tables are kept in their own namespace (the "original_" prefix) so
// that they never collide with the tables of this project, and so that it
// stays obvious which data comes from where.

// OriginalText is one line of an imported text table.
//
// The tables of the original game are plain lists of strings; the
// identifier is the index of the line in the original table.
// OriginalStoryInstruction is one instruction of the logic of the story
// of the original game.
//
// The story of the release is in seven scenarios, and every scenario is a
// list of blocks of instructions. The instructions of a block are run in
// the order in which the game runs them, and they show the lines of the
// dialogue, they change the state of the story, and they branch.
type OriginalStoryInstruction struct {
	// Scenario is the number of the scenario, from 0 to 6.
	Scenario int `csv:"scenario"`
	// Block is the number of the block in the scenario.
	Block int `csv:"block"`
	// Offset is the offset of the instruction in the block.
	Offset int `csv:"offset"`
	// Opcode is the opcode of the instruction, in hexadecimal.
	Opcode string `csv:"opcode"`
	// Kind is the kind of the block of the instruction, from 0 to 3.
	Kind int `csv:"kind"`
	// Field is the field of the bits 4 and 5 of the opcode.
	Field int `csv:"field"`
	// Command is the command of the instruction.
	Command int `csv:"command"`
	// Sub is the sub-code of the instruction, in hexadecimal.
	Sub string `csv:"sub"`
	// Value is the number of the operand of the instruction.
	Value int `csv:"value"`
	// Line is the line of the dialogue that the instruction names.
	Line string `csv:"line,opt"`
	// Target is the place in the block that a jump or a branch goes to.
	Target int `csv:"target"`
	// Length is the number of the operand bytes of the instruction.
	Length int `csv:"length"`
	// Operand holds the operand bytes of the instruction, in
	// hexadecimal and separated by spaces.
	Operand string `csv:"operand,opt"`
}

type OriginalText struct {
	// ID is the index of the line in the original table.
	ID int `csv:"id"`
	// Text is the text of the line. It is optional, because the original
	// tables contain empty lines.
	Text string `csv:"text,opt"`
}

// The portraits of the speakers of the story that are not in the table of
// the characters.
//
// The release keeps a table of nineteen portraits in its data segment, and
// the two roles that the story names most often are the last two of them.
// The evidence is in docs/story-work-log.md.
const (
	// PortraitHeadTrader is the portrait of the head trader of a port.
	PortraitHeadTrader = 16
	// PortraitOldGuildWorker is the portrait of the old guild worker.
	PortraitOldGuildWorker = 17
)

// storyRolePortraits holds the portraits of the speakers of the story
// that the table of the characters does not hold.
//
// The story names these speakers by their role and not by a name, so they
// are not in the table of the twenty one characters.
var storyRolePortraits = map[string]int{
	"Head Trader":      PortraitHeadTrader,
	"Old Guild Worker": PortraitOldGuildWorker,
}

// PortraitOfSpeaker gives the number of the portrait of a speaker of the
// story.
//
// The name is the name that the dialogue of the story writes, and the
// bars around it are not part of the name.
//
// The result is minus one when the tables hold no portrait for the
// speaker.
func PortraitOfSpeaker(npcs map[string]*OriginalStoryNPC, name string) int {
	if name == "" {
		return -1
	}
	if npc, ok := npcs[name]; ok {
		return npc.Portrait
	}
	if portrait, ok := storyRolePortraits[name]; ok {
		return portrait
	}
	return -1
}

// OriginalStoryNPC is one character of the story of the original game.
//
// The table holds the twenty one characters that the story names: the
// cartographers, the professors, the nobles and the heroines. Every one
// of them has a portrait in the sheet of the portraits, and the dialogue
// of the story names the speaker by the name that this table holds.
type OriginalStoryNPC struct {
	// Name is the name of the character, as the dialogue of the story
	// writes it.
	Name string `csv:"name"`
	// Kind says what kind of character it is.
	//
	// The release uses four values: 0 is the five characters that open
	// the story, 1 is the five cartographers, 255 is the nobles and the
	// heroines, and 2 and 3 are the two professors.
	Kind int `csv:"kind"`
	// Portrait is the number of the portrait of the character in the
	// sheet of the portraits of the release.
	Portrait int `csv:"portrait"`
}

// OriginalColony is one colony or wonder of the original game.
type OriginalColony struct {
	// ID is the index of the colony in the original table.
	ID int `csv:"id"`
	// Name is the name of the colony. It is optional, because the
	// original table ends with empty padding records.
	Name string `csv:"name,opt"`
	// Description is the description of the colony.
	Description string `csv:"description,opt"`
}

// OriginalItemDescription is the description of one item of the original
// game.
//
// The identifier of an item is its index in the original table; the item
// itself is not part of the imported data, only its description.
//
// The file of the items holds the descriptions as a list of strings that
// are separated by NUL bytes, so the importer writes them in the "text"
// column.
type OriginalItemDescription struct {
	// ID is the index of the item in the original table.
	ID int `csv:"id"`
	// Description is the description of the item. It is optional,
	// because the original table contains empty records.
	Description string `csv:"description,opt"`
	// Text is the description in the column of a list of strings.
	Text string `csv:"text,opt"`
}

// DescriptionOf returns the description of the item, whichever column
// holds it.
func (o *OriginalItemDescription) DescriptionOf() string {
	if o.Description != "" {
		return o.Description
	}
	return o.Text
}

// WorldTerrain is the land and sea mask of the world map.
//
// The mask is coarse: every row is a line of cells, and a cell is a block
// of TerrainCellSize pixels of the map. A '#' is land and a '.' is sea.
//
// The mask is derived from the positions of the ports, so the continents
// follow the port clusters of the original world map.
type WorldTerrain struct {
	// Rows holds one line of the mask per row.
	Rows []string
	// CellSize is the size of one cell in map pixels.
	CellSize int
}

// At returns the terrain character of a map position.
//
// The result is '#' for land, '.' for the sea, and it is empty outside of
// the map.
func (t *WorldTerrain) At(x, y int) byte {
	if t == nil || t.CellSize <= 0 || len(t.Rows) == 0 {
		return 0
	}
	cx := x / t.CellSize
	cy := y / t.CellSize
	if cy < 0 || cy >= len(t.Rows) {
		return 0
	}
	row := t.Rows[cy]
	if cx < 0 || cx >= len(row) {
		return 0
	}
	return row[cx]
}

// IsLand reports whether a map position is on land.
func (t *WorldTerrain) IsLand(x, y int) bool { return t.At(x, y) == '#' }

// WorldWind is the wind and the currents of the sea areas of the world map.
//
// The data comes from WINDCUR.DAT of the original game. The world map is
// divided into 30 columns and 15 rows of sea areas, and every sea area
// holds the direction of the wind and its strength, for the summer and for
// the winter, and the direction of the current and its strength.
//
// The directions are numbers from 0 to 7 counted clockwise from the north,
// and the strengths are numbers from 0 to 15.
type WorldWind struct {
	// SummerDirection holds the direction of the wind of the summer.
	SummerDirection []uint8
	// SummerStrength holds the strength of the wind of the summer.
	SummerStrength []uint8
	// WinterDirection holds the direction of the wind of the winter.
	WinterDirection []uint8
	// WinterStrength holds the strength of the wind of the winter.
	WinterStrength []uint8
	// CurrentDirection holds the direction of the currents.
	CurrentDirection []uint8
	// CurrentStrength holds the strength of the currents.
	CurrentStrength []uint8
}

// The geometry of the grid of the sea areas.
//
// The sea areas are squares of the *pixel* grid of the world map, not of
// its tile grid. The executable settles this: the map is 2160 by 1080
// pixels (0x870 by 0x438), the size of a sea area is 0x48, that is 72
// pixels, and the wind record of a sea area is 96 bytes long. Thirty
// columns of 72 pixels are 2160 pixels and fifteen rows of 72 pixels are
// 1080, so the grid covers the whole map exactly.
const (
	// WindColumns and WindRows are the size of the grid of the sea areas.
	WindColumns, WindRows = 30, 15
	// WindSeaAreas is the number of the sea areas of the map.
	WindSeaAreas = WindColumns * WindRows
	// WindSeaAreaSize is the size of a sea area in pixels of the map.
	WindSeaAreaSize = 72
	// WindMaxStrength is the top of the strength scale of the original.
	WindMaxStrength = 15
)

// At returns the wind of the sea area at the given column and row.
//
// The function returns zeroes when the position is outside of the map, so
// a caller never has to check the bounds itself.
//
// The summer is the season of the months from March to August, which is
// how the original game tells the two apart.
func (w *WorldWind) At(column, row int, summer bool) (direction, strength, current int) {
	if w == nil || column < 0 || row < 0 || column >= WindColumns || row >= WindRows {
		return 0, 0, 0
	}
	i := row*WindColumns + column
	if i >= len(w.SummerDirection) || i >= len(w.SummerStrength) {
		return 0, 0, 0
	}
	if summer {
		direction = int(w.SummerDirection[i])
		strength = int(w.SummerStrength[i])
	} else {
		if i >= len(w.WinterDirection) || i >= len(w.WinterStrength) {
			return 0, 0, 0
		}
		direction = int(w.WinterDirection[i])
		strength = int(w.WinterStrength[i])
	}
	current = 0
	if i < len(w.CurrentDirection) {
		current = int(w.CurrentDirection[i])
	}
	return direction, strength, current
}

// SeaArea returns the wind of the sea area that holds a position.
//
// The position is in the pixels of the world map. A sea area is 72 pixels
// square, so the column is the position divided by 72.
func (w *WorldWind) SeaArea(x, y int, summer bool) (direction, strength, current int) {
	return w.At(x/WindSeaAreaSize, y/WindSeaAreaSize, summer)
}

// CurrentStrengthAt returns the strength of the currents of the sea area at
// the given column and row.
func (w *WorldWind) CurrentStrengthAt(column, row int) int {
	if w == nil || column < 0 || row < 0 || column >= WindColumns || row >= WindRows {
		return 0
	}
	i := row*WindColumns + column
	if i >= len(w.CurrentStrength) {
		return 0
	}
	return int(w.CurrentStrength[i])
}
