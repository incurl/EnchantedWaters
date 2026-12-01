package importer

// This file turns the instructions of the story of the release into a
// model of what the story does: the lines that the player reads, the
// choices that the player makes, the conditions that the story waits for,
// and the changes that the story makes to its own state.
//
// The evidence for every statement here is in docs/story-work-log.md.

// The kinds of block of the story.
//
// The opcode of an instruction is not a command but a field of three
// parts: the kind of the block from the bits 6 and 7, a field of the bits
// 4 and 5, and a field of the bits 2 and 3. The main loop of the release
// takes the opcode apart at the offset 0x597F of the segment 0x2DFF and
// sends it to one of four handlers, at 0x514E, 0x534E, 0x5488 and 0x5617.
const (
	// StoryKindText is the kind of the instructions that carry the text
	// of the dialogue and the state of the story.
	StoryKindText = 0
	// StoryKindMath is the kind of the instructions that do the
	// arithmetic of the story.
	StoryKindMath = 1
	// StoryKindBranch is the kind of the instructions that wait for a
	// condition of the story and branch.
	StoryKindBranch = 2
	// StoryKindCommand is the kind of the instructions that give the
	// orders to the world.
	StoryKindCommand = 3
)

// The kinds of the arithmetic of the story.
//
// The handler of the second kind chooses the operation with the sub-code
// of the instruction, at the offset 0x53FC of the segment 0x2DFF.
const (
	// storyMathAdd adds.
	storyMathAdd = 0
	// storyMathSubtract takes away.
	storyMathSubtract = 1
	// storyMathMultiply multiplies.
	storyMathMultiply = 2
	// storyMathDivide divides.
	storyMathDivide = 3
)

// StoryOpKind says what an instruction of the story does.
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
	// StoryOpEnd is the end of a block or of a scene.
	StoryOpEnd
	// StoryOpSet is a change that the story makes to a number of its state.
	StoryOpSet
	// StoryOpWait is a condition that the story waits for.
	StoryOpWait
	// StoryOpAction is a change that the story makes to the world.
	StoryOpAction
)

// String returns the name of the kind of an instruction.
func (k StoryOpKind) String() string {
	switch k {
	case StoryOpSpeech:
		return "speech"
	case StoryOpChoice:
		return "choice"
	case StoryOpBranch:
		return "branch"
	case StoryOpEnd:
		return "end"
	case StoryOpSet:
		return "set"
	case StoryOpWait:
		return "wait"
	case StoryOpAction:
		return "action"
	}
	return "unknown"
}

// StoryOp is the meaning of one instruction of the story.
type StoryOp struct {
	// Kind says what the instruction does.
	Kind StoryOpKind
	// KindOfBlock is the kind of the block of the instruction, from 0 to
	// 3, and it is the field of the bits 6 and 7 of the opcode.
	KindOfBlock int
	// Field is the field of the bits 4 and 5 of the opcode.
	//
	// The field says in which of the four spaces of the numbers of the
	// story the operand of the instruction is to be found.
	Field int
	// Command is the command of the instruction.
	//
	// For the fourth kind of block the command is the opcode less 0xC0,
	// and for the other kinds it is the field of the bits 0 and 1.
	Command int
	// Sub is the sub-code of the instruction.
	Sub byte
	// Value is the number of the operand of the instruction.
	//
	// The number is the offset of the entry of a line of the dialogue in
	// the table of the text of the release when the instruction names a
	// line, and it is a number of the story when it does not.
	Value int
	// Line is the line of the dialogue that the instruction names, and it
	// is empty when the instruction names no line.
	Line string
	// Target is the place in the scene that a jump goes to, and it is
	// minus one when the instruction is no jump.
	Target int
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

// storyKind returns the kind of the block of an instruction.
//
// The kind is in the two bits of the opcode from 6 to 7.
func storyKind(opcode byte) int {
	return int(opcode >> 6)
}

// storyField returns the field of the bits 4 and 5 of an opcode.
//
// The field says in which of the four spaces of the numbers of the story
// the operand of the instruction is to be found.
func storyField(opcode byte) int {
	return int(opcode&0x30) >> 4
}

// storyCommand returns the command of the bits 0 and 1 of an opcode.
//
// The first kind of block uses this field to choose its command, and the
// other kinds use the field of the bits 2 and 3.
func storyCommand(opcode byte) int {
	return int(opcode & 3)
}

// The sub-codes that mean something in particular.
//
// The sub-code is the first operand byte of an instruction, and it says
// what the rest of the operand means.
const (
	// storySubChoice is the sub-code of the instruction that offers a
	// choice of the story.
	//
	// The instruction with this sub-code and the opcode 0x8C is one
	// of the choices, and its operand holds the number of the choice,
	// the number of the choices, and the place that the story goes
	// to when the player picks this one.
	storySubChoice = 0x0a
	// storySubChoiceOther is the other sub-code of the choices.
	//
	// The release has both, and they are the same thing.
	storySubChoiceOther = 0x09
	// storySubWait is the sub-code of the instruction that waits for
	// the world of the game.
	storySubWait = 0x17
)

// The commands of the fourth kind of block that the model knows.
//
// The table of the sixty four commands is at the offset 0x563B of the
// segment 0x2DFF of the release, and the command is the opcode less 0xC0,
// but the opcodes themselves are written here, because the model compares
// them with the opcode of an instruction.
const (
	// storyCmdEndBlock ends a block of a scene.
	//
	// The handler of this command at the offset 0x56C7 of the release
	// clears the pointer of the scene, and the main loop stops when the
	// handler gives no bytes back.
	storyCmdEndBlock = 0xf2
	// storyCmdNext goes on to the next instruction.
	//
	// The handler of this command at the offset 0x5953 of the release
	// only steps the offset of the instruction on by one, so it is the
	// end of nothing at all.
	storyCmdNext = 0xff
	// storyCmdJump jumps to another place of the scene.
	storyCmdJump = 0xfe
	// storyCmdClearNumber clears a number of the story.
	storyCmdClearNumber = 0xf8
	// storyCmdSetNumber sets a number of the story.
	storyCmdSetNumber = 0xf9
)

// Classify gives the meaning of an instruction of the story.
//
// The text of the scenario gives the line that the instruction names, and
// the text is empty when the instruction names no line.
func (s *StoryScenario) Classify(ins StoryInstruction) StoryOp {
	op := StoryOp{
		Kind:        StoryOpUnknown,
		KindOfBlock: storyKind(ins.Opcode),
		Field:       storyField(ins.Opcode),
		Command:     storyCommand(ins.Opcode),
		Sub:         ins.Sub(),
		Value:       ins.Value(),
		Target:      -1,
	}

	// The instructions that carry the text name a line of the dialogue.
	if ins.NamesLine() {
		if s.Text != nil {
			op.Line = s.Text.Line(ins.Value())
		}
		if op.Line == "" {
			// The instruction comes out of the tables of the game,
			// and it holds the line of the dialogue itself.
			op.Line = ins.Text
		}
		if op.Line != "" {
			op.Kind = StoryOpSpeech
			return op
		}
		// The operand names no line, so it is a number of the story.
		op.Kind = StoryOpSet
		return op
	}

	switch op.KindOfBlock {
	case StoryKindMath:
		// The arithmetic of the story works on the numbers of its state.
		op.Kind = StoryOpSet
	case StoryKindBranch:
		// The third kind waits for a condition and branches.
		op.Kind = StoryOpWait
		op.Target = ins.BranchTarget()
	case StoryKindCommand:
		switch ins.Opcode {
		case storyCmdEndBlock:
			op.Kind = StoryOpEnd
		case storyCmdJump:
			op.Kind = StoryOpBranch
			op.Target = ins.Jump()
		case storyCmdClearNumber, storyCmdSetNumber:
			op.Kind = StoryOpSet
		default:
			op.Kind = StoryOpAction
		}
	}

	return op
}

// IsChoice reports whether an instruction offers a choice of the story.
//
// The instruction with the opcode 0x8C and the sub-code 0x09 or 0x0A is
// one of the choices, and its operand holds the number of the choice,
// the number of the choices, and the place that the story goes to when
// the player picks this one.
//
// The release has sixty eight of these instructions in the seven
// scenarios, and the evidence is in docs/story-work-log.md.
func (i StoryInstruction) IsChoice() bool {
	if i.Opcode != 0x8c || len(i.Operand) < 4 {
		return false
	}
	return i.Sub() == storySubChoice || i.Sub() == storySubChoiceOther
}

// IsWait reports whether an instruction waits for the world of the game.
//
// The instruction with the opcode 0x8C and the sub-code 0x17 waits for
// the world of the game, and the release has thirty two of them in the
// seven scenarios.
func (i StoryInstruction) IsWait() bool {
	return i.Opcode == 0x8c && i.Sub() == storySubWait
}

// Jump returns the place in the scene that a jump goes to.
//
// The jump is the command 0xFE of the fourth kind of block, and the
// release sets the offset of the instruction to the number of the
// operand, so the number is the offset of the place in the block of the
// scene.
//
// The result is minus one when the instruction is no jump.
func (i StoryInstruction) Jump() int {
	if i.Opcode != 0xfe || len(i.Operand) < 2 {
		return -1
	}
	return int(i.Operand[0])<<8 | int(i.Operand[1])
}

// BranchTarget returns the place in the scene that a branch goes to.
//
// The branch is the third kind of block, and the release reads the number
// of the target with the call at 0x4CDB, which reads two bytes, big
// endian.
//
// The result is minus one when the instruction is no branch.
func (i StoryInstruction) BranchTarget() int {
	if storyKind(i.Opcode) != StoryKindBranch || len(i.Operand) < 2 {
		return -1
	}
	return int(i.Operand[len(i.Operand)-2])<<8 | int(i.Operand[len(i.Operand)-1])
}
