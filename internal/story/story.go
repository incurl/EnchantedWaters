// Package story runs the story of the original game.
//
// The story of the release is in seven scenarios. Every scenario is a
// list of blocks of instructions, and the instructions of a block are
// run in the order in which the game runs them. The instructions change
// the state of the story, they wait for the state to be right, they show
// the lines of the dialogue, and they branch.
//
// # The model
//
// The runner keeps the state of the story in four spaces, and the numbers
// of the story are places in those spaces. The third space is a mask of
// bits, and it is the condition that the story waits for.
//
// The runner walks the instructions of a block one at a time. A line of
// the dialogue stops the walk, and the player reads it and the walk
// continues. A branch that waits for a condition stops the walk, and the
// player answers and the walk continues.
package story

import (
	"fmt"

	"github.com/peter/enchantedwaters/pkg/importer"
)

// The spaces of the state of the story.
//
// The release looks the numbers of the story up in one of four spaces,
// and the field of the bits 4 and 5 of the opcode says in which one. The
// routine at the offset 0x5107 of the segment 0x2DFF of the release is
// the one that does it.
const (
	// SpaceByte holds the bytes of the state.
	SpaceByte = 0
	// SpaceWord holds the words of the state.
	SpaceWord = 1
	// SpaceBit holds the mask of the conditions.
	SpaceBit = 2
	// SpaceOther holds the rest of the state.
	SpaceOther = 3
)

// State is the state of the story.
//
// The state is in four spaces. The first holds bytes, the second holds
// words, the third holds a mask of bits, and the fourth holds the rest.
//
// The names of the numbers of the story are the ones that the text of
// the release uses, so the twelfth number of the first space is $d12.
type State struct {
	// World holds the numbers of the world that the story reads: the
	// day, the month, the year, a flag and two other numbers.
	//
	// The game sets them from the world, and the story of the release
	// reads only the day and the month of them.
	World [6]int
	// WorldSource gives the numbers of the world when it is set.
	//
	// The game sets it, so that the story reads the date of the session
	// and not a number that was written into the state by hand. It is
	// nil when the state holds the numbers itself.
	WorldSource func() [6]int
	// Gold is the gold of the player.
	//
	// The release keeps it in thirty two bits at 0x1432 and 0x1434,
	// and it clamps it to 2,318,336.
	Gold int
	// Cargo holds the things that the ship carries, and the number of
	// every one of them.
	Cargo map[int]int
	// Bytes holds the bytes of the first space.
	Bytes []byte
	// Words holds the words of the second space.
	Words []uint16
	// Bits holds the mask of the conditions of the third space.
	Bits []byte
	// Other holds the numbers of the fourth space.
	Other []uint16
}

// NewState makes a state with room for the numbers of a story.
//
// The counts are the number of places in each space that the story uses.
func NewState(bytes, words, bits, other int) *State {
	return &State{
		Cargo: map[int]int{},
		Bytes: make([]byte, bytes),
		Words: make([]uint16, words),
		Bits:  make([]byte, bits),
		Other: make([]uint16, other),
	}
}

// AddCargo adds a number of a thing to the hold of the ship.
//
// A number that takes the hold below nothing leaves the hold empty.
func (s *State) AddCargo(item, amount int) {
	if s.Cargo == nil {
		s.Cargo = map[int]int{}
	}
	s.Cargo[item] += amount
	if s.Cargo[item] < 0 {
		s.Cargo[item] = 0
	}
}

// CargoOf gives the number of a thing that the ship carries.
func (s *State) CargoOf(item int) int {
	if s.Cargo == nil {
		return 0
	}
	return s.Cargo[item]
}

// Get returns the number of the state that the name holds.
//
// The name is the number of the place in the space that the field says,
// and the space is the field of the bits 4 and 5 of the opcode.
//
// The result is zero when the place is past the end of its space, and
// the release reads the numbers of the story in the same way: a number
// that is not there is a number of zero.
func (s *State) Get(space, index int) int {
	switch space {
	case SpaceByte:
		if index < 0 || index >= len(s.Bytes) {
			return 0
		}
		return int(s.Bytes[index])
	case SpaceWord:
		// The second space is the word at the place that the table of
		// the numbers names: the routines of the release at the offsets
		// 0x509B and 0x5107 read the word that the table holds at the
		// place and then use it as the address of the number.
		place := s.Get(SpaceByte, index)
		if place < 0 || place >= len(s.Words) {
			return 0
		}
		return int(s.Words[place])
	case SpaceBit:
		// The third space is a mask of bits, and the release names
		// the byte of the mask and the bit in it with the sub-code
		// of the instruction: the bits 3 to 5 of the sub-code name
		// the byte, and the bits 0 to 2 name the bit in it.
		byteIndex, bit := splitBit(index)
		if byteIndex < 0 || byteIndex >= len(s.Bits) {
			return 0
		}
		if s.Bits[byteIndex]&(1<<bit) == 0 {
			return 0
		}
		return 1
	case SpaceOther:
		if index < 0 || index >= len(s.Other) {
			return 0
		}
		return int(s.Other[index])
	}
	return 0
}

// Set writes a number into the state.
//
// A number of the third space is a bit of the mask of the conditions, and
// the bit that it names is the number and seven, so the number seven is
// the first bit of the first byte.
func (s *State) Set(space, index, value int) {
	switch space {
	case SpaceByte:
		if index < 0 || index >= len(s.Bytes) {
			return
		}
		s.Bytes[index] = byte(value)
	case SpaceWord:
		// The second space writes through the place that the table of
		// the numbers names.
		place := s.Get(SpaceByte, index)
		if place < 0 || place >= len(s.Words) {
			return
		}
		s.Words[place] = uint16(value)
	case SpaceBit:
		byteIndex, bit := splitBit(index)
		if byteIndex < 0 || byteIndex >= len(s.Bits) {
			return
		}
		if value != 0 {
			s.Bits[byteIndex] |= 1 << bit
		} else {
			s.Bits[byteIndex] &^= 1 << bit
		}
	case SpaceOther:
		if index < 0 || index >= len(s.Other) {
			return
		}
		s.Other[index] = uint16(value)
	}
}

// splitBit takes a number of the third space apart into the byte of the
// mask and the bit in it.
//
// The release takes the byte from the bits 3 to 5 of the number and the
// bit in it from the bits 0 to 2, so the number nine is the second bit
// of the second byte.
func splitBit(index int) (byteIndex, bit int) {
	if index < 0 {
		return -1, 0
	}
	return index >> 3, index & 7
}

// IsBitSet reports whether the bit of the mask of the conditions is set.
//
// The release takes the bit with the sub-code of the condition: the bits
// 3 to 5 of the sub-code name the byte of the mask, and the bits 0 to 2
// name the bit in it.
func (s *State) IsBitSet(sub byte) bool {
	byteIndex := int(sub >> 3)
	bit := int(sub & 7)
	if byteIndex < 0 || byteIndex >= len(s.Bits) {
		return false
	}
	return s.Bits[byteIndex]&(1<<bit) != 0
}

// MaskedWord returns the bits of the mask of the conditions that the
// sub-code names.
//
// The release reads the byte of the mask at the offset 0xEE4 that the
// sub-code names with its bits 3 to 5, and it keeps the bits of that
// byte from the bit that the bits 0 to 2 of the sub-code name upwards.
func (s *State) MaskedWord(sub byte) int {
	byteIndex := int(sub >> 3)
	bit := int(sub & 7)
	if byteIndex < 0 || byteIndex >= len(s.Bits) {
		return 0
	}
	return int(s.Bits[byteIndex] >> bit)
}

// SetNumber writes a number of the story into the table of the numbers.
//
// The game sets the numbers that the story reads when it waits for the
// world: the loops of a scene run until a number of the story reaches
// the value that a branch compares it with, and only the game knows when
// that has happened.
func (s *State) SetNumber(index, value int) {
	if index < 0 {
		return
	}
	s.Set(SpaceByte, index, value)
	if index < len(s.Words) {
		s.Words[index] = uint16(value)
	}
}

// Number gives a number of the table of the numbers of the story.
func (s *State) Number(index int) int { return s.Get(SpaceByte, index) }

// SetBit sets or clears the bit of the mask of the conditions.
func (s *State) SetBit(sub byte, on bool) {
	byteIndex := int(sub >> 3)
	bit := int(sub & 7)
	if byteIndex < 0 || byteIndex >= len(s.Bits) {
		return
	}
	if on {
		s.Bits[byteIndex] |= 1 << bit
	} else {
		s.Bits[byteIndex] &^= 1 << bit
	}
}

// Line is one line of the dialogue that the story shows.
type Line struct {
	// Speaker is the name of the speaker of the line, and it is empty
	// when the line names no speaker.
	Speaker string
	// Text is the text of the line.
	Text string
}

// Step is one thing that the story asks the player to do.
type Step struct {
	// Line is the line of the dialogue that the story shows, and it is
	// empty when the story asks for a choice.
	Line Line
	// Choices holds the choices of the story when it asks for one.
	Choices []string
	// Kind says what the step is.
	Kind StepKind
}

// StepKind says what a step of the story is.
type StepKind int

const (
	// StepSpeak is a line of the dialogue.
	StepSpeak StepKind = iota
	// StepChoose is a choice that the player makes.
	StepChoose
	// StepWait is the story waiting for the world of the game.
	StepWait
)

// choiceTarget is the place that the story goes to when the player picks
// a choice.
type choiceTarget struct {
	// index is the number of the choice.
	index int
	// count is the number of the choices.
	count int
	// target is the place in the scene that the story goes to.
	target int
}

// sceneOf returns the scene that the runner is in, or an empty scene
// when the runner has come to the end of the story.
func sceneOf(r *Runner) importer.StoryScene {
	if r.scene < 0 || r.scene >= len(r.Scenario.Scenes) {
		return importer.StoryScene{}
	}
	return r.Scenario.Scenes[r.scene]
}

// Runner runs the story of one scenario.
//
// The runner holds the state of the story and the place in the block
// that the story has reached.
type Runner struct {
	// Scenario is the scenario that the runner runs.
	//
	// It is nil when the story comes out of the tables of the game
	// instead of the files of the release.
	Scenario *importer.StoryScenario
	// State is the state of the story.
	State *State

	scenario int
	scene    int
	offset   int
	// block and index are the place in the story of the tables of the
	// game.
	block int
	index int
	// speaker is the name of the speaker that the last line named.
	speaker string
	// choices holds the lines of the dialogue that the story is making
	// a list of, and they are the choices that the player picks from.
	choices []string
	// choiceIndex is the number of the choice that the player made.
	choiceIndex int
	// waiting is true when the story waits for the world of the game.
	waiting bool
	// waitAt is the offset of the instruction that the story waits at.
	waitAt int
	// asked is true when the story has asked the player a question and
	// is waiting for the answer.
	asked bool
	// answer is the number of the choice that the player made.
	answer int
	// choiceTargets holds the places that the story goes to for each
	// of the choices of the question.
	choiceTargets []choiceTarget
	// choiceText is the text of the choice that the story is making.
	choiceText string
	// visits holds the number of the times that the runner has been at
	// each place of the story.
	visits map[string]int
}

// New makes a runner for a scenario with a state.
func New(scenario *importer.StoryScenario, state *State) *Runner {
	return &Runner{
		Scenario: scenario,
		State:    state,
		visits:   map[string]int{},
	}
}

// OpenState makes a state that the story does not wait in.
//
// The story of the release waits for the numbers of the world: the
// branches of the third kind of block compare two numbers of the state,
// and the story goes round in circles until the world makes them differ.
// A state in which every number is different from every other one has no
// comparison that holds, so the story goes on to the end.
//
// The game uses it when it opens the story, so that the player sees the
// whole of the dialogue of a scene instead of waiting for a world that
// has not been built yet.
func OpenState() *State {
	st := NewState(256, 256, 32, 256)
	// The numbers of the story start at zero, which is what the release
	// reads for a place that holds nothing: the routine at 0x5A95 zeroes
	// the counter of the block and the game fills the table of the
	// numbers at DS:0xEEC as it runs.
	//
	// The mask of the conditions at DS:0xEE4 is filled by the game as
	// well, and a scene of the story starts by testing the bits that say
	// which events have already happened. A state in which no bit is set
	// is the state of a game that has done nothing yet, and the story
	// then takes the branches that skip the events that need a condition.
	//
	// The state that the game hands to the story is the one that says
	// what the player has done; this one is the state of a session that
	// is opened on its own, and it holds no condition at all.
	return st
}

// OpenStateWithConditions returns the state of a session whose mask of
// the conditions holds the given bits.
//
// The release gates the events of a scene on the bits of the mask at
// DS:0xEE4: the instruction 0xA3 branches when the bit is set, and the
// instructions 0xAC and 0xAD branch when it is clear. The game sets the
// bits as the player completes the events, and the story reads them to
// know which events it must run.
func OpenStateWithConditions(bits ...int) *State {
	st := OpenState()
	for _, bit := range bits {
		if bit < 0 || bit > 255 {
			continue
		}
		st.SetBit(byte(bit), true)
	}
	return st
}

// cycle reports whether the story is going round in circles in a scene.
//
// The story of the release waits for the world of the game in the same
// block, and the game comes back to the block again and again, and the
// runner must not spin for ever.
//
// The runner counts the lines that the scene shows, and when the scene
// has shown the same line many times over, the story is waiting for
// something that only the world of the game can do.
func (r *Runner) cycle(scene importer.StoryScene, offset int) bool {
	key := fmt.Sprintf("%d:%d", scene.Index, offset)
	r.visits[key]++
	return r.visits[key] > 32
}

// loops reports whether a branch that goes backwards is going round in
// circles.
//
// The story of the release waits for the world of the game with a loop
// that goes back to an earlier instruction: the loop runs until a number
// of the story reaches the value that the branch compares it with, and
// only the game can write that number. The runner counts how many times
// the loop has gone round, and when it has gone round many times over,
// the story is waiting for something that only the world can do.
func (r *Runner) loops(scene importer.StoryScene, from, to int) bool {
	if to >= from {
		return false
	}
	return r.cycle(scene, to)
}

// WaitFor tells the runner that the world of the game has changed, and
// that the story may go on.
//
// The story of the release waits for the world of the game, and the game
// comes back to the block of the story again and again. The runner stops
// when the story waits, and the world calls this method when it has
// done something that the story is waiting for.
func (r *Runner) WaitFor() {
	r.visits = map[string]int{}
	r.waiting = false
}

// Scene returns the number of the scene that the runner is in.
func (r *Runner) Scene() int { return r.scene }

// Offset returns the offset of the instruction that the runner is at.
func (r *Runner) Offset() int { return r.offset }

// Done reports whether the story of the scenario has ended.
func (r *Runner) Done() bool {
	return r.scene >= len(r.Scenario.Scenes)
}

// Step runs the story until it has something to show the player.
//
// The result is the line of the dialogue that the story shows, or the
// choices that it offers, and the run of the story continues with the
// call to Advance.
//
// The result is empty when the story has ended.
func (r *Runner) Step() Step {
	// The story is waiting for the world of the game, and the world has
	// not done anything yet, so the runner stays where it is.
	if r.waiting {
		return Step{Kind: StepWait}
	}

	// The runner walks the instructions of the scene until it finds
	// something to show. A scene of the release can hold a loop that
	// goes back to an earlier instruction, so the walk is bounded: a
	// scene that has not shown anything after many instructions is a
	// scene that waits for the world of the game.
	const walkLimit = 4096
	for walked := 0; !r.Done(); walked++ {
		if walked >= walkLimit {
			r.waiting = true
			r.waitAt = r.offset
			return Step{Kind: StepWait}
		}
		scene := r.Scenario.Scenes[r.scene]
		ins, ok := r.instructionAt(scene, r.offset)
		if !ok {
			// The offset is not the start of an instruction. It is
			// either the end of the block, or a place that a
			// branch named and that the lengths of the opcodes do
			// not put an instruction at.
			next, found := r.nextInstructionAfter(scene, r.offset)
			if !found {
				// The block has ended, and the story goes to
				// the next block.
				r.scene++
				r.offset = 0
				continue
			}
			r.offset = next
			continue
		}

		// The story waits for the player to answer a question.
		if r.asked {
			return Step{Kind: StepWait}
		}

		op := r.Scenario.Classify(ins)
		switch op.Kind {
		case importer.StoryOpSpeech:
			line := r.lineOf(op)
			r.advance(ins)
			if importer.IsSpeaker(line.Text) {
				// The line names a speaker, and the story shows
				// the name and not a sentence.
				r.speaker = line.Text
				continue
			}
			return Step{Kind: StepSpeak, Line: line}

		case importer.StoryOpBranch:
			target := op.Target
			r.advance(ins)
			if target >= 0 && r.hasOffset(scene, target) {
				r.offset = target
			}
			continue

		case importer.StoryOpGold:
			// The story changes the gold of the player.
			r.gold(ins, op)
			r.advance(ins)
			continue

		case importer.StoryOpCargo:
			// The story changes the hold of the ship.
			r.cargo(ins, op)
			r.advance(ins)
			continue

		case importer.StoryOpScene:
			// The story asks for the next block or the next scene.
			r.advance(ins)
			continue

		case importer.StoryOpAction:
			// An order to the world. The game does the work, and
			// the story carries on.
			r.advance(ins)
			continue

		case importer.StoryOpCondition:
			// The instruction tests one bit of the mask of the
			// conditions, and the story goes to the target when
			// the test holds.
			target := op.Target
			taken := r.branches(ins, op)
			r.advance(ins)
			if taken && target >= 0 && r.hasOffset(scene, target) {
				if r.loops(scene, ins.Offset, target) {
					r.waiting = true
					r.waitAt = ins.Offset
					return Step{Kind: StepWait}
				}
				r.offset = target
			}
			continue

		case importer.StoryOpWait:
			// The third kind of block compares two numbers of the
			// state and branches when they differ, or when they are
			// the same.
			//
			// The instruction with the opcode 0x8C is not a
			// comparison at all: the sub-codes 0x09 and 0x0A offer
			// a choice to the player, and the sub-code 0x17 waits
			// for the world of the game.
			if ins.IsChoice() {
				// The instruction is one of the choices of the
				// story, and the player must pick one of them.
				//
				// The operand of the instruction holds the
				// number of the choice that it is, the number of
				// the choices, and the place that the story goes
				// to when the player picks this one.
				r.advance(ins)
				r.choiceTargets = append(r.choiceTargets, choiceTarget{
					index:  int(ins.Operand[1]),
					count:  int(ins.Operand[2]),
					target: int(ins.Operand[3]),
				})
				r.choices = append(r.choices, r.choiceText)
				if len(r.choices) >= int(ins.Operand[2]) {
					// The list of the choices is full, and the
					// player must pick one of them.
					choices := r.choices
					r.choices = nil
					r.asked = true
					return Step{Kind: StepChoose, Choices: choices}
				}
				continue
			}
			// The branch is taken when the comparison holds, and
			// the story then goes to the target of the
			// instruction. A target that is not the start of an
			// instruction is not followed: the lengths of the
			// opcodes of the first three kinds of block are not
			// known for every one of them, and a few of the
			// targets of the release fall between two
			// instructions. The story then carries on with the
			// next instruction, which is what the release does
			// when the branch is not taken.
			target := op.Target
			taken := r.branches(ins, op)
			r.advance(ins)
			if taken && target >= 0 && r.hasOffset(scene, target) {
				if r.loops(scene, ins.Offset, target) {
					r.waiting = true
					r.waitAt = ins.Offset
					return Step{Kind: StepWait}
				}
				r.offset = target
			}
			continue

		case importer.StoryOpSet:
			r.apply(ins, op)
			r.advance(ins)
			continue

		case importer.StoryOpEnd:
			r.scene++
			r.offset = 0
			continue

		default:
			// An order to the world. The game does the work, and
			// the story carries on.
			r.advance(ins)
			continue
		}
	}
	return Step{}
}

// Advance goes on from the step that the player has read or answered.
//
// The choice is the number of the choice that the player made, and it
// is minus one when the player did not choose.
func (r *Runner) Advance(choice int) {
	r.choiceIndex = choice
	if r.asked {
		// The player has answered the question of the story, and
		// the story goes on from the place of the answer.
		r.asked = false
		r.answer = choice
		r.branchToChoice(sceneOf(r), choice)
	}
	if r.waiting {
		// The story was waiting for the world of the game, and the
		// world has had its chance, so the runner looks at the
		// condition again.
		r.waiting = false
	}
}

// branchToChoice sends the story to the place of the choice that the
// player picked.
//
// The choice that the player picked holds the place that the story goes
// to, and the release holds it in the last byte of its operand.
func (r *Runner) branchToChoice(scene importer.StoryScene, choice int) {
	for _, t := range r.choiceTargets {
		if t.index == choice {
			r.offset = t.target
			return
		}
	}
	r.choiceTargets = nil
}

// Waiting reports whether the story waits for the world of the game.
func (r *Runner) Waiting() bool { return r.waiting }

// instructionAt returns the instruction that is at an offset of a scene.
func (r *Runner) instructionAt(scene importer.StoryScene, offset int) (importer.StoryInstruction, bool) {
	for _, ins := range scene.Instructions {
		if ins.Offset == offset {
			return ins, true
		}
	}
	return importer.StoryInstruction{}, false
}

// nextInstructionAfter returns the offset of the first instruction of a
// scene that is at or after an offset.
//
// The result is false when the scene has no instruction there or after
// it.
func (r *Runner) nextInstructionAfter(scene importer.StoryScene, offset int) (int, bool) {
	for _, ins := range scene.Instructions {
		if ins.Offset >= offset {
			return ins.Offset, true
		}
	}
	return 0, false
}

// hasOffset reports whether an offset of a scene is the start of an
// instruction.
//
// A branch whose target is not the start of an instruction is not
// followed, because the lengths of the opcodes of the first three kinds
// of block are not known for every one of them, and a few of the
// targets of the release fall between two instructions.
func (r *Runner) hasOffset(scene importer.StoryScene, offset int) bool {
	_, ok := r.instructionAt(scene, offset)
	return ok
}

// advance moves the runner on to the next instruction of the scene.
func (r *Runner) advance(ins importer.StoryInstruction) {
	r.offset = ins.Offset + 1 + len(ins.Operand)
}

// lineOf gives the line of the dialogue that an instruction names.
//
// The line that names a speaker is the name of the speaker, and the
// other lines are sentences.
func (r *Runner) lineOf(op importer.StoryOp) Line {
	text := trimLine(op.Line)
	if importer.IsSpeaker(text) {
		return Line{Speaker: text, Text: text}
	}
	return Line{Speaker: r.speaker, Text: text}
}

// branches reports whether an instruction of the third kind of block
// takes its branch.
//
// The handler of the release at the offset 0x5590 of the segment 0x2DFF
// compares two numbers of the state, and the command of the bits 0 and 1
// of the opcode says which comparison it is: the numbers are the same,
// they differ, the first is smaller, or the first is not smaller.
//
// The field of the bits 4 and 5 says which of the two numbers the
// instruction compares: the field 2 is the mask of the conditions and
// every other field is a number of the state.
func (r *Runner) branches(ins importer.StoryInstruction, op importer.StoryOp) bool {
	if len(ins.Operand) < 2 {
		return false
	}

	// The three instructions of the conditions test one bit of the mask
	// of the conditions, and the bit is the first byte of the operand.
	// The second value of the comparison comes from the command of the
	// opcode and not from the operand, so the two bytes that follow the
	// bit are the target.
	if ins.IsCondition() {
		return ins.ConditionHolds(r.State.IsBitSet(byte(ins.ConditionBit())))
	}

	// Every other instruction of the third kind compares two numbers of
	// the state, and the command of the bits 0 and 1 of the opcode says
	// which comparison it is.
	//
	// The release looks the two numbers up at the offsets 0x5573 and
	// 0x5580: the second operand byte names the first number and the
	// first operand byte names the second one, so both sides of the
	// comparison are numbers of the state. The field of the bits 4 and 5
	// says in which of the four spaces of the state the two numbers are.
	space := op.Field
	left := r.State.Get(space, int(ins.Operand[1]))
	right := r.State.Get(space, int(ins.Operand[0]))
	switch op.Command {
	case 0:
		return left == right
	case 1:
		return left != right
	case 2:
		return left <= right
	case 3:
		return left >= right
	}
	return false
}

// gold makes the change to the gold of the player that an instruction
// asks for.
//
// The gold of the player is a number of thirty two bits, and the release
// clamps it to 2,318,336. The commands are the ones that the work log
// names: the command 0xE4 sets the gold, the command 0xE6 adds to it, the
// command 0xE7 takes it away, and the command 0xEA puts the gold in
// thousands into a number of the story.
func (r *Runner) gold(ins importer.StoryInstruction, op importer.StoryOp) {
	amount := r.State.Get(op.Field, op.Value)
	switch ins.Opcode {
	case 0xe4:
		// Set the gold.
		r.State.Gold = clampGold(amount)
	case 0xe6:
		// Add to the gold.
		r.State.Gold = clampGold(r.State.Gold + amount)
	case 0xe7:
		// Take the gold away, or wipe it out when the player does
		// not have enough.
		if r.State.Gold < amount {
			r.State.Gold = 0
			return
		}
		r.State.Gold -= amount
	case 0xea:
		// Put the gold in thousands into a number of the story.
		r.State.Set(op.Field, op.Value, r.State.Gold/10000)
	}
}

// cargo makes the change to the hold of the ship that an instruction asks
// for.
//
// The routine of the release at 0x4607 walks ten records of thirty bytes,
// and every one of them has five slots of a byte and five slots of a
// word. It finds the slot that holds the thing that the sub-code names
// and adds or takes away the number that the operand names.
func (r *Runner) cargo(ins importer.StoryInstruction, op importer.StoryOp) {
	item := int(ins.Sub())
	amount := op.Value
	r.State.AddCargo(item, amount)
}

// clampGold keeps the gold of the player under the most that the release
// allows.
func clampGold(amount int) int {
	const mostGold = 2318336
	if amount < 0 {
		return 0
	}
	if amount > mostGold {
		return mostGold
	}
	return amount
}

// The sources of the numbers of the world that the first kind of block
// copies into the numbers of the story.
//
// The handler of the first kind of block at the offset 0x5252 of the
// release chooses one of these with the field of the bits 2 and 3 of the
// opcode, and the command of the bits 0 and 1 says what it does with it.
const (
	// worldDay is the day of the month, at DS:0x734.
	worldDay = 0
	// worldMonth is the month, at DS:0x735.
	worldMonth = 1
	// worldYear is the year, at DS:0x736.
	worldYear = 2
	// worldFlag is a flag of the world, at DS:0xE32.
	worldFlag = 3
	// worldMoney is a number of the world, at DS:0xA0A4.
	worldMoney = 4
	// worldOther is another number of the world, at DS:0x737.
	worldOther = 5
)

// apply makes the change of the state that an instruction asks for.
func (r *Runner) apply(ins importer.StoryInstruction, op importer.StoryOp) {
	switch op.KindOfBlock {
	case importer.StoryKindText:
		// The first kind of block copies a number of the world into a
		// number of the story, or it sets a number of the story.
		r.kindText(ins, op)
	case importer.StoryKindMath:
		// The arithmetic of the story. The sub-code chooses the
		// operation and the operand names the place in the state.
		r.arithmetic(ins, op)
	case importer.StoryKindCommand:
		switch ins.Opcode {
		case 0xf8:
			// The command 0xF8 clears a number of the story.
			r.State.Set(op.Field, op.Value, 0)
		case 0xf9:
			// The command 0xF9 sets a number of the story.
			r.State.Set(op.Field, op.Value, r.State.Get(op.Field, op.Value))
		}
	default:
		// The first kind of block keeps a number of the story.
		r.State.Set(op.Field, op.Value, r.State.Get(op.Field, op.Value))
	}
}

// kindText makes the change of the state that an instruction of the first
// kind of block asks for.
//
// The handler of the release at the offset 0x5252 takes a number of the
// world with the field of the bits 2 and 3 of the opcode, and the command
// of the bits 0 and 1 says which of the four spaces of the state of the
// story it writes it into.
func (r *Runner) kindText(ins importer.StoryInstruction, op importer.StoryOp) {
	subCommand := int(ins.Opcode&0x0c) >> 2

	// The first operand byte names the place of the table of the
	// numbers that the instruction writes: the release indexes the table
	// with it at the offset 0x5270.
	index := int(ins.Sub())
	if len(ins.Operand) > 0 {
		index = int(ins.Operand[0])
	}

	// The instruction reads a third byte when the field of the bits 2
	// and 3 is 3, the field of the bits 4 and 5 is 0 and the field of
	// the bits 0 and 1 is 0: it shifts the number of the story left by
	// eight and adds the byte to it, which is how the story builds a
	// number of sixteen bits out of two bytes.
	if subCommand == 3 && op.Field == 0 && op.Command == 0 && len(ins.Operand) >= 3 {
		old := r.State.Get(SpaceByte, index)
		r.writeNumber(index, old<<8+int(ins.Operand[2]))
		return
	}

	value := r.worldValue(subCommand)
	if value < 0 {
		// The instruction takes no number of the world, and it keeps
		// the number of the story as it is.
		return
	}
	r.writeNumber(index, value)
}

// writeNumber writes a number into the table of the numbers of the story.
//
// The table of the release is one table of words at DS:0xEEC, and the
// four spaces of the state are four ways of reading it: the first space
// is the word at a place, the second is the word at the place that the
// word at a place names, the third is a bit of the mask of the
// conditions, and the fourth is a number of the world.
//
// The store of the release at the offset 0x527B writes a word at the
// place, so the model keeps the number in the place of the words and in
// the place of the bytes, and a read of either space sees it.
func (r *Runner) writeNumber(index, value int) {
	if index < 0 {
		return
	}
	r.State.Set(SpaceByte, index, value)
	if index < len(r.State.Words) {
		r.State.Words[index] = uint16(value)
	}
}

// worldValue gives the number of the world that an instruction of the
// first kind of block copies.
//
// The result is minus one when the instruction copies no number of the
// world.
func (r *Runner) worldValue(subCommand int) int {
	world := r.State.World
	if r.State.WorldSource != nil {
		world = r.State.WorldSource()
	}
	switch subCommand {
	case 2:
		return world[worldDay]
	case 3:
		return world[worldMonth]
	case 4:
		return world[worldYear]
	case 5:
		return world[worldFlag]
	case 6:
		return world[worldMoney]
	case 7:
		return world[worldOther]
	}
	return -1
}

// arithmetic makes the change of the state that an arithmetic
// instruction asks for.
//
// The operations are the ones of the handler of the release at the
// offset 0x53FC: the addition, the subtraction, the multiplication and
// the division.
func (r *Runner) arithmetic(ins importer.StoryInstruction, op importer.StoryOp) {
	if len(ins.Operand) < 2 {
		return
	}
	// The handler of the release reads two bytes: the first one names
	// the number that the instruction writes, and the second one names
	// the number that it reads. Both are looked up in the state, so the
	// arithmetic of the story works on the numbers of the story and not
	// on a literal.
	// The field of the bits 4 and 5 of the opcode says in which of the
	// four spaces of the state the two numbers are.
	space := op.Field
	destination := int(ins.Operand[0])
	source := int(ins.Operand[1])
	di := r.State.Get(space, destination)
	si := r.State.Get(space, source)

	// The operation is the field of the bits 0, 1 and 5 of the opcode,
	// which is what the release masks at the offset 0x5361.
	switch ins.Opcode & 0x23 {
	case 0:
		di += si
	case 1:
		di -= si
	case 2:
		di *= si
	case 3:
		if si != 0 {
			di /= si
		}
	case 0x1d:
		// The shift left of the release, by the bits 0 to 2 of the
		// sub-code.
		di <<= uint(ins.Sub() & 7)
	case 0x1e, 0x1f:
		di >>= uint(ins.Sub() & 7)
	default:
		return
	}
	r.State.Set(space, destination, di)
}

// trimLine removes the line break at the end of a line of the dialogue.
func trimLine(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}

// String returns the state in a form that is easy to read.
func (s *State) String() string {
	return fmt.Sprintf("the bytes %v, the words %v, the bits %v, the other %v",
		s.Bytes, s.Words, s.Bits, s.Other)
}

// Visits gives the number of the times that the runner has been at each
// place of the story, for the tests and the tools.
func (r *Runner) Visits() map[string]int { return r.visits }

// Asked reports whether the story has asked the player a question and is
// waiting for the answer.
func (r *Runner) Asked() bool { return r.asked }
