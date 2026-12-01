package importer

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
)

// This file reads the story of the original game.
//
// # The two files of a scenario
//
// The story of the original game is in seven scenarios, and every scenario
// is in two files of the release:
//
//	SNR0.DAT to SNR6.DAT   the logic of the scenes
//	SNR0.MES to SNR6.MES   the text of the dialogues
//
// The text of the dialogues is a table of four byte offsets into itself,
// big endian, and the strings that they point at are the lines of the
// dialogue. That is the file that the importer of the specifications
// already reads, and it is where the lines of
// assets/config/original_dialogue_0.csv and its sisters come from.
//
// The logic of the scenes is the other half, and it is the half that this
// file reads.
//
// # The head of the file of the logic
//
// The file of the logic begins with the magic `SNDT` and its head is
//
//	0x00  4 bytes  the magic `SNDT`
//	0x04  4 bytes  the flags, which hold the number of the scenario
//	0x08  8 bytes  zero
//	0x10  4 bytes  the offset at which the code begins
//	0x14  4 n     the offsets of the blocks, big endian, ending with
//	               0xFFFFFFFF
//
// The flags of the seven files are 0x800000, 0, 0x10000, 0x20000, 0x30000,
// 0x40000 and 0x50000, that is, the number of the scenario.
//
// The table of the offsets holds the blocks of the code, and every block is
// one scene.
//
// # The instruction
//
// An instruction is an opcode byte and a number of operand bytes, and the
// number of the operand bytes depends on the opcode. The table of the
// lengths is in the function storyOperandLength.
//
// Two opcodes carry the text of the dialogue, and both of them take three
// operand bytes: the first is a sub-code and the second and the third are
// a number of sixteen bits, big endian, that is the index of a line of the
// text.
//
//	0x8C 0x17  n n   the speaker of the line
//	0x0C 0x14  n n   the line itself
//
// The proof of this is in docs/story-work-log.md.

// The magic of the file of the logic of a scenario.
const storyMagic = "SNDT"

// The opcodes of the instructions of the story.
const (
	// storyOpSpeaker shows the line of the speaker.
	storyOpSpeaker = 0x8c
	// storyOpText shows the line of the text.
	storyOpText = 0x0c
)

// The sub-codes of the two opcodes that carry the text.
const (
	storySubSpeaker = 0x17
	storySubText    = 0x14
)

// StoryScene is one scene of a scenario.
//
// A scene is a block of the file of the logic, and the instructions of it
// are in the order in which the game runs them.
type StoryScene struct {
	// Index is the number of the scene in the scenario.
	Index int
	// Instructions holds the instructions of the scene.
	Instructions []StoryInstruction
}

// StoryInstruction is one instruction of a scene.
type StoryInstruction struct {
	// Offset is the offset of the instruction in the block of the scene.
	Offset int
	// Opcode is the opcode of the instruction.
	Opcode byte
	// Operand holds the operand bytes of the instruction.
	Operand []byte
}

// StoryText is the text of the lines of a scenario.
//
// The index of a line is the number that the instructions of the story use.
type StoryText []string

// StoryScenario is the whole of one scenario of the release.
//
// It holds the scenes, the logic of the story, and the text of the
// dialogues, and the text is indexed by the instructions of the scenes.
type StoryScenario struct {
	// Number is the number of the scenario, from 0 to 6.
	Number int
	// Scenes holds the scenes of the scenario.
	Scenes []StoryScene
	// Text holds the lines of the dialogue of the scenario.
	Text StoryText
}

// storyOperandLengths holds the number of the operand bytes of every
// opcode of the story, indexed by the opcode.
//
// The table was found by a search over the forty one blocks of the seven
// files of the release: every block must parse exactly, and every
// instruction that carries a line of the dialogue must name a line that
// the text of the scenario holds. The search and the evidence are in
// docs/story-work-log.md.
//
// The two opcodes of the text, 0x8C and 0x0C, carry three operand bytes,
// which is what the disassembly of the handlers of the blocks requires:
// the first is a sub-code and the second and the third are a number of
// sixteen bits, big endian, that is the index of a line of the text.
var storyOperandLengths = [256]int{
	0, 1, 1, 1, 0, 0, 0, 0, 0, 0, 0, 1, 3, 0, 2, 0,
	0, 1, 0, 0, 0, 0, 0, 0, 1, 0, 3, 1, 0, 0, 3, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 2, 2, 0, 1, 3,
	3, 0, 0, 2, 3, 3, 0, 0, 3, 0, 3, 0, 1, 1, 1, 2,
	0, 0, 0, 3, 3, 1, 0, 0, 1, 2, 2, 3, 0, 0, 1, 0,
	3, 3, 0, 0, 0, 0, 0, 2, 1, 3, 0, 0, 1, 2, 0, 0,
	0, 0, 0, 0, 0, 0, 3, 0, 0, 2, 0, 0, 0, 1, 1, 0,
	3, 0, 0, 1, 0, 0, 2, 1, 0, 1, 0, 1, 0, 0, 0, 0,
	2, 0, 1, 0, 1, 3, 0, 0, 0, 3, 0, 0, 3, 0, 0, 0,
	3, 2, 3, 3, 0, 1, 3, 0, 3, 0, 3, 3, 3, 0, 1, 1,
	1, 3, 0, 2, 1, 0, 0, 0, 3, 0, 3, 0, 3, 1, 2, 0,
	1, 2, 0, 1, 0, 1, 2, 3, 3, 0, 3, 0, 3, 0, 1, 3,
	2, 3, 0, 1, 0, 2, 0, 0, 2, 3, 1, 0, 0, 3, 2, 0,
	1, 1, 0, 0, 3, 2, 0, 2, 2, 1, 2, 3, 3, 0, 2, 3,
	2, 3, 0, 2, 0, 0, 3, 1, 3, 1, 1, 3, 2, 1, 3, 2,
	0, 0, 0, 0, 1, 0, 2, 1, 0, 3, 1, 1, 3, 3, 0, 0,
}

// storyOperandLength returns the number of the operand bytes of an opcode.
func storyOperandLength(opcode byte) int {
	return storyOperandLengths[opcode]
}

// ReadStoryText reads the text of the dialogues of a scenario.
//
// The file is a table of four byte offsets into itself, big endian, and
// the strings that they point at are the lines of the dialogue. The line
// that the instructions of the story name by the index 0 is the first of
// them.
func ReadStoryText(path string) (StoryText, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return parseStoryText(data)
}

// parseStoryText reads the text of the dialogues out of its bytes.
func parseStoryText(data []byte) (StoryText, error) {
	var text StoryText
	for i := 0; ; i++ {
		off := 4 * i
		if off+4 > len(data) {
			return nil, fmt.Errorf("the table of the lines ends at %d of %d bytes", off, len(data))
		}
		start := binary.BigEndian.Uint32(data[off : off+4])
		if int(start) >= len(data) {
			// The table ends with a number that is past the end of the
			// file, and that is the end of the table.
			return text, nil
		}
		end := int(start)
		for end < len(data) && data[end] != 0 {
			end++
		}
		if end > len(data) {
			return nil, fmt.Errorf("the line %d runs past the end of the file", i)
		}
		text = append(text, string(data[start:end]))
	}
}

// ReadStoryScenario reads the logic and the text of one scenario.
//
// The files of the release are SNR<n>.DAT and SNR<n>.MES.
func ReadStoryScenario(rawDir string, number int) (*StoryScenario, error) {
	logicPath := filepath.Join(rawDir, fmt.Sprintf("SNR%d.DAT", number))
	textPath := filepath.Join(rawDir, fmt.Sprintf("SNR%d.MES", number))

	logic, err := os.ReadFile(logicPath)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", logicPath, err)
	}
	text, err := ReadStoryText(textPath)
	if err != nil {
		return nil, err
	}
	scenes, err := parseStoryLogic(logic, number)
	if err != nil {
		return nil, err
	}
	return &StoryScenario{Number: number, Scenes: scenes, Text: text}, nil
}

// parseStoryLogic reads the scenes out of the bytes of the logic.
func parseStoryLogic(data []byte, number int) ([]StoryScene, error) {
	if len(data) < 0x18 {
		return nil, fmt.Errorf("the file of the scenario is too short")
	}
	if string(data[0:4]) != storyMagic {
		return nil, fmt.Errorf("the file of the scenario does not begin with %s", storyMagic)
	}
	codeStart := int(binary.BigEndian.Uint32(data[0x10:0x14]))
	if codeStart > len(data) {
		return nil, fmt.Errorf("the code of the scenario begins at %d of %d bytes", codeStart, len(data))
	}
	// The table of the blocks ends with a number that is past the end of
	// the file.
	var offsets []int
	for i := 0x14; ; i += 4 {
		if i+4 > len(data) {
			return nil, fmt.Errorf("the table of the blocks ends at %d of %d bytes", i, len(data))
		}
		off := binary.BigEndian.Uint32(data[i : i+4])
		if int(off) >= len(data) {
			break
		}
		offsets = append(offsets, int(off))
	}
	if len(offsets) == 0 {
		return nil, fmt.Errorf("the file of the scenario holds no scene")
	}
	scenes := make([]StoryScene, 0, len(offsets))
	for k, start := range offsets {
		end := len(data)
		if k+1 < len(offsets) {
			end = offsets[k+1]
		}
		block := data[start:end]
		instructions, err := parseStoryBlock(block)
		if err != nil {
			return nil, fmt.Errorf("the scene %d of the scenario %d: %w", k, number, err)
		}
		scenes = append(scenes, StoryScene{Index: k, Instructions: instructions})
	}
	return scenes, nil
}

// parseStoryBlock reads the instructions of one scene.
func parseStoryBlock(block []byte) ([]StoryInstruction, error) {
	var out []StoryInstruction
	for i := 0; i < len(block); {
		opcode := block[i]
		n := storyOperandLength(opcode)
		if i+1+n > len(block) {
			return nil, fmt.Errorf("the instruction at %d runs past the end of the scene", i)
		}
		out = append(out, StoryInstruction{
			Offset:  i,
			Opcode:  opcode,
			Operand: append([]byte(nil), block[i+1:i+1+n]...),
		})
		i += 1 + n
	}
	return out, nil
}
