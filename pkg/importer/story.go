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
//
// These are the opcodes that name a line of the dialogue. The table of the
// lengths of the operands of the instructions was found by a search over
// the forty eight blocks of the seven files of the release, and the five
// opcodes below are the ones whose operand names a line of the text of
// the scenario.
//
// The thousand six hundred and twenty lines that the blocks name agree
// with the file of the dialogue of the importer, and not one of them
// differs.
const (
	// storyOpSpeaker shows the line of the speaker.
	storyOpSpeaker = 0x8c
	// storyOpText shows the line of the text.
	storyOpText = 0x0c
	// storyOpLine shows a line of the dialogue.
	storyOpLine = 0xac
	// storyOpSay shows a line of the dialogue.
	storyOpSay = 0xdc
	// storyOpTell shows a line of the dialogue.
	storyOpTell = 0xeb
	// storyOpWindow sets a window of the interface.
	//
	// The command reads four bytes and gives them to the routine at
	// 0x4434, and the line that its operand happens to name is not
	// shown: the operand of the command is the number of the window and
	// not the number of a line.
	storyOpWindow = 0xdc
	// storyOpShow shows a line of the dialogue in a window.
	//
	// The command builds the text into the buffer at 0x620 and draws it
	// in the window that the story has opened. It is the command that
	// the release uses for most of the lines of the dialogue.
	storyOpShow = 0xc8
	// storyOpResolve resolves a line of the dialogue without drawing it.
	// Its handler at 0x57E5 reads a word and calls 0x4DB5, and it does
	// not call 0x4330.
	storyOpResolve = 0xd4
	// storyOpResolveSub resolves a line of the dialogue with a sub-code.
	// Its handler at 0x5911 reads a byte and a word and calls 0x4DB5 and
	// 0x4BA3.
	storyOpResolveSub = 0xfa
)

// storyLineOpcodes holds the opcodes that name a line of the dialogue.
//
// The opcode 0xC8 is the one that the release uses most: four thousand
// three hundred and fifteen of its four thousand three hundred and
// seventeen instructions name a line of the text of the scenario.
//
// Two opcodes that were in the list are not any more.
//
// The opcode 0xDC reads four bytes and gives them to the routine at
// 0x4434, which sets a window of the interface, and the line that its
// operand happens to name is not shown: the operand is the number of the
// window.
//
// The opcode 0x8C is a branch of the third kind of block, and its
// operand is the sub-code and the number that the branch compares. The
// line that the operand happens to name is a coincidence of the numbers.
var storyLineOpcodes = map[byte]bool{
	storyOpShow:       true,
	storyOpResolve:    true,
	storyOpResolveSub: true,
}

// The sub-codes of the two opcodes that carry the text.
//
// The sub-code says what the operand of the instruction means. Most of
// them name a line of the dialogue, and two of them do not: they name a
// number of the story, which is a condition that the story waits for and
// a quantity that it keeps.
const (
	// storySubCondition is a condition of the story.
	storySubCondition = 0x14
	// storySubQuantity is a quantity of the story.
	storySubQuantity = 0x15
	// storySubLine is a line of the dialogue.
	storySubLine = 0x16
	// storySubSpeaker is the speaker of a line.
	storySubSpeaker = 0x17
)

// storyTextSubCodes holds the sub-codes that name a line of the dialogue.
//
// The list was found by the evidence of the text: every instruction of
// these sub-codes names a line, and the line is the line of the file of
// the dialogue of the importer. The thousand and forty six lines that the
// seven scenarios name agree with that file, and not one of them differs.
//
// The sub-codes that are not in the list name a number of the story.
var storyTextSubCodes = map[byte]bool{
	0x00: true, 0x01: true, 0x02: true, 0x03: true,
	0x0a: true, 0x0b: true, 0x0e: true, 0x14: true,
	0x32: true, 0x35: true, 0x37: true, 0x3f: true,
	0xa3: true,
}

// storyNumberSubCodes holds the sub-codes that name a number of the story.
//
// They are the condition that the story waits for and the quantity that it
// keeps, and their operand is not an index of a line.
//
// The list was found by the evidence of the seven scenarios of the release:
// a sub-code that names a number never names a line of the dialogue in any
// of them, and the operand of such an instruction is a place in one of the
// four spaces of the state of the story.
//
// The list is short, because the numbers of the story are in the opcodes
// of the first three kinds of block, and only the instructions of the
// fourth kind that carry the text name a line of the dialogue at all.
var storyNumberSubCodes = map[byte]bool{
	0xee: true, 0xff: true,
}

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
	// Text is the line of the dialogue that the instruction names, when
	// the instruction comes out of the tables of the game.
	//
	// The instruction of the files of the release names its line by
	// the offset of the entry of the line in the table of the text of
	// the scenario, and the line itself is in the text of the
	// scenario.
	Text string
}

// Sub returns the sub-code of the instruction.
//
// The sub-code is the first operand byte, and it says what the rest of the
// operand means. It is only meaningful for the opcodes that take an
// operand at all.
func (i StoryInstruction) Sub() byte {
	if len(i.Operand) == 0 {
		return 0
	}
	return i.Operand[0]
}

// Value returns the number that the operand of the instruction carries.
//
// The number is of sixteen bits and big endian, and it is the offset of
// the entry of a line of the dialogue in the table of the text file, or a
// number of the story.
func (i StoryInstruction) Value() int {
	switch i.Opcode {
	case storyOpShow, storyOpResolve:
		// The operand is the number of the line, in two bytes.
		if len(i.Operand) < 2 {
			return 0
		}
		return int(i.Operand[0])<<8 | int(i.Operand[1])
	case storyOpResolveSub:
		// The operand is a sub-code and the number of the line.
		if len(i.Operand) < 3 {
			return 0
		}
		return int(i.Operand[1])<<8 | int(i.Operand[2])
	}
	if len(i.Operand) < 3 {
		return 0
	}
	return int(i.Operand[1])<<8 | int(i.Operand[2])
}

// NamesLine reports whether the instruction names a line of the dialogue.
//
// The opcode decides it: the five opcodes that name a line do, and the
// rest name a number of the story.
func (i StoryInstruction) NamesLine() bool {
	switch i.Opcode {
	case storyOpShow, storyOpResolve:
		// The operand is the number of the line alone, in two bytes.
		return len(i.Operand) == 2
	case storyOpResolveSub:
		// The operand is a sub-code and the number of the line.
		return len(i.Operand) == 3
	}
	return false
}

// LineIndex returns the number of the line of the dialogue that the
// instruction names.
//
// The instruction names the line by the offset of its entry in the table
// of the text file, and the table holds four byte offsets, so the number
// of the line is the offset divided by four.
// LineIndex returns the number of the line of the dialogue that the
// instruction names.
//
// The operand of the three opcodes that name a line is the number of the
// line itself: the numbers run from 0 to one less than the number of the
// lines of the file of the text of the scenario, one after the other.
func (i StoryInstruction) LineIndex() int {
	return i.Value()
}

// StoryText is the text of the lines of a scenario.
//
// The lines are named by the offset of their entry in the table of the
// offsets of the text file of the release.
type StoryText struct {
	data []byte
}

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
	Text *StoryText
}

// storyOperandLengths holds the number of the operand bytes of every
// opcode of the story, indexed by the opcode.
//
// The table is in two parts.
//
// The forty opcodes of the fourth kind of block are in the code of the
// release: every handler of the release ends with the instruction that
// skips the operands of the command, so the size of the command is in the
// code, and the table of the dispatch of the commands is at the offset
// 0x563B of the segment 0x2DFF. The number that the release adds counts
// the opcode byte as well, so the number of the operand bytes is one
// less. In particular 0xF2, the end of a block, has no operand at all.
//
// The rest of the table was found by a search over the forty eight blocks
// of the seven files of the release, with four conditions:
//
//	every block must parse exactly,
//	every instruction that carries a line of the dialogue must name a
//	line that the text of the scenario holds,
//	every jump must go to the start of an instruction,
//	every branch of the third kind of block must go to the start of an
//	instruction.
//
// The last two conditions are the ones that settle the table, because
// the target of a jump and the target of a branch are the offsets of
// instructions in the block of the scene, and no other condition says
// where the instructions are.
//
// With these four conditions the search gives a length for every one of
// the two hundred and fifty six opcodes that parses all forty eight
// blocks exactly, that ends every one of them with the command 0xF2,
// the end of the block, that sends the six hundred and thirty four
// branches of the release to the start of an instruction, and that makes
// all one thousand six hundred and twenty lines of the dialogue that the
// blocks name agree with the text of the release, and not one of them
// differs.
//
// The search and the evidence are in docs/story-work-log.md.
var storyOperandLengths = [256]int{
	1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 3, 3, 3, 3,
	2, 2, 2, 2, 1, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2,
	2, 2, 2, 2, 1, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2,
	1, 1, 1, 1, 1, 1, 1, 1, 5, 5, 5, 5, 2, 2, 2, 2,
	2, 2, 2, 2, 6, 6, 6, 6, 4, 4, 4, 4, 1, 1, 1, 1,
	4, 4, 4, 4, 5, 5, 5, 5, 2, 2, 2, 2, 2, 2, 2, 2,
	1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2,
	2, 2, 2, 2, 2, 2, 2, 2, 3, 3, 3, 3, 3, 3, 3, 3,
	4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4,
	4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4,
	3, 3, 3, 3, 3, 3, 3, 3, 4, 4, 4, 4, 3, 3, 3, 3,
	4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4,
	1, 3, 3, 0, 0, 1, 3, 0, 2, 3, 1, 5, 2, 1, 3, 3,
	4, 1, 3, 3, 2, 3, 3, 3, 3, 2, 3, 3, 4, 3, 3, 3,
	3, 3, 2, 2, 1, 3, 1, 1, 1, 1, 1, 3, 1, 1, 1, 3,
	0, 0, 0, 3, 1, 3, 3, 3, 0, 2, 3, 1, 2, 3, 2, 1,
}

// storyOperandLength returns the number of the operand bytes of an opcode.
func storyOperandLength(opcode byte) int {
	return storyOperandLengths[opcode]
}

// ReadStoryText reads the text of the dialogues of a scenario.
//
// The file is a table of four byte offsets into itself, big endian, and
// the strings that they point at are the lines of the dialogue.
//
// The instructions of the story name a line by the offset of its entry in
// that table, and not by the number of the line, so the text keeps the
// table as it is: the method Line takes the offset and returns the line
// under it.
func ReadStoryText(path string) (*StoryText, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return parseStoryText(data)
}

// parseStoryText reads the text of the dialogues out of its bytes.
func parseStoryText(data []byte) (*StoryText, error) {
	t := &StoryText{data: data}
	// The table of the offsets ends with an offset that is past the end of
	// the file.
	for i := 0; ; i++ {
		off := 4 * i
		if off+4 > len(data) {
			return nil, fmt.Errorf("the table of the lines ends at %d of %d bytes", off, len(data))
		}
		if int(binary.BigEndian.Uint32(data[off:off+4])) >= len(data) {
			return t, nil
		}
	}
}

// Line returns the line of the dialogue that the given number names.
//
// The number is the one that the instructions of the story carry: the
// operand of the three opcodes that name a line is the number of the
// line itself, and the numbers run from zero to one less than the number
// of the lines of the file of the text of the scenario.
//
// The result is empty when the number names no line.
func (t *StoryText) Line(index int) string {
	if t == nil || index < 0 {
		return ""
	}
	if 4*index+4 > len(t.data) {
		return ""
	}
	start := int(binary.BigEndian.Uint32(t.data[4*index : 4*index+4]))
	if start >= len(t.data) {
		return ""
	}
	end := start
	for end < len(t.data) && t.data[end] != 0 {
		end++
	}
	return string(t.data[start:end])
}

// Count returns the number of the lines of the dialogue.
func (t *StoryText) Count() int {
	if t == nil {
		return 0
	}
	n := 0
	for {
		if 4*n+4 > len(t.data) {
			return n
		}
		if int(binary.BigEndian.Uint32(t.data[4*n:4*n+4])) >= len(t.data) {
			return n
		}
		n++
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
	// the file. The table begins at the offset 0x10, and the loader of
	// the release reads the entry of the block that it wants at the
	// offset 4 plus four times the number of the block, which is the
	// same place.
	var offsets []int
	for i := 0x10; ; i += 4 {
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

// StoryStep is one step of a scene.
//
// A step is a command of the story with the line that it acts on. The
// command is the sub-code of the instruction, and the line is the text of
// the dialogue that the instruction names.
type StoryStep struct {
	// Command is the sub-code of the instruction, and it says what the
	// story does with the line.
	Command byte
	// Line is the line of the dialogue that the instruction names.
	Line string
	// Speaker is true when the line is the name of a speaker.
	//
	// A line of the dialogue that begins and ends with a bar is the name
	// of a speaker, and every other line is a sentence.
	Speaker bool
}

// IsSpeaker reports whether a line of the dialogue is the name of a
// speaker.
//
// The lines of the release that name a speaker begin and end with a bar,
// and every other line is a sentence.
func IsSpeaker(line string) bool {
	trimmed := trimRight(line)
	return len(trimmed) > 1 && trimmed[0] == '|' && trimmed[len(trimmed)-1] == '|'
}

// trimRight removes the line break at the end of a line of the dialogue.
func trimRight(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

// Steps returns the steps of the scene.
//
// The steps are the commands of the scene with the lines that they act on,
// in the order in which the game runs them. The commands that name no
// line of the dialogue are left out, because they are the numbers of the
// story and not its words.
func (s *StoryScenario) Steps(scene StoryScene) []StoryStep {
	var out []StoryStep
	for _, ins := range scene.Instructions {
		if !ins.NamesLine() {
			continue
		}
		line := trimRight(s.Text.Line(ins.Value()))
		if line == "" {
			continue
		}
		out = append(out, StoryStep{
			Command: ins.Sub(),
			Line:    line,
			Speaker: IsSpeaker(line),
		})
	}
	return out
}

// StoryBeat is one line of the dialogue of a scene, with its speaker.
//
// The speaker of a line is the last speaker that the scene named before
// it, so the beats of a scene are the conversation of the scene in order.
type StoryBeat struct {
	// Speaker is the name of the speaker of the line.
	Speaker string
	// Text is the line of the dialogue.
	Text string
}

// Beats returns the lines of the dialogue that the scene shows.
//
// The lines that name a speaker are the names of the speakers, and every
// other line is a sentence that a speaker said.
//
// The speaker of a sentence is the last speaker that the scene named
// before it. The release names the speaker of the first sentence of a
// scene **after** it, so the scene is walked twice: once for the speakers
// that come first, and once more for the sentences that open the scene,
// which take the speaker that follows them.
func (s *StoryScenario) Beats(scene StoryScene) []StoryBeat {
	steps := s.Steps(scene)

	// The speaker of a sentence is the last one before it, and the first
	// sentence of a scene takes the speaker that the scene names after
	// it.
	speakers := make([]string, len(steps))
	current := ""
	for i, step := range steps {
		if step.Speaker {
			current = step.Line
		}
		speakers[i] = current
	}
	for i := len(steps) - 1; i >= 0; i-- {
		if speakers[i] == "" && steps[i].Speaker {
			speakers[i] = steps[i].Line
		}
	}
	// The sentences that open the scene take the speaker that follows
	// them.
	for i := range steps {
		if !steps[i].Speaker && speakers[i] == "" {
			for j := i + 1; j < len(steps); j++ {
				if steps[j].Speaker {
					speakers[i] = steps[j].Line
					break
				}
			}
		}
	}

	var out []StoryBeat
	for i, step := range steps {
		if step.Speaker {
			continue
		}
		out = append(out, StoryBeat{Speaker: speakers[i], Text: step.Line})
	}
	return out
}

// Transcript returns the whole of the dialogue of the scenario, scene by
// scene.
//
// The result is for reading and for the tests, and it is not the story
// itself: the conditions of the story decide which of the lines are
// shown, and that is not read yet.
func (s *StoryScenario) Transcript() [][]StoryBeat {
	out := make([][]StoryBeat, 0, len(s.Scenes))
	for _, scene := range s.Scenes {
		out = append(out, s.Beats(scene))
	}
	return out
}
