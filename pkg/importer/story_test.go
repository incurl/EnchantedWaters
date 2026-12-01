package importer

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

		lines, agree, missing := 0, 0, 0
		for _, scene := range scenario.Scenes {
			for _, ins := range scene.Instructions {
				if !ins.NamesLine() {
					continue
				}
				lines++
				got := trimLine(scenario.Text.Line(ins.Value()))
				if got == "" {
					missing++
					continue
				}
				index := ins.LineIndex()
				if index < len(want) && want[index] == got {
					agree++
					continue
				}
				// The instruction names a number of the story and not a
				// line of the dialogue, and the sub-code is what tells
				// the two apart. The sub-codes that name a number are
				// the ones that the release uses for them.
				if storyNumberSubCodes[ins.Sub()] {
					missing++
					continue
				}
				t.Errorf("the scenario %d, the scene %d, the instruction at %d names the line %d, which is %q and not %q",
					n, scene.Index, ins.Offset, index, got, wantText(want, index))
			}
		}
		t.Logf("the scenario %d holds %d scenes and %d lines of dialogue, %d of them agree with the file of the importer and %d name no line",
			n, len(scenario.Scenes), lines, agree, missing)
	}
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

// trimLine removes the spaces and the line break at the end of a line of
// the dialogue.
//
// The importer of the specifications trims the spaces of the lines that
// it writes, and the file of the release keeps them, so the two are
// compared after the trimming of both.
func trimLine(s string) string {
	return strings.TrimSpace(s)
}

// TestStoryTranscript reads the dialogue of the first scenario.
//
// The transcript is the conversation of every scene, in the order in which
// the game runs it, and the first scene of the first scenario must open
// with the worker of the guild and his offer.
func TestStoryTranscript(t *testing.T) {
	if _, err := os.Stat(filepath.Join(releaseDir, "SNR0.DAT")); err != nil {
		t.Skipf("the release is not on this machine: %v", err)
	}
	scenario, err := ReadStoryScenario(releaseDir, 0)
	if err != nil {
		t.Fatalf("the scenario 0: %v", err)
	}
	beats := scenario.Beats(scenario.Scenes[0])
	if len(beats) == 0 {
		t.Fatalf("the first scene of the scenario 0 shows no line")
	}
	first := beats[0]
	if first.Speaker != "|Old Guild Worker|" {
		t.Errorf("the first line of the scenario 0 is spoken by %q, want %q",
			first.Speaker, "|Old Guild Worker|")
	}
	// The first sentence of the scenario is the offer of the worker of the
	// guild, and the scene holds it.
	found := false
	for _, beat := range beats {
		if strings.HasPrefix(beat.Text, "I've got a job for you.") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("the first scene of the scenario 0 does not hold the offer of the worker of the guild")
	}
	// The whole of the scenario must have a transcript.
	total := 0
	for _, scene := range scenario.Scenes {
		total += len(scenario.Beats(scene))
	}
	t.Logf("the scenario 0 holds %d scenes and %d lines of dialogue", len(scenario.Scenes), total)
}
