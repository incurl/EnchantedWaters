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
	// StoryOpGold is a change that the story makes to the gold of the
	// player.
	StoryOpGold
	// StoryOpCargo is a change that the story makes to the hold of the
	// ship.
	StoryOpCargo
	// StoryOpCondition is a test of one bit of the mask of the
	// conditions of the story.
	StoryOpCondition
	// StoryOpScene is the story asking for the next block or the next
	// scene of the scenario.
	StoryOpScene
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
	case StoryOpGold:
		return "gold"
	case StoryOpCargo:
		return "cargo"
	case StoryOpScene:
		return "scene"
	case StoryOpCondition:
		return "condition"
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
//
// The names come from the routine that every command calls, and the
// evidence is in docs/story-work-log.md. The count after every name is
// the number of the times that the seven scenarios of the release use
// the command.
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
	// storyCmdShowText shows a line of text in a window.
	//
	// The command reads a number of sixteen bits, builds the text into
	// the buffer at 0x620 with the routine at 0x4DB5, and draws it
	// with the routine at 0x4330. The seven scenarios use it four
	// thousand three hundred and seventeen times, which makes it the
	// most used command of the story.
	storyCmdShowText = 0xc8
	// storyCmdWindow does something to a window of the interface.
	//
	// The command reads a byte and gives it to the routine at 0x4204,
	// which looks at the window at 0xBC78. The scenarios use it four
	// thousand and forty nine times.
	storyCmdWindow = 0xc0
	// storyCmdDraw draws something.
	//
	// The command is a far call into the graphics unit, and it has no
	// operand. The scenarios use it four thousand three hundred and
	// one times.
	storyCmdDraw = 0xc7
	// storyCmdSound plays a sound.
	//
	// The command reads a number of sixteen bits and gives it to the
	// routine at 0x43FA, which passes it to the sound of the game at
	// 0x79FE. The scenarios use it three thousand three hundred and
	// forty five times.
	storyCmdSound = 0xcc
	// storyCmdSetGold sets the gold of the player.
	//
	// The routine at 0x47D3 writes the number of the story into the
	// thirty two bits at 0x1432 and 0x1434, and it clamps them to
	// 2,318,336.
	storyCmdSetGold = 0xe4
	// storyCmdAddGold adds to the gold of the player.
	//
	// The routine at 0x480F adds the number of the story to the gold,
	// and it clamps the sum to 2,318,336.
	storyCmdAddGold = 0xe6
	// storyCmdSpendGold takes gold from the player.
	//
	// The routine at 0x4851 compares the number of the story with the
	// gold: when the gold is enough it takes the gold away, and when it
	// is not it wipes the gold out and leaves the player with nothing.
	storyCmdSpendGold = 0xe7
	// storyCmdGoldInThousands puts the gold of the player, in
	// thousands, into a number of the story.
	//
	// The routine at 0x4935 divides the gold by ten thousand and stores
	// the result in the number of the story that the sub-code names.
	storyCmdGoldInThousands = 0xea
	// storyCmdNumberToSum moves a number of the story into the thirty
	// two bits at 0xBC94, shifted left by eight.
	storyCmdNumberToSum = 0xec
	// storyCmdSumToNumber moves the thirty two bits at 0xBC94 back into
	// a number of the story.
	storyCmdSumToNumber = 0xed
	// storyCmdClearAndScan clears a number of the story and looks
	// through the list of the story.
	storyCmdClearAndScan = 0xee
	// storyCmdCargo does something to the hold of the ship.
	//
	// The routine at 0x4607 walks ten records of thirty bytes, and
	// every one of them has five slots of a byte at the offset 0x16 and
	// five slots of a word at the offset 0x0C. It finds the slot that
	// holds the thing that the sub-code names and adds or takes away
	// the number that the operand names.
	storyCmdCargo = 0xe2
	// storyCmdNextBlock asks for the next block of the story.
	//
	// The command writes the value one into the word at 0xBC90, and the
	// main loop at 0x59C4 reads it: when the word is not zero, the
	// story loads the block after this one.
	storyCmdNextBlock = 0xf1
	// storyCmdNextScene asks for the next scene of the story.
	//
	// The command writes the value one into the word at 0xBC92, and the
	// main loop at 0x59B5 reads it: when the word is not zero, the
	// story loads the scene after this one.
	storyCmdNextScene = 0xf0

	// The three instructions of the conditions of the story. They are
	// one family: each of them tests one bit of the mask of the
	// conditions at DS:0xEE4, and the bit is the first byte of the
	// operand. The second value of the comparison comes from the opcode
	// itself, which is why the target is the whole of the two bytes that
	// follow the bit.
	//
	// The handler of the release at the offset 0x54EE reads one byte,
	// takes the byte of the mask at sub>>3 and the bit at sub&7, and
	// keeps 0 or 1. At the offset 0x551B it reads a second bit only when
	// the sub-command of the opcode is 2; otherwise it takes the command
	// of the opcode and keeps its lowest bit.
	//
	//	0xA3  the command is 3, so the second value is 1 and the
	//	      comparison is "greater or equal": the bit is set.
	//	0xAC  the command is 0, so the second value is 0 and the
	//	      comparison is "equal": the bit is clear.
	//	0xAD  the command is 1, so the second value is 1 and the
	//	      comparison is "not equal": the bit is clear.
	storyCondIfSet       = 0xa3
	storyCondIfClear     = 0xac
	storyCondIfClearJump = 0xad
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
	case StoryKindText:
		// The first kind copies a number of the world into a number of
		// the state of the story, or builds a number of sixteen bits out
		// of two bytes. The handler of the release is at the offset
		// 0x514E.
		op.Kind = StoryOpSet
	case StoryKindMath:
		// The arithmetic of the story works on the numbers of its state.
		op.Kind = StoryOpSet
	case StoryKindBranch:
		// The third kind tests a condition or compares two numbers of
		// the state, and it branches when the comparison holds.
		op.Kind = StoryOpWait
		op.Target = ins.BranchTarget()
		switch ins.Opcode {
		case storyCondIfSet, storyCondIfClear, storyCondIfClearJump:
			// The instruction tests one bit of the mask of the
			// conditions, and the bit is the first byte of the
			// operand.
			op.Kind = StoryOpCondition
		}
	case StoryKindCommand:
		switch ins.Opcode {
		case storyCmdEndBlock:
			op.Kind = StoryOpEnd
		case storyCmdJump:
			op.Kind = StoryOpBranch
			op.Target = ins.Jump()
		case storyCmdClearNumber, storyCmdSetNumber:
			op.Kind = StoryOpSet
		case storyCmdSetGold, storyCmdAddGold, storyCmdSpendGold,
			storyCmdGoldInThousands, storyCmdNumberToSum, storyCmdSumToNumber:
			op.Kind = StoryOpGold
		case storyCmdCargo:
			op.Kind = StoryOpCargo
		case storyCmdNextBlock, storyCmdNextScene:
			op.Kind = StoryOpScene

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
// The release has seventy four of these instructions in the seven
// scenarios, and the evidence is in docs/story-work-log.md.
func (i StoryInstruction) IsChoice() bool {
	if i.Opcode != 0x8c || len(i.Operand) < 4 {
		return false
	}
	return i.Sub() == storySubChoice || i.Sub() == storySubChoiceOther
}

// IsWait reports whether an instruction waits for the world of the game.
//
// The instruction with the opcode 0x8C and the sub-code 0x17 is one of
// the waits, and the release has forty one of them in the seven
// scenarios.
//
// The waits are branches like the others: the sub-code says which number
// of the state the instruction compares, and the operand says what it
// compares it with. The story waits because the number does not reach
// the value, not because the instruction is a different command.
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
// IsCondition reports whether an instruction tests one bit of the mask
// of the conditions of the story.
//
// The three instructions of the conditions are 0xA3, 0xAC and 0xAD, and
// they are the field 2 of the third kind of block. The evidence is in
// docs/story-work-log.md.
func (i StoryInstruction) IsCondition() bool {
	switch i.Opcode {
	case storyCondIfSet, storyCondIfClear, storyCondIfClearJump:
		return true
	}
	return false
}

// ConditionBit returns the number of the bit of the mask of the
// conditions that an instruction tests.
//
// The bit is the first byte of the operand, and the handler of the
// release at the offset 0x54EE takes the byte of the mask at the bit
// shifted right three and the bit in it at the bit and seven.
func (i StoryInstruction) ConditionBit() int {
	if !i.IsCondition() || len(i.Operand) < 1 {
		return -1
	}
	return int(i.Operand[0])
}

// ConditionHolds reports whether the test of an instruction of the
// conditions holds for a bit of the mask.
//
// The second value of the comparison comes from the command of the
// opcode: the handler of the release keeps the lowest bit of the command
// when the sub-command is not 2. So 0xA3, whose command is 3, compares
// the bit with 1 and holds when the bit is set; 0xAC, whose command is 0,
// compares it with 0 and holds when the bit is clear; and 0xAD, whose
// command is 1, compares it with 1 and holds when the bit is clear.
func (i StoryInstruction) ConditionHolds(bitSet bool) bool {
	value := 0
	if bitSet {
		value = 1
	}
	// The second value is the lowest bit of the command.
	other := int(i.Opcode&3) & 1
	switch i.Opcode & 3 {
	case 0:
		return value == other
	case 1:
		return value != other
	case 2:
		return value <= other
	case 3:
		return value >= other
	}
	return false
}

func (i StoryInstruction) BranchTarget() int {
	if storyKind(i.Opcode) != StoryKindBranch || len(i.Operand) < 2 {
		return -1
	}
	return int(i.Operand[len(i.Operand)-2])<<8 | int(i.Operand[len(i.Operand)-1])
}
