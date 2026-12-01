package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/peter/enchantedwaters/internal/render"
	"github.com/peter/enchantedwaters/internal/story"
)

// The colours of the conversation window.
var (
	// storyBoxFill is the colour of the window of the conversation.
	storyBoxFill = color.RGBA{0x10, 0x10, 0x28, 0xe8}
	// storyBoxEdge is the colour of the border of the window.
	storyBoxEdge = color.RGBA{0xc8, 0xb8, 0x78, 0xff}
	// storyTextColour is the colour of the text of the dialogue.
	storyTextColour = color.RGBA{0xf0, 0xe8, 0xd0, 0xff}
	// storySpeakerColour is the colour of the name of the speaker.
	storySpeakerColour = color.RGBA{0xf0, 0xd0, 0x60, 0xff}
	// storyChoiceColour is the colour of a choice that is offered.
	storyChoiceColour = color.RGBA{0xd0, 0xe0, 0xf0, 0xff}
)

// StoryPopup shows the conversation of the story.
//
// The popup shows one line of the dialogue at a time, and it offers the
// choices of the story when the story asks the player to pick one.
type StoryPopup struct {
	// runner runs the story.
	runner *story.Runner
	// line is the line of the dialogue that the popup shows.
	line story.Line
	// choices holds the choices that the story offers.
	choices []string
	// selected is the index of the highlighted choice.
	selected int
	// speaking is true when the popup shows a line of the dialogue.
	speaking bool
	// done is true when the story has ended.
	done bool
}

// NewStoryPopup creates the window of the conversation.
//
// The runner must already have a line to show, and the call to Step
// gives it one.
func NewStoryPopup(r *story.Runner) *StoryPopup {
	p := &StoryPopup{runner: r}
	p.next()
	return p
}

// Title implements Popup.
func (s *StoryPopup) Title() string { return "Story" }

// next asks the runner for the next thing to show.
func (s *StoryPopup) next() {
	step := s.runner.Step()
	switch step.Kind {
	case story.StepSpeak:
		s.line = step.Line
		s.choices = nil
		s.speaking = true
	case story.StepChoose:
		s.choices = step.Choices
		s.selected = 0
		s.speaking = false
	default:
		// The story waits for the world of the game, and there is
		// nothing to show yet.
		s.line = story.Line{}
		s.choices = nil
		s.speaking = false
		s.done = true
	}
}

// Update implements Popup.
func (s *StoryPopup) Update() bool {
	if s.done {
		return false
	}

	if len(s.choices) > 0 {
		// The story offers the choices, and the player picks one.
		if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
			s.selected = (s.selected - 1 + len(s.choices)) % len(s.choices)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
			s.selected = (s.selected + 1) % len(s.choices)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
			inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			s.runner.Advance(s.selected)
			s.next()
		}
		return true
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		s.runner.Advance(-1)
		s.next()
	}
	return true
}

// Draw implements Popup.
func (s *StoryPopup) Draw(c *render.Canvas) {
	w, h := c.Size()
	boxHeight := 96
	top := h - boxHeight - 16
	left := 24
	right := w - 24

	// The window of the conversation.
	c.Set(left, top, storyBoxEdge)
	c.Set(right-1, top, storyBoxEdge)
	c.Set(left, top+boxHeight-1, storyBoxEdge)
	c.Set(right-1, top+boxHeight-1, storyBoxEdge)
	for y := top + 1; y < top+boxHeight-1; y++ {
		for x := left + 1; x < right-1; x++ {
			c.Set(x, y, storyBoxFill)
		}
	}

	if len(s.choices) > 0 {
		s.drawChoices(c, left+12, top+12)
		return
	}

	y := top + 12
	if s.line.Speaker != "" {
		render.DrawText(c, s.line.Speaker, left+12, y, storySpeakerColour)
		y += 14
	}
	// The line of the dialogue may be long, so it is broken into the
	// lines that fit in the window.
	for _, part := range wrapText(s.line.Text, c.TextWidth(""), (right-left-24)/6) {
		render.DrawText(c, part, left+12, y, storyTextColour)
		y += 12
	}
}

// drawChoices draws the choices that the story offers.
func (s *StoryPopup) drawChoices(c *render.Canvas, x, y int) {
	for i, choice := range s.choices {
		colour := storyChoiceColour
		mark := "  "
		if i == s.selected {
			colour = storySpeakerColour
			mark = "> "
		}
		render.DrawText(c, mark+choice, x, y, colour)
		y += 12
	}
}

// wrapText breaks a line of the dialogue into the lines that fit in a
// width of the given number of pixels.
//
// The width of a character of the font of the game is six pixels, and the
// width that is given is in characters.
func wrapText(s string, _, chars int) []string {
	if chars <= 0 {
		return []string{s}
	}
	var out []string
	for _, paragraph := range splitLines(s) {
		for len(paragraph) > chars {
			out = append(out, paragraph[:chars])
			paragraph = paragraph[chars:]
		}
		out = append(out, paragraph)
	}
	if len(out) == 0 {
		out = append(out, "")
	}
	return out
}

// splitLines breaks a text at the line breaks that it holds.
func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' || s[i] == '\r' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}

// String returns a short description of the state of the popup.
func (s *StoryPopup) String() string {
	return fmt.Sprintf("the story, the scene %d", s.runner.Scene())
}
