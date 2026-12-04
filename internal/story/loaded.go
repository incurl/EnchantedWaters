package story

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/peter/enchantedwaters/internal/config"
	"github.com/peter/enchantedwaters/pkg/importer"
)

// LoadedScenario reads the logic of one scenario out of the tables of
// the game.
//
// The tables of the game hold the instructions of every scenario, and
// they are turned into the scenario that the runner walks, so that the
// runner has one way of running the story whether the story comes out of
// the files of the release or out of the tables of the game.
//
// The result is nil when the tables hold no story, and the game runs
// without it in that case.
func LoadedScenario(reg *config.Registry, number int) *importer.StoryScenario {
	if reg == nil || number < 0 || number >= len(reg.OriginalStory) {
		return nil
	}
	instructions := reg.OriginalStory[number]
	if len(instructions) == 0 {
		return nil
	}

	// The instructions are grouped by the block that they belong to,
	// and the blocks are in the order in which the game runs them.
	blocks := map[int][]*config.OriginalStoryInstruction{}
	order := []int{}
	for _, ins := range instructions {
		if _, ok := blocks[ins.Block]; !ok {
			order = append(order, ins.Block)
		}
		blocks[ins.Block] = append(blocks[ins.Block], ins)
	}

	scenario := &importer.StoryScenario{Number: number}
	for _, block := range order {
		scene := importer.StoryScene{Index: block}
		for _, ins := range blocks[block] {
			scene.Instructions = append(scene.Instructions, loadedInstruction(ins))
		}
		scenario.Scenes = append(scenario.Scenes, scene)
	}
	return scenario
}

// loadedInstruction turns one row of the table of the story into an
// instruction of a scenario.
func loadedInstruction(ins *config.OriginalStoryInstruction) importer.StoryInstruction {
	out := importer.StoryInstruction{
		Offset: ins.Offset,
		Opcode: hexByte(ins.Opcode),
	}
	if ins.Opcode == "" {
		// The table holds the opcode in hexadecimal, and a row
		// without one is not an instruction of the story.
		return out
	}
	out.Operand = loadedOperand(ins)
	out.Text = ins.Line
	return out
}

// loadedOperand gives the operand of an instruction of the tables.
//
// The table of the story holds the sub-code and the number of the
// operand, and the operand of the release is the sub-code and the number
// in big endian.
func loadedOperand(ins *config.OriginalStoryInstruction) []byte {
	// The table of the story holds the operand bytes themselves, in
	// hexadecimal, so that the operand of the instruction is the operand
	// of the release and not a number that was made out of the sub-code
	// and the value.
	if ins.Operand != "" {
		return parseHexBytes(ins.Operand)
	}
	out := []byte{hexByte(ins.Sub), byte(ins.Value >> 8), byte(ins.Value)}
	for len(out) < ins.Length {
		out = append(out, 0)
	}
	if len(out) > ins.Length {
		out = out[:ins.Length]
	}
	return out
}

// parseHexBytes reads a text of hexadecimal bytes, separated by spaces.
func parseHexBytes(s string) []byte {
	var out []byte
	for _, part := range strings.Fields(s) {
		v, err := strconv.ParseUint(part, 16, 8)
		if err != nil {
			continue
		}
		out = append(out, byte(v))
	}
	return out
}

// hexByte reads a byte that the tables hold in hexadecimal.
//
// The result is zero when the text is not a byte in hexadecimal.
func hexByte(s string) byte {
	if s == "" {
		return 0
	}
	v, err := strconv.ParseUint(s, 16, 8)
	if err != nil {
		return 0
	}
	return byte(v)
}

// LoadedSummary gives a short description of a scenario.
func LoadedSummary(scenario *importer.StoryScenario) string {
	if scenario == nil {
		return "no story"
	}
	lines := 0
	for _, scene := range scenario.Scenes {
		for _, ins := range scene.Instructions {
			if ins.NamesLine() {
				lines++
			}
		}
	}
	return fmt.Sprintf("the scenario %d, %d blocks and %d lines of the dialogue",
		scenario.Number, len(scenario.Scenes), lines)
}
