package importer

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// TestStoryText reads the text of every scenario of the release.
//
// The file of the text of a scenario is a table of offsets into itself, and
// the first line of the scenario 0 must be the name of the speaker of its
// first scene.
func TestStoryText(t *testing.T) {
	if _, err := os.Stat(filepath.Join(releaseDir, "SNR0.MES")); err != nil {
		t.Skipf("the release is not on this machine: %v", err)
	}
	for n := 0; n < 7; n++ {
		text, err := ReadStoryText(filepath.Join(releaseDir, "SNR"+strconv.Itoa(n)+".MES"))
		if err != nil {
			t.Fatalf("the text of the scenario %d: %v", n, err)
		}
		if text.Count() == 0 {
			t.Fatalf("the text of the scenario %d is empty", n)
		}
		if n == 0 {
			want := "|Old Guild Worker|"
			got := text.Line(0)
			if trimLine(got) != want {
				t.Errorf("the first line of the scenario 0 is %q, want %q", trimLine(got), want)
			}
		}
		t.Logf("the scenario %d holds %d lines of dialogue", n, text.Count())
	}
}

// TestStoryScenarios reads the logic of every scenario of the release.
//
// Every scene must parse exactly, and the instructions that name a line of
// the dialogue must name the line that the file of the dialogue of the
// importer holds.
func TestStoryScenarios(t *testing.T) {
	if _, err := os.Stat(filepath.Join(releaseDir, "SNR0.DAT")); err != nil {
		t.Skipf("the release is not on this machine: %v", err)
	}
	for n := 0; n < 7; n++ {
		scenario, err := ReadStoryScenario(releaseDir, n)
		if err != nil {
			t.Fatalf("the scenario %d: %v", n, err)
		}
		if len(scenario.Scenes) == 0 {
			t.Fatalf("the scenario %d holds no scene", n)
		}
		// The lines of the dialogue of the scenario, as the importer of
		// the specifications reads them.
		want := readDialogueLines(t, n)

		lines, agree := 0, 0
		for _, scene := range scenario.Scenes {
			for _, ins := range scene.Instructions {
				if !ins.carriesText() {
					continue
				}
				lines++
				got := trimLine(scenario.Text.Line(ins.Value()))
				if got == "" {
					continue
				}
				index := ins.LineIndex()
				if index < len(want) && want[index] == got {
					agree++
					continue
				}
				t.Errorf("the scenario %d, the scene %d, the instruction at %d names the line %d, which is %q and not %q",
					n, scene.Index, ins.Offset, index, got, wantText(want, index))
			}
		}
		t.Logf("the scenario %d holds %d scenes and %d lines of dialogue, and %d of them agree with the file of the importer",
			n, len(scenario.Scenes), lines, agree)
	}
}

// carriesText reports whether the instruction names a line of the dialogue.
func (i StoryInstruction) carriesText() bool {
	if len(i.Operand) != 3 {
		return false
	}
	switch i.Opcode {
	case storyOpText:
		return i.Sub() == storySubLine
	case storyOpSpeaker:
		return i.Sub() == storySubSpeaker
	}
	return false
}

// readDialogueLines reads the lines of the dialogue of a scenario out of
// the file that the importer of the specifications writes.
func readDialogueLines(t *testing.T, scenario int) []string {
	t.Helper()
	path := filepath.Join(configDir, "original_dialogue_"+strconv.Itoa(scenario)+".csv")
	fh, err := os.Open(path)
	if err != nil {
		t.Skipf("the file of the dialogue is not present: %v", err)
	}
	defer fh.Close()
	rows, err := csv.NewReader(fh).ReadAll()
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows[1:] {
		out = append(out, trimLine(r[1]))
	}
	return out
}

// wantText returns the line of a list, or a note when it is past the end.
func wantText(lines []string, index int) string {
	if index < len(lines) {
		return lines[index]
	}
	return "(past the end of the file)"
}

// trimLine removes the line break at the end of a line of the dialogue.
func trimLine(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
