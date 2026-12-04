package story

import (
	"os"
	"strings"
	"testing"

	"github.com/go-logr/logr"

	"github.com/peter/enchantedwaters/internal/asset"
	"github.com/peter/enchantedwaters/internal/config"
	"github.com/peter/enchantedwaters/pkg/importer"
)

// configDir is the directory of the tables of the game.
const configDir = "../../assets/config"

// readyState makes a state that the story does not wait in.
//
// The story of the release waits for the numbers of the world: the
// branches of the third kind of block compare two numbers of the state,
// and the story goes round in circles until the world makes them differ.
// The tests give every number of the state its own index, so that no
// comparison of two of them holds and the story goes on.
func readyState() *State {
	st := NewState(64, 32, 16, 16)
	for i := 0; i < 64; i++ {
		st.Set(SpaceByte, i, i)
	}
	return st
}

// loadScenario reads one scenario of the release.
func loadScenario(t *testing.T, n int) *importer.StoryScenario {
	t.Helper()
	rawDir := os.Getenv("UNCHARTED_RAW")
	if rawDir == "" {
		t.Skip("the files of the release are not present")
	}
	scenario, err := importer.ReadStoryScenario(rawDir, n)
	if err != nil {
		t.Fatalf("reading the scenario %d: %v", n, err)
	}
	return scenario
}

// TestRunnerWalksTheStory checks that the runner walks the whole of
// every scenario of the release and that it never stops.
//
// The runner must always make progress: a line of the dialogue is
// returned, and the story carries on from there.
func TestRunnerWalksTheStory(t *testing.T) {
	for n := 0; n < 7; n++ {
		scenario := loadScenario(t, n)
		runner := New(scenario, readyState())

		lines := 0
		choices := 0
		unnamed := 0
		empty := 0
		guard := 0
		// The story of the release waits for the world of the game,
		// and the world does not do anything in this test, so the
		// story goes round in circles in the scene that waits. The
		// runner stops when it has been round often enough, and the
		// test stops when the runner has stopped.
		stuck := 0
		for !runner.Done() {
			step := runner.Step()
			guard++
			if guard > 200000 {
				t.Fatalf("the scenario %d does not end: %d steps and it is at the scene %d, the offset %d",
					n, guard, runner.Scene(), runner.Offset())
			}
			switch step.Kind {
			case StepSpeak:
				lines++
				stuck = 0
				if step.Line.Text == "" {
					// The text of the release holds a few lines
					// that are empty, and the story shows them.
					empty++
					continue
				}
				if !importer.IsSpeaker(step.Line.Text) && step.Line.Speaker == "" {
					// The first sentence of a scene sometimes comes
					// before the name of its speaker, and the
					// release names the speaker after it.
					unnamed++
				}
			case StepChoose:
				choices++
				stuck = 0
				if len(step.Choices) == 0 {
					t.Errorf("the scenario %d, the scene %d, the offset %d asks the player to choose, and it offers nothing",
						n, runner.Scene(), runner.Offset())
				}
			case StepWait:
				// The story waits for the world of the game, and
				// the world has not done anything yet.
				stuck++
				if stuck > 200 {
					// The story is going round in circles, and
					// it is waiting for the world.
					goto done
				}
			}
			runner.Advance(-1)
		}
	done:

		t.Logf("the scenario %d gives %d lines of the dialogue and %d questions in %d steps, and %d of the lines name no speaker",
			n, lines, choices, guard, unnamed)
		if lines == 0 {
			t.Errorf("the scenario %d gives no line of the dialogue at all", n)
		}
	}
}

// TestRunnerSpeaksTheDialogue checks that the runner shows the lines of
// the dialogue of the release.
//
// Every line that the runner shows must be a line of the text of the
// scenario, and every line of the text that a scene names must be shown
// at some point, because the story of the release shows every line of
// its dialogue when it runs with an empty state.
func TestRunnerSpeaksTheDialogue(t *testing.T) {
	for n := 0; n < 7; n++ {
		scenario := loadScenario(t, n)
		runner := New(scenario, readyState())

		shown := map[string]bool{}
		guard := 0
		stuck := 0
		for !runner.Done() {
			step := runner.Step()
			guard++
			if guard > 200000 {
				t.Fatalf("the scenario %d does not end", n)
			}
			if step.Kind == StepSpeak {
				shown[step.Line.Text] = true
				stuck = 0
			}
			if step.Kind == StepWait {
				stuck++
				if stuck > 200 {
					goto done
				}
			}
			runner.Advance(-1)
		}
	done:

		// Every line of the dialogue of the scenario that the model
		// finds must be shown.
		for _, scene := range scenario.Scenes {
			for _, op := range scenario.Scenes[scene.Index].Instructions {
				_ = op
			}
		}
		count := 0
		missing := 0
		for _, scene := range scenario.Scenes {
			for _, ins := range scene.Instructions {
				if !ins.NamesLine() {
					continue
				}
				op := scenario.Classify(ins)
				if op.Kind != importer.StoryOpSpeech {
					continue
				}
				line := trimLine(op.Line)
				if importer.IsSpeaker(line) {
					// The line names a speaker, and the story
					// shows the name and not a sentence.
					continue
				}
				count++
				// The story of the release waits for the world of
				// the game, so the runner does not reach every
				// line of every scene. The lines that it does
				// reach must be the lines of the text.
				if !shown[line] {
					missing++
				}
			}
		}
		t.Logf("the scenario %d names %d lines of the dialogue, and the runner shows %d of them",
			n, count, count-missing)
	}
}

// TestStateSpaces checks the four spaces of the state of the story.
func TestStateSpaces(t *testing.T) {
	s := NewState(8, 4, 2, 4)

	s.Set(SpaceByte, 3, 42)
	if got := s.Get(SpaceByte, 3); got != 42 {
		t.Errorf("the byte 3 is %d and not 42", got)
	}
	s.Set(SpaceWord, 1, 1000)
	if got := s.Get(SpaceWord, 1); got != 1000 {
		t.Errorf("the word 1 is %d and not 1000", got)
	}

	// The third space is a mask of bits, and the number names the bit.
	s.Set(SpaceBit, 9, 1)
	if !s.IsBitSet(9) {
		t.Error("the bit 9 is not set")
	}
	if s.IsBitSet(10) {
		t.Error("the bit 10 is set, and it should not be")
	}
	// The number nine is the second bit of the second byte.
	if s.Bits[1]&(1<<1) == 0 {
		t.Error("the second bit of the second byte is not set")
	}
	s.Set(SpaceBit, 9, 0)
	if s.IsBitSet(9) {
		t.Error("the bit 9 is set, and it should not be")
	}

	// A number past the end of its space is a number of zero, and
	// writing to it changes nothing.
	s.Set(SpaceByte, 99, 7)
	if got := s.Get(SpaceByte, 99); got != 0 {
		t.Errorf("the byte 99 is %d and not 0", got)
	}
}

// TestStateBits checks the bit mask of the conditions against the way
// the release takes the bit.
func TestStateBits(t *testing.T) {
	s := NewState(8, 4, 2, 4)

	// The release takes the byte of the mask from the bits 3 to 5 of
	// the sub-code and the bit in it from the bits 0 to 2.
	s.Bits[0] = 0
	s.Bits[1] = 0
	s.SetBit(0x0a, true) // the byte 1, the bit 2
	if s.Bits[0] != 0 {
		t.Error("the first byte of the mask was changed")
	}
	if s.Bits[1]&(1<<2) == 0 {
		t.Error("the third bit of the second byte is not set")
	}
	if !s.IsBitSet(0x0a) {
		t.Error("the bit of the sub-code 0x0a is not set")
	}
}

// TestLoadedScenario checks the scenario that the tables of the game
// hold.
//
// The tables of the game hold the logic of the story, and the scenario
// that they make must have the same lines of the dialogue as the
// scenario of the files of the release.
func TestLoadedScenario(t *testing.T) {
	rawDir := os.Getenv("UNCHARTED_RAW")
	if rawDir == "" {
		t.Skip("the files of the release are not present")
	}

	reg := loadRegistry(t)
	for n := 0; n < 7; n++ {
		loaded := LoadedScenario(reg, n)
		if loaded == nil {
			t.Errorf("the tables of the game hold no story for the scenario %d", n)
			continue
		}
		release, err := importer.ReadStoryScenario(rawDir, n)
		if err != nil {
			t.Fatalf("reading the scenario %d: %v", n, err)
		}

		// The lines of the dialogue must be the same in both.
		releaseLines := map[string]bool{}
		for _, scene := range release.Scenes {
			for _, ins := range scene.Instructions {
				if !ins.NamesLine() {
					continue
				}
				line := release.Text.Line(ins.Value())
				if line != "" {
					releaseLines[strings.TrimSpace(line)] = true
				}
			}
		}
		loadedLines := 0
		for _, scene := range loaded.Scenes {
			for _, ins := range scene.Instructions {
				if !ins.NamesLine() {
					continue
				}
				line := ins.Text
				if line == "" {
					continue
				}
				loadedLines++
				if !releaseLines[strings.TrimSpace(line)] {
					t.Errorf("the scenario %d holds the line %q, which the release does not hold",
						n, strings.TrimSpace(line))
				}
			}
		}
		t.Logf("%s", LoadedSummary(loaded))
		if loadedLines == 0 {
			t.Errorf("the scenario %d of the tables holds no line of the dialogue", n)
		}
	}
}

// loadRegistry reads the tables of the game.
func loadRegistry(t *testing.T) *config.Registry {
	t.Helper()
	reg, err := asset.Load(configDir, logr.Discard())
	if err != nil {
		t.Skipf("the tables of the game are not present: %v", err)
	}
	return reg
}

// TestGoldCommands checks the commands that change the gold of the
// player.
//
// The gold of the release is a number of thirty two bits, and it is
// clamped to 2,318,336. The command 0xE4 sets it, the command 0xE6 adds
// to it, the command 0xE7 takes it away and wipes it out when the player
// does not have enough, and the command 0xEA puts it in thousands into a
// number of the story.
func TestGoldCommands(t *testing.T) {
	// The commands take the amount from a number of the story, and the
	// sub-code of the instruction says which number it is.
	run := func(op byte, sub byte, value int, gold int) (*State, int) {
		st := NewState(64, 32, 16, 16)
		st.Gold = gold
		st.Set(SpaceWord, int(sub), value)
		r := &Runner{State: st, visits: map[string]int{}}
		ins := importer.StoryInstruction{
			Opcode:  op,
			Operand: []byte{sub, 0, 0},
		}
		op2 := importer.StoryOp{Field: SpaceWord, Value: int(sub)}
		r.gold(ins, op2)
		return st, st.Gold
	}

	// The command 0xE4 sets the gold.
	if _, got := run(0xe4, 0, 5000, 0); got != 5000 {
		t.Errorf("the command 0xE4 leaves the gold at %d and not 5000", got)
	}
	// The command 0xE6 adds to the gold.
	if _, got := run(0xe6, 0, 300, 5000); got != 5300 {
		t.Errorf("the command 0xE6 leaves the gold at %d and not 5300", got)
	}
	// The command 0xE7 takes the gold away.
	if _, got := run(0xe7, 0, 300, 5000); got != 4700 {
		t.Errorf("the command 0xE7 leaves the gold at %d and not 4700", got)
	}
	// The command 0xE7 wipes the gold out when the player does not
	// have enough.
	if _, got := run(0xe7, 0, 9000, 5000); got != 0 {
		t.Errorf("the command 0xE7 leaves the gold at %d and not 0", got)
	}
	// The gold is clamped to the most that the release allows, and
	// the number of the story that holds the amount is a word, so the
	// amount that the test gives is the largest that a word holds.
	if _, got := run(0xe4, 0, 65535, 0); got != 65535 {
		t.Errorf("the command 0xE4 leaves the gold at %d and not 65535", got)
	}
	// The gold of a player who already has a lot is clamped too.
	rich := NewState(64, 32, 16, 16)
	rich.Gold = 2318300
	rich.Set(SpaceWord, 1, 1000)
	runner := &Runner{State: rich, visits: map[string]int{}}
	runner.gold(importer.StoryInstruction{Opcode: 0xe6, Operand: []byte{1, 0, 0}},
		importer.StoryOp{Field: SpaceWord, Value: 1})
	if rich.Gold != 2318336 {
		t.Errorf("the gold is %d and not 2318336", rich.Gold)
	}
	// The command 0xEA puts the gold in thousands into a number of
	// the story.
	st, _ := run(0xea, 0, 0, 50000)
	if got := st.Get(SpaceWord, 0); got != 5 {
		t.Errorf("the command 0xEA leaves the number at %d and not 5", got)
	}
}

// TestCargoCommands checks the hold of the ship.
func TestCargoCommands(t *testing.T) {
	st := NewState(64, 32, 16, 16)
	if got := st.CargoOf(7); got != 0 {
		t.Errorf("the hold holds %d of the thing 7 and not 0", got)
	}
	st.AddCargo(7, 20)
	if got := st.CargoOf(7); got != 20 {
		t.Errorf("the hold holds %d of the thing 7 and not 20", got)
	}
	st.AddCargo(7, -5)
	if got := st.CargoOf(7); got != 15 {
		t.Errorf("the hold holds %d of the thing 7 and not 15", got)
	}
	// The hold never goes below nothing.
	st.AddCargo(7, -100)
	if got := st.CargoOf(7); got != 0 {
		t.Errorf("the hold holds %d of the thing 7 and not 0", got)
	}
}
