package ui

import (
	"testing"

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

	if popup.line.Text == "" && len(popup.choices) == 0 {
		t.Error("the window of the conversation shows nothing at all")
	}
	if popup.Title() != "Story" {
		t.Errorf("the title of the window is %q and not %q", popup.Title(), "Story")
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

	runner := story.New(scenario, story.NewState(64, 32, 16, 16))
	lines := 0
	for i := 0; i < 100; i++ {
		step := runner.Step()
		if step.Kind == story.StepSpeak {
			lines++
			if step.Line.Text == "" {
				t.Fatal("the runner gives an empty line")
			}
			break
		}
		if step.Kind == story.StepWait {
			break
		}
		runner.Advance(-1)
	}
	if lines == 0 {
		t.Error("the runner of the tables gives no line of the dialogue")
	}
}
