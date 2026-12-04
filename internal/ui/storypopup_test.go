package ui

import (
	"testing"

	"github.com/peter/enchantedwaters/internal/config"
	"github.com/peter/enchantedwaters/internal/render"
	"github.com/peter/enchantedwaters/internal/story"
)

// TestStoryPopupShowsTheDialogue checks the window of the conversation.
//
// The window of the conversation shows the lines of the dialogue of the
// story of the original game, and the lines come out of the tables of the
// game.
func TestStoryPopupShowsTheDialogue(t *testing.T) {
	u := testUI(t)
	if !u.OpenStory() {
		t.Skip("the tables of the game hold no story")
	}

	if u.popups.Len() == 0 {
		t.Fatal("the story did not open")
	}
	popup, ok := u.popups.Peek().(*StoryPopup)
	if !ok {
		t.Fatalf("the popup is not the window of the conversation: %T", u.popups.Peek())
	}

	// The opening of the scenario of the start waits for the world of
	// the game before it says anything, so the runner is told that the
	// world has moved on and it walks to the first line.
	advanceToTheFirstLine(t, popup)

	// The window of the conversation shows the line that the runner
	// gives it.
	if popup.line.Text == "" && len(popup.choices) == 0 {
		t.Errorf("the window of the conversation shows nothing at all, and the runner is at the offset %d",
			popup.runner.Offset())
	}
	t.Logf("the window shows %q, spoken by %q", popup.line.Text, popup.line.Speaker)
	if popup.Title() != "Story" {
		t.Errorf("the title of the window is %q and not %q", popup.Title(), "Story")
	}
}

// advanceToTheFirstLine tells the runner that the world of the game has
// moved on until the window of the conversation holds a line.
//
// The scenes of the release start with the tests of the conditions, and
// the opening of the scenario of the start waits for the world before it
// says anything. The runner stops when it waits, and this helper tells
// it that the world has done what it was waiting for.
func advanceToTheFirstLine(t *testing.T, popup *StoryPopup) {
	t.Helper()
	for i := 0; i < 64; i++ {
		if popup.line.Text != "" || len(popup.choices) > 0 {
			return
		}
		popup.runner.WaitFor()
		step := popup.runner.Step()
		popup.line = step.Line
		popup.choices = step.Choices
	}
}

// TestStoryPopupDraws checks that the window of the conversation draws
// without a fault.
func TestStoryPopupDraws(t *testing.T) {
	u := testUI(t)
	if !u.OpenStory() {
		t.Skip("the tables of the game hold no story")
	}

	canvas := render.NewCanvas(LogicalWidth, LogicalHeight)
	u.canvas = canvas
	u.popups.Draw(canvas)
}

// TestStoryRunnerGivesLines checks that the runner of the story that the
// tables of the game hold gives the lines of the dialogue.
func TestStoryRunnerGivesLines(t *testing.T) {
	u := testUI(t)
	scenario := u.storyScenario()
	if scenario == nil {
		t.Skip("the tables of the game hold no story")
	}

	// The opening of the story waits for the numbers of the world: the
	// branches of the third kind of block compare two numbers of the
	// state, and the story goes round in circles until the world makes
	// them differ. The test gives every number of the state its own
	// index, so that no comparison of two of them holds.
	state := story.NewState(64, 32, 16, 16)
	// The story reads the date of the session, as the game gives it.
	state.WorldSource = func() [6]int { return [6]int{17, 5, 1522, 0, 0, 0} }
	runner := story.New(scenario, state)

	// The opening of the scenario of the start waits for the world of
	// the game: the loops at the head of the scene run until a number
	// of the story is above the number that the branch compares it
	// with, and only the game writes those numbers. The game sets them
	// when the world has done what the story was waiting for, so the
	// test does what the game does.
	lines := 0
	for i := 0; i < 400; i++ {
		step := runner.Step()
		if step.Kind == story.StepSpeak {
			lines++
			if step.Line.Text == "" {
				t.Fatal("the runner gives an empty line")
			}
			break
		}
		if step.Kind == story.StepWait {
			// The game has moved on, and the numbers of the story
			// that the loop reads are the ones of the world.
			for _, place := range []int{0x00, 0x02, 0x0b, 0x0c, 0x11} {
				state.SetNumber(place, 1)
			}
			runner.WaitFor()
			continue
		}
		runner.Advance(-1)
	}
	if lines == 0 {
		t.Error("the runner of the tables gives no line of the dialogue")
	}
}

// TestStoryPortraits checks the portraits of the speakers of the story.
//
// The table of the characters of the story holds the twenty one named
// characters with their portraits, and the two roles that the story names
// most often are not in that table: they have portraits of their own.
func TestStoryPortraits(t *testing.T) {
	u := testUI(t)

	// The two roles that the story names most often.
	if got := config.PortraitOfSpeaker(u.cfg.OriginalStoryNPCs, "Old Guild Worker"); got != config.PortraitOldGuildWorker {
		t.Errorf("the old guild worker has the portrait %d and not %d", got, config.PortraitOldGuildWorker)
	}
	if got := config.PortraitOfSpeaker(u.cfg.OriginalStoryNPCs, "Head Trader"); got != config.PortraitHeadTrader {
		t.Errorf("the head trader has the portrait %d and not %d", got, config.PortraitHeadTrader)
	}

	// Every character of the table has a portrait that the sheet holds.
	//
	// The table of the release holds twenty one records, and two of them
	// are the two governors general, so the map holds twenty names.
	count := 0
	for name, npc := range u.cfg.OriginalStoryNPCs {
		if npc.Portrait < 0 || npc.Portrait >= 128 {
			t.Errorf("the character %q has the portrait %d, which the sheet of the portraits does not hold",
				name, npc.Portrait)
		}
		count++
	}
	if count != 20 {
		t.Errorf("the table holds %d names and not 20", count)
	}
	t.Logf("the table holds %d names of the characters of the story", count)

	// A speaker that no table holds has no portrait.
	if got := config.PortraitOfSpeaker(u.cfg.OriginalStoryNPCs, "Nobody"); got != -1 {
		t.Errorf("a speaker that no table holds has the portrait %d and not -1", got)
	}
}

// TestStoryPortraitIsDrawn checks that the window of the conversation
// draws the portrait of the speaker.
func TestStoryPortraitIsDrawn(t *testing.T) {
	u := testUI(t)
	if !u.OpenStory() {
		t.Skip("the tables of the game hold no story")
	}
	loadTestArt(t, u)
	if u.art == nil || len(u.art.Portraits) == 0 {
		t.Skip("the pictures of the original game are not present")
	}

	popup, ok := u.popups.Peek().(*StoryPopup)
	if !ok {
		t.Fatalf("the popup is not the window of the conversation: %T", u.popups.Peek())
	}
	name := speakerName(popup.line.Speaker)
	index := popup.portraitOf(name)
	if index < 0 {
		t.Skipf("the tables hold no portrait for the speaker %q", name)
	}
	t.Logf("the speaker %q has the portrait %d", name, index)

	// The portrait is drawn when the window is drawn.
	canvas := render.NewCanvas(LogicalWidth, LogicalHeight)
	u.canvas = canvas
	popup.Draw(canvas)

	// The window of the conversation is at the bottom of the screen,
	// and the portrait is on its left.
	found := false
	for y := LogicalHeight - 120; y < LogicalHeight-20; y++ {
		for x := 24; x < 100; x++ {
			c := canvas.Image().RGBAAt(x, y)
			// The portrait is not the colour of the window.
			if c != storyBoxFill && c.A == 0xFF {
				found = true
			}
		}
	}
	if !found {
		t.Error("the portrait of the speaker was not drawn in the window")
	}
}
