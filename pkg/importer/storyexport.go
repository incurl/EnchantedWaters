package importer

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ExportStory writes the logic of the story of the seven scenarios into
// the files of the assets.
//
// The file of every scenario holds one line for every instruction of
// every block of the scenario, and the columns are
//
//	scenario   the number of the scenario
//	block      the number of the block in the scenario
//	offset     the offset of the instruction in the block
//	opcode     the opcode of the instruction
//	kind       the kind of the block of the instruction, from 0 to 3
//	field      the field of the bits 4 and 5 of the opcode
//	command    the command of the instruction
//	sub        the sub-code of the instruction
//	value      the number of the operand of the instruction
//	line       the line of the dialogue that the instruction names
//	target     the place in the block that a jump or a branch goes to
//
// The file of the text of the dialogue is written by the importer of
// the specifications, and the lines of the dialogue are named by their
// number in the table of the text of the release.
func ExportStory(rawDir, outDir string, log Logger) (files, problems []string) {
	for n := 0; n < 7; n++ {
		scenario, err := ReadStoryScenario(rawDir, n)
		if err != nil {
			problems = append(problems, fmt.Sprintf("the scenario %d: %v", n, err))
			continue
		}
		rows := storyRows(scenario)
		name := fmt.Sprintf("original_story_%d.csv", n)
		path := filepath.Join(outDir, name)
		if err := writeCSVTable(path, storyHeader, rows); err != nil {
			problems = append(problems, fmt.Sprintf("the scenario %d: %v", n, err))
			continue
		}
		files = append(files, name)
		if log != nil {
			log.Info("%s: %d instructions", name, len(rows))
		}
	}
	return files, problems
}

// operandText writes the operand bytes of an instruction as a text of
// hexadecimal, so that the tables of the game hold the bytes themselves
// and not only the number that they make.
func operandText(operand []byte) string {
	parts := make([]string, 0, len(operand))
	for _, b := range operand {
		parts = append(parts, fmt.Sprintf("%02X", b))
	}
	return strings.Join(parts, " ")
}

// trimSpace removes the spaces and the line breaks at the ends of a
// line of the dialogue.
//
// The text of the release holds lines with spaces at the end, and the
// tables of the game hold the lines without them.
func trimSpace(s string) string {
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' ||
		s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

// storyHeader holds the columns of the file of the logic of a scenario.
var storyHeader = []string{
	"scenario", "block", "offset", "opcode", "kind", "field",
	"command", "sub", "value", "line", "target", "length", "operand",
}

// storyRows gives the rows of the file of a scenario.
func storyRows(scenario *StoryScenario) [][]string {
	var rows [][]string
	for _, scene := range scenario.Scenes {
		for _, ins := range scene.Instructions {
			op := scenario.Classify(ins)
			rows = append(rows, []string{
				strconv.Itoa(scenario.Number),
				strconv.Itoa(scene.Index),
				strconv.Itoa(ins.Offset),
				fmt.Sprintf("%02X", ins.Opcode),
				strconv.Itoa(op.KindOfBlock),
				strconv.Itoa(op.Field),
				strconv.Itoa(op.Command),
				fmt.Sprintf("%02X", ins.Sub()),
				strconv.Itoa(op.Value),
				trimSpace(op.Line),
				strconv.Itoa(op.Target),
				strconv.Itoa(len(ins.Operand)),
				operandText(ins.Operand),
			})
		}
	}
	return rows
}

// WriteStoryFile writes the logic of one scenario into a file.
//
// The file is the one that the importer of the assets writes, and it is
// used by the tests and by the tools that read the story without the
// files of the release.
func WriteStoryFile(path string, scenario *StoryScenario) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create the directory of %s: %w", path, err)
	}
	return writeCSVTable(path, storyHeader, storyRows(scenario))
}
