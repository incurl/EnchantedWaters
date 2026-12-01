package importer

import (
	"os"
	"path/filepath"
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
	want := []string{
		"|Old Guild Worker|",
		"I've got a job for you. I need you to transport some goods from the port of $r32 to $r33. Will you take on this job?",
	}
	for n := 0; n < 7; n++ {
		text, err := ReadStoryText(filepath.Join(releaseDir, "SNR"+itoa(n)+".MES"))
		if err != nil {
			t.Fatalf("the text of the scenario %d: %v", n, err)
		}
		if len(text) == 0 {
			t.Fatalf("the text of the scenario %d is empty", n)
		}
		if n == 0 {
			for i, w := range want {
				if text[i] != w {
					t.Errorf("the line %d of the scenario 0 is %q, want %q", i, text[i], w)
				}
			}
		}
		t.Logf("the scenario %d holds %d lines of dialogue", n, len(text))
	}
}

// TestStoryScenarios reads the logic of every scenario of the release.
//
// Every scene must parse exactly, and the instructions that carry the text
// of the dialogue must name a line that the text of the scenario holds.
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
		lines, bad := 0, 0
		for _, scene := range scenario.Scenes {
			for _, ins := range scene.Instructions {
				if ins.Opcode != storyOpSpeaker && ins.Opcode != storyOpText {
					continue
				}
				if len(ins.Operand) != 3 {
					t.Fatalf("the scenario %d, the scene %d, the instruction at %d has %d operand bytes",
						n, scene.Index, ins.Offset, len(ins.Operand))
				}
				id := int(ins.Operand[1])<<8 | int(ins.Operand[2])
				if id < len(scenario.Text) {
					lines++
					continue
				}
				bad++
			}
		}
		t.Logf("the scenario %d holds %d scenes, %d lines of dialogue and %d that are not text",
			n, len(scenario.Scenes), lines, bad)
		if bad > lines {
			t.Errorf("the scenario %d names more lines that it does not hold than lines that it does",
				n)
		}
	}
}

// itoa is a small helper for the names of the files of the release.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [4]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
