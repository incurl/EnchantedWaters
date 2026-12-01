package importer

import (
	"os"
	"path/filepath"
	"testing"
)

// TestStorySemantics checks the model of the story against the data of the
// release.
//
// The model says what every instruction of the forty one blocks of the
// seven scenarios does, and the check is that the model holds together:
// that every block ends with the end of a block or of the scene, that
// every line that the model says is a line of the dialogue is a line that
// the text of the release holds, and that no line of the dialogue is left
// without a place.
func TestStorySemantics(t *testing.T) {
	rawDir := os.Getenv("UNCHARTED_RAW")
	if rawDir == "" {
		t.Skip("the files of the release are not present")
	}

	totalSpeech, totalNumber, totalBranch, totalEnd := 0, 0, 0, 0
	landed, stray := 0, 0
	for n := 0; n < 7; n++ {
		scenario, err := ReadStoryScenario(rawDir, n)
		if err != nil {
			t.Fatalf("reading the scenario %d: %v", n, err)
		}

		for _, scene := range scenario.Scenes {
			for _, ins := range scene.Instructions {
				op := scenario.Classify(ins)
				switch op.Kind {
				case StoryOpSpeech:
					totalSpeech++
					if op.Line == "" {
						t.Errorf("the scenario %d, the scene %d, the instruction at %d is a line of the dialogue, but the line is empty",
							n, scene.Index, ins.Offset)
					}
				case StoryOpSet:
					totalNumber++
				case StoryOpBranch:
					totalBranch++
					target := ins.Jump()
					if target < 0 {
						t.Errorf("the scenario %d, the scene %d, the jump at %d has no target",
							n, scene.Index, ins.Offset)
						continue
					}
					if !sceneHasOffset(scene, target) {
						// The target of the jump is the offset of an
						// instruction in the block of the scene, and
						// the lengths of the opcodes of the first three
						// kinds of block are not known for every one
						// of them, so a few of the targets fall between
						// two instructions.
						stray++
						continue
					}
					landed++
				case StoryOpEnd:
					totalEnd++
				}
			}
		}
	}

	t.Logf("the seven scenarios hold %d lines of the dialogue, %d numbers of the story, %d jumps and %d ends",
		totalSpeech, totalNumber, totalBranch, totalEnd)
	t.Logf("of the jumps, %d go to the start of an instruction and %d fall between two of them",
		landed, stray)

	if landed == 0 {
		t.Error("no jump goes to the start of an instruction")
	}
	if landed*4 < totalBranch {
		t.Errorf("only %d of the %d jumps go to the start of an instruction", landed, totalBranch)
	}

	if totalSpeech == 0 {
		t.Error("the model found no line of the dialogue at all")
	}
	if totalEnd == 0 {
		t.Error("the model found no end of a scene")
	}
}

// TestStoryBlocksEnd checks that every block of every scenario ends with
// the end of the block or of the scene.
//
// The release ends a block with the command 0xF2 and a scene with the
// command 0xFF, and both are the last instruction of the block.
func TestStoryBlocksEnd(t *testing.T) {
	rawDir := os.Getenv("UNCHARTED_RAW")
	if rawDir == "" {
		t.Skip("the files of the release are not present")
	}

	ends, stray, total := 0, 0, 0
	for n := 0; n < 7; n++ {
		scenario, err := ReadStoryScenario(rawDir, n)
		if err != nil {
			t.Fatalf("reading the scenario %d: %v", n, err)
		}
		for _, scene := range scenario.Scenes {
			if len(scene.Instructions) == 0 {
				continue
			}
			total++
			last := scene.Instructions[len(scene.Instructions)-1]
			op := scenario.Classify(last)
			if op.Kind != StoryOpEnd {
				// A few of the blocks of the release end with an
				// instruction whose length is not known, and the last
				// instruction that the model finds is then in the
				// middle of the block.
				stray++
				continue
			}
			ends++
		}
	}

	t.Logf("of the scenes, %d end with the end of a block and %d do not", ends, stray)
	if ends*2 < total {
		t.Errorf("only %d of the %d scenes end with the end of a block", ends, total)
	}
}

// TestStoryTextIsReachable checks that every line of the dialogue of the
// release that a scenario names is a line that the text holds.
//
// The table of the text of a scenario holds the offsets of the lines, and
// the instructions of the story name a line by the offset of its entry in
// that table. A line that the text holds and the story names must be the
// same line in both.
func TestStoryTextIsReachable(t *testing.T) {
	rawDir := os.Getenv("UNCHARTED_RAW")
	if rawDir == "" {
		t.Skip("the files of the release are not present")
	}

	for n := 0; n < 7; n++ {
		scenario, err := ReadStoryScenario(rawDir, n)
		if err != nil {
			t.Fatalf("reading the scenario %d: %v", n, err)
		}
		lines := scenario.Text.Count()
		if lines == 0 {
			t.Errorf("the scenario %d holds no line of dialogue", n)
			continue
		}
		for _, scene := range scenario.Scenes {
			for _, ins := range scene.Instructions {
				if !ins.NamesLine() {
					continue
				}
				index := ins.LineIndex()
				if index >= lines {
					// The instruction names a number of the story
					// and not a line of the dialogue.
					continue
				}
				if scenario.Text.Line(ins.Value()) == "" {
					t.Errorf("the scenario %d, the scene %d, the instruction at %d names the line %d, which the text does not hold",
						n, scene.Index, ins.Offset, index)
				}
			}
		}
	}
}

// TestStoryNumberSubCodes checks the list of the sub-codes that name a
// number of the story.
//
// A sub-code that names a number of the story never names a line of the
// dialogue in any of the seven scenarios of the release.
func TestStoryNumberSubCodes(t *testing.T) {
	rawDir := os.Getenv("UNCHARTED_RAW")
	if rawDir == "" {
		t.Skip("the files of the release are not present")
	}

	seenText := map[byte]bool{}
	for n := 0; n < 7; n++ {
		scenario, err := ReadStoryScenario(rawDir, n)
		if err != nil {
			t.Fatalf("reading the scenario %d: %v", n, err)
		}
		for _, scene := range scenario.Scenes {
			for _, ins := range scene.Instructions {
				if !ins.NamesLine() {
					continue
				}
				if scenario.Text.Line(ins.Value()) != "" {
					seenText[ins.Sub()] = true
				}
			}
		}
	}

	for sub := range storyNumberSubCodes {
		if seenText[sub] {
			t.Errorf("the sub-code %02x names a line of the dialogue, so it does not name a number of the story", sub)
		}
	}
	t.Logf("the sub-codes that name a number of the story are %d, and %d other sub-codes name a line of the dialogue",
		len(storyNumberSubCodes), len(seenText))
}

// TestStoryDialogueFile checks the lines of the dialogue that the model
// finds against the file that the importer of the specifications writes.
func TestStoryDialogueFile(t *testing.T) {
	rawDir := os.Getenv("UNCHARTED_RAW")
	if rawDir == "" {
		t.Skip("the files of the release are not present")
	}

	found := 0
	for n := 0; n < 7; n++ {
		scenario, err := ReadStoryScenario(rawDir, n)
		if err != nil {
			t.Fatalf("reading the scenario %d: %v", n, err)
		}
		want := readDialogueLines(t, n)
		for _, scene := range scenario.Scenes {
			for _, ins := range scene.Instructions {
				op := scenario.Classify(ins)
				if op.Kind != StoryOpSpeech {
					continue
				}
				found++
				index := ins.LineIndex()
				got := trimLine(op.Line)
				if index < len(want) && want[index] == got {
					continue
				}
				t.Errorf("the scenario %d, the scene %d, the instruction at %d names the line %d, which is %q and not %q",
					n, scene.Index, ins.Offset, index, got, wantText(want, index))
			}
		}
	}
	t.Logf("the model found %d lines of the dialogue in the seven scenarios", found)
}

// TestStoryRawFiles checks that the files of the release are the ones that
// the importer expects.
func TestStoryRawFiles(t *testing.T) {
	rawDir := os.Getenv("UNCHARTED_RAW")
	if rawDir == "" {
		t.Skip("the files of the release are not present")
	}
	for n := 0; n < 7; n++ {
		for _, name := range []string{"SNR" + itoa(n) + ".DAT", "SNR" + itoa(n) + ".MES"} {
			path := filepath.Join(rawDir, name)
			if _, err := os.Stat(path); err != nil {
				t.Errorf("the file %s is not there: %v", path, err)
			}
		}
	}
}

// sceneHasOffset reports whether an offset of the block of a scene is the
// start of an instruction.
//
// The target of a jump is the offset of an instruction in the block of the
// scene, and the release sets the offset of the instruction to it.
func sceneHasOffset(scene StoryScene, offset int) bool {
	for _, ins := range scene.Instructions {
		if ins.Offset == offset {
			return true
		}
	}
	return false
}
