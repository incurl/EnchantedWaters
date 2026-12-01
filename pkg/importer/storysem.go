package importer

// This file turns the instructions of the story of the release into a
// model of what the story does: the lines that the player reads, the
// choices that the player makes, the conditions that the story waits for,
// and the changes that the story makes to its own state.
//
// The evidence for every statement here is in docs/story-work-log.md.

// StoryOpKind says what an instruction of the story does.
//
// The opcode of an instruction is not a command but a field of three parts:
// the kind of the block from the bits 0 and 1, a field of the bits 2 and
// 3, and a field of the bits 4 and 5. The four kinds of block are at
// 0x514E, 0x534E, 0x5488 and 0x5617 in the segment 0x2DFF of the release,
// and the last of them has a table of sixty four commands at the offset
// 0x563B.
type StoryOpKind int

const (
	// StoryOpUnknown is an instruction that the model does not know.
	StoryOpUnknown StoryOpKind = iota
	// StoryOpSpeech is a line of the dialogue that the player reads.
	StoryOpSpeech
	// StoryOpChoice is a choice that the player makes.
	StoryOpChoice
	// StoryOpBranch is a jump to another place of the scene.
	StoryOpBranch
	// StoryOpEnd is the end of a scene.
	StoryOpEnd
	// StoryOpSet is a change that the story makes to a number of its state.
	StoryOpSet
	// StoryOpWait is a condition that the story waits for.
	StoryOpWait
	// StoryOpAction is a change that the story makes to the world.
	StoryOpAction
)

// StoryOp is the meaning of one instruction of the story.
type StoryOp struct {
	// Kind says what the instruction does.
	Kind StoryOpKind
	// Command is the number of the command in the table of the kind of the
	// block of the instruction.
	//
	// For the fourth kind of block the command is the opcode less 0xC0,
	// and for the other kinds it is the field of the bits 2 and 3.
	Command int
	// Field is the field of the bits 4 and 5 of the opcode.
	//
	// The field says in which of the four spaces of the numbers of the
	// story the operand of the instruction is to be found.
	Field int
	// Sub is the sub-code of the instruction.
	Sub byte
	// Value is the number of the operand of the instruction.
	//
	// The number is the offset of the entry of a line of the dialogue in
	// the table of the text of the release when the instruction names a
	// line, and it is the number of the story when it does not.
	Value int
	// Line is the line of the dialogue that the instruction names, and it
	// is empty when the instruction names no line.
	Line string
	// Number is the number of the story that the instruction names, and it
	// is minus one when the instruction names no number.
	//
	// A number of the story is a place in one of the four spaces of the
	// state of the story, and the number of the space and the place in it
	// are in Space and Index.
	Number int
	// Space is the space of the state of the story in which the number of
	// the story is, from 0 to 3.
	Space int
	// Index is the place of the number of the story in its space.
	Index int
}

// StoryNumber is a number of the state of the story.
//
// The state of the story is in four spaces. The third of them is a mask of
// bits, and it is the condition that the story waits for: the story waits
// for a bit of a word of the mask to be set.
type StoryNumber struct {
	// Space is the space of the number, from 0 to 3.
	Space int
	// Index is the place of the number in its space.
	Index int
}

// IsBit reports whether the number is a bit of a mask of the third space.
func (n StoryNumber) IsBit() bool { return n.Space == 2 }

// Bit returns the number of the bit of the mask that the number names.
func (n StoryNumber) Bit() int { return n.Index & 7 }

// String returns the number in the form that the text of the release uses.
//
// The text of the release writes the numbers of the story with a dollar
// and the number of the place in the space, so the number of the story is
// written $d12 for the twelfth place of the first space.
func (n StoryNumber) String() string {
	return "$d" + itoa(n.Index)
}

// itoa writes a number in base ten.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// storyNumberSubCodeSpaces holds the space of each sub-code that names a
// number of the story.
//
// The sub-codes that name a number of the story are the ones whose
// operand does not name a line of the dialogue in any of the seven
// scenarios of the release. The evidence is in
// docs/story-work-log.md.
var storyNumberSubCodeSpaces = map[byte]int{
	0x06: 0, 0x11: 0, 0x12: 0, 0x15: 0, 0x18: 0, 0x19: 0,
	0x4f: 0, 0x62: 0, 0x8c: 0, 0xc7: 0, 0xd0: 0, 0xeb: 0,
	0xee: 0, 0xf0: 0,
}

// Classify gives the meaning of an instruction of the story.
//
// The text of the scenario gives the line that the instruction names, and
// the text is empty when the instruction names no line.
func (s *StoryScenario) Classify(ins StoryInstruction) StoryOp {
	op := StoryOp{
		Kind:    StoryOpUnknown,
		Command: int(ins.Opcode&0x3f) >> 2,
		Field:   int(ins.Opcode&0x30) >> 4,
		Sub:     ins.Sub(),
		Value:   ins.Value(),
		Number:  -1,
	}

	// The fourth kind of block has its own table of sixty four commands,
	// and the command is the opcode less 0xC0.
	if ins.Opcode >= 0xc0 {
		op.Command = int(ins.Opcode) - 0xc0
	}

	// The instructions of the kinds 0, 1 and 2 that carry a text name a
	// line of the dialogue.
	if ins.NamesLine() {
		op.Line = s.Text.Line(ins.Value())
		if op.Line != "" {
			op.Kind = StoryOpSpeech
			return op
		}
		// The operand names no line, so it is a number of the story.
		op.Kind = StoryOpSet
	}

	// The sub-codes that name a number of the story.
	if space, ok := storyNumberSubCodeSpaces[op.Sub]; ok && ins.Opcode < 0xc0 {
		op.Kind = StoryOpSet
		op.Space = space
		op.Index = op.Value
		op.Number = op.Value
	}

	return op
}
