package ui

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/peter/enchantedwaters/internal/config"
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
// choices of the story when the story asks the player to pick one. The
// portrait of the speaker is drawn beside the window when the tables of
// the game hold one for the name of the speaker.
type StoryPopup struct {
	// ui is the parent interface, and it gives the portrait of the
	// speaker.
	ui *UI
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
func NewStoryPopup(u *UI, r *story.Runner) *StoryPopup {
	p := &StoryPopup{ui: u, runner: r}
	p.next()
	return p
}

// portraitOf gives the number of the portrait of a speaker.
//
// The table of the characters of the story says which portrait every
// character has, and the name of the speaker is the name that the
// dialogue of the story writes.
//
// The result is minus one when the tables hold no portrait for the
// speaker.
func (s *StoryPopup) portraitOf(name string) int {
	if s.ui == nil || s.ui.cfg == nil {
		return -1
	}
	return config.PortraitOfSpeaker(s.ui.cfg.OriginalStoryNPCs, name)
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
	// The window is as tall as the portrait of the speaker, with a
	// little space above and below it.
	boxHeight := 96
	if s.ui != nil && s.ui.art != nil && len(s.ui.art.Portraits) > 0 {
		boxHeight = 80 + 16
	}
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

	// The portrait of the speaker is drawn on the left of the window
	// when the tables of the game hold one, and the text then starts
	// after it.
	textLeft := left + 12
	if index := s.portraitOf(speakerName(s.line.Speaker)); index >= 0 && s.ui != nil {
		if s.ui.DrawPortrait(c, index, left+8, top+8) {
			textLeft = left + 8 + 64 + 12
		}
	}

	if len(s.choices) > 0 {
		s.drawChoices(c, textLeft, top+12)
		return
	}

	y := top + 10
	if s.line.Speaker != "" {
		render.DrawText(c, speakerName(s.line.Speaker), textLeft, y, storySpeakerColour)
		y += 13
	}
	// The line of the dialogue may be long, so it is broken into the
	// lines that fit in the window.
	for _, part := range wrapText(s.line.Text, right-textLeft-12) {
		if y > top+boxHeight-14 {
			break
		}
		render.DrawText(c, part, textLeft, y, storyTextColour)
		y += 11
	}
}

// speakerName gives the name of a speaker without the bars.
//
// The lines of the release that name a speaker begin and end with a bar,
// and the game shows the name and not the bars.
func speakerName(line string) string {
	name := line
	if len(name) > 0 && name[0] == '|' {
		name = name[1:]
	}
	if len(name) > 0 && name[len(name)-1] == '|' {
		name = name[:len(name)-1]
	}
	return name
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
// The words are kept whole, and a word that is too long for the width is
// broken in the middle.
func wrapText(s string, width int) []string {
	if width <= 0 {
		return []string{s}
	}
	var out []string
	for _, paragraph := range splitLines(s) {
		line := ""
		for _, word := range splitWords(paragraph) {
			candidate := word
			if line != "" {
				candidate = line + " " + word
			}
			if render.TextWidth(candidate) <= width {
				line = candidate
				continue
			}
			if line != "" {
				out = append(out, line)
				line = ""
			}
			for render.TextWidth(word) > width {
				// The word is too long for the width, and it is
				// broken in the middle.
				split := 1
				for render.TextWidth(word[:split+1]) <= width {
					split++
				}
				out = append(out, word[:split])
				word = word[split:]
			}
			line = word
		}
		out = append(out, line)
	}
	if len(out) == 0 {
		out = append(out, "")
	}
	return out
}

// splitWords breaks a text at the spaces that it holds.
func splitWords(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' {
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		}
	}
	if start < len(s) {
		out = append(out, s[start:])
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
