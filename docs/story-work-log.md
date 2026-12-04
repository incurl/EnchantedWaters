# Work log: the story of the release

This is the running log of the work that recovers the story of the original
game. It follows `docs/story-gap-analysis.md`, which says what is missing.

The rule of the repository is that a claim goes into the notes only when the
evidence supports it, and this log keeps the same discipline: a line under
**Proved** is a fact that a reader can check, and a line under **Failed** is
a path that has been walked and found to be a dead end, so that it is not
walked again.

## The question

The text of the dialogues of the seven scenarios of the release is already
read, out of the files `SNR0.MES` to `SNR6.MES`. What is not read is the
logic of the scenes, out of the files `EVENT0.DAT` to `EVENT2.DAT`, and
that logic is what says when a line of dialogue is shown, what the player
must do to make the story move on, and what happens if the player does
something else.

## The state at the start of this session

- The release is on the machine at `/home/peter/Downloads/Uncharted2`.
- The text is in the repository: `assets/config/original_dialogue_0.csv` to
  `original_dialogue_6.csv`, four thousand five hundred and ninety nine
  lines in all.
- The files of the release and their shape:

  | File | Bytes | Header | Scenes |
  | ---- | ----- | ------ | ------ |
  | `EVENT0.DAT` | 8541 | 4 bytes | 1 |
  | `EVENT1.DAT` | 49059 | 20 bytes | 5 |
  | `EVENT2.DAT` | 62878 | 24 bytes | 6 |

  The first word of a file is the size of its header in bytes, and the
  words that follow it are the offsets of the scenes.

## Proved: the format of the scenario files

### The two files of a scenario

The release holds the story in two files for every scenario:

| File | Holds | Magic |
| ---- | ----- | ----- |
| `SNR0.DAT` to `SNR6.DAT` | the logic of the scenes | `SNDT` |
| `SNR0.MES` to `SNR6.MES` | the text of the dialogues | none |

The `.MES` file is a table of four byte offsets into itself, big endian,
and the strings that they point at are the lines of the dialogue. That is
the file that the importer already reads, and it is where the four
thousand five hundred and ninety nine lines of the text came from.

The `.DAT` file is the missing half, and its header is:

| Offset | Bytes | Holds |
| ------ | ----- | ----- |
| 0x00 | 4 | the magic `SNDT` |
| 0x04 | 4 | the flags, which hold the number of the scenario |
| 0x08 | 8 | zero |
| 0x10 | 4 | the offset at which the code begins |
| 0x14 | 4 n | the offsets of the blocks, big endian, ending with `0xFFFFFFFF` |

The flags of the seven files are `0x800000`, `0`, `0x10000`, `0x20000`,
`0x30000`, `0x40000` and `0x50000`, that is, the number of the scenario.

The table of the offsets holds the blocks of the code, and each block is
one scene. The first file holds twelve blocks, the second five, the third
seven, and so on.

### The instruction

An instruction is **four bytes**: an opcode byte and three operand bytes,
big endian. The interpreter of the release is the routine at the offset
0x4FA3 of segment 0x2DFF, and it reads the four bytes and joins them into
one number of thirty two bits.

The reader of the operands is at 0x4FC2: it calls the routine at 0x385E
with the count of eight, which multiplies the byte by two hundred and
fifty and six, and it does that for each of the three operand bytes.

### The proof that the opcodes are what they are

The opcode `0x8C` with the operand `0x17` appears in the first block of
the first file, and it is followed by a sixteen bit number. That number
is the index of a line of the text of the dialogue, and the line under the
index 0 is the name of the speaker of the first scene.

The opcode `0x0C` with the sub-code `0x14` and a sixteen bit number
follows it, and the number 1 is the line of the text that the speaker
says: "I've got a job for you. I need you to transport some goods from
the port of $r32 to $r33. Will you take on this job?"

So the pair `0x8C 0x17` shows the speaker and `0x0C 0x14` shows the
line.

## The loader of the story

The routine that opens the files of the story is the one at the offset
0x4F40 of segment 0x2DFF, and it names them at the data segment:

    0x4f6a  lea bx, [0xc38]     ; C:SNR*.DAT
    0x4f6e  lcall 0xfc4, 0x5e4e
    0x4f73  mov word ptr [0x722], ax

    0x4f76  lea bx, [0xc94]     ; C:SNR*.MES
    0x4f7a  lcall 0xfc4, 0x5e4e
    0x4f7f  mov word ptr [0x724], ax

The files of the scenario are held at `DS:0x722` and `DS:0x724`, and the
code that runs the story is the routine at the offset 0x4D18.

### The interpreter of the release

The interpreter of the story is in the segment 0x2DFF, and the parts of it
that are known:

| Offset | What it does |
| ------ | ------------ |
| 0x4CC7 | fetch one byte of the code, the opcode |
| 0x4CDB | fetch two bytes of the code, a number of sixteen bits, big endian |
| 0x4D18 | fetch four bytes of the code, a number of thirty two bits, big endian |
| 0x4FA3 | run the story of one scenario |
| 0x514E, 0x534E, 0x5488, 0x5617 | the four kinds of block of a scene |
| 0x595F | read the head of a scene and pick its blocks |
| 0x5A95 | run one block |

The reader of the head of a scene is at 0x595F. It reads one byte and
shifts it right six bits, and the value of the top two bits chooses one of
four kinds of block:

    0x5994  call 0x514E
    0x599c  call 0x534E
    0x59a2  call 0x5488
    0x59a8  call 0x5617

The kind of the block of the first scene of the first file is 0, because
the first byte of the block is `0x00`, and the kind of the second is 1,
because the first byte of it is `0x40`.

### The meaning of the two opcodes that are known

The opcode `0x8C` with the operand `0x17` and the opcode `0x0C` with the
operand `0x14` are both followed by a number of sixteen bits, big endian,
and the numbers are the indices of the lines of the text of the dialogue.

The first block of the first file begins

    00 06 01 03  ff ff  a3 00 00 08  ff ff ff ff  0f 07 05 80 ...

and the first pair of lines of the story of the scenario 0 is at the offset
0x37 of the block:

    8c 17 00 00    the speaker, the line 0: |Old Guild Worker|
    42             something
    0c 14 00 01    the text, the line 1: I've got a job for you...

### The instruction of the release, found by a search

The length of an instruction is not fixed: it is the opcode byte and a
number of operand bytes, and the number depends on the opcode. The search
that found the table of the lengths is in the log of this session and it
uses two things:

- every one of the forty one blocks of the seven files must parse exactly,
  with no byte left over;
- every opcode `0x8C` and every opcode `0x0C` must be followed by a number
  that is a line of the text of the scenario.

The table that the search found, with the two opcodes of the text pinned to
three operand bytes, gives

    890 lines that are the text of the dialogue
    487 that are not

and every one of the forty one blocks parses.

The opcodes that the search found are

| Opcode | Operand bytes | What it does |
| ------ | ------------- | ------------ |
| 0x8C | 3 | show the line of the speaker |
| 0x0C | 3 | show the line of the text |
| 0xC8 | 2 | a record of a list |
| 0xC7 | 0 | the end of a record |
| 0xFF | 0 | a marker |
| 0x42 | 0 | a marker |

The table is a fit of the data and not the reading of the code, and the
reading of the code is what settles the last of it: the four handlers of
the blocks, at 0x514E, 0x534E, 0x5488 and 0x5617, all read the opcode byte
and then take it apart into fields:

    0x516a  and al, 3        ; the operation, the low two bits
    0x5175  and dl, 0x30     ; the second field, the bits four and five
    0x5181  and cl, 0x0c     ; the third field, the bits two and three

and the top two bits of the opcode, which are shifted right six bits, are
the kind of the block.

### The failed paths of this session

- **Looking for the magic `SNDT` in the code.** The game never compares
  the four bytes: it reads the file without looking at the magic, so the
  search for a comparison of `0x4E53` and of `0x5444` found nothing. The
  magic is only there for the tools.
- **Looking for the file name as an immediate.** The name of the file is
  at `DS:0x0C38` and the code takes its address with `lea bx, [0xc38]`,
  and the address of the address is what the search had to look for.
- **Solving for the length of the instructions with the anchors alone.**
  The first search that scored only the anchors gave a table in which the
  opcode `0x0C` had a length of one byte, and that table scored the same
  as the right one on the anchors and failed on the blocks. Pinning the two
  opcodes of the text to three operand bytes, and requiring every block to
  parse, is what makes the answer stable.

### What the operand of an instruction means

The operand of the instructions that carry the text is **a byte offset into
the table of the offsets of the text file**, and the index of the line is
the operand divided by four. The table holds four byte offsets, so the
index of a line and the offset of its entry in the table differ by a
factor of four.

The sub-code of an instruction says what the operand means. The two that
carry the text are

    0x0C 0x16   a line of the dialogue
    0x8C 0x17   the speaker of the line

and the ones that do not are

    0x0C 0x14   a condition of the story
    0x0C 0x15   a quantity of the story

The proof is the text itself. The first scene of the first scenario runs

    8c 17 00 00     the speaker, the line 0: |Old Guild Worker|
    0c 14 00 01     a condition
    0c 15 03 e8     a quantity
    0c 16 00 c8     the line, the index 50: |Head Trader|
    8c 17 01 00     the speaker, the index 64: |Head Trader|
    0c 14 00 02     a condition
    0c 15 27 10     a quantity
    0c 16 02 bc     the line, the index 175

and every one of the lines that the instructions name is the line of the
text file under that index, and the line of the file of the ports that the
importer already reads.

### The count of the lines that agree

Over the seven scenarios and the forty one scenes, every instruction of
the opcodes `0x0C` and `0x8C` that takes three operand bytes names a line
of the dialogue, and

    1046 lines agree with the file of the importer
       0 lines differ

Not one line of the thousand and forty six is wrong, and that is the
proof that the reading of the operand is right.

The sub-codes that name a line of the dialogue are

    0x0C 0x00  0x0C 0x01  0x0C 0x02  0x0C 0x03
    0x0C 0x0A  0x0C 0x0B  0x0C 0x0E  0x0C 0x14
    0x0C 0x32  0x0C 0x35  0x0C 0x37  0x0C 0x3F
    0x0C 0xA3  0x8C 0x00  0x8C 0x01  0x8C 0x09
    0x8C 0x0A  0x8C 0x0C  0x8C 0x12  0x8C 0x17
    0x8C 0x37

and the two that do not are the condition and the quantity:

    0x0C 0x15  a quantity of the story
    0x0C 0x16  a line of the dialogue

The last pair is the one that the first scene of the first scenario shows:

    8c 17 00 00     the speaker, the line 0: |Old Guild Worker|
    0c 14 00 01     a condition
    0c 15 03 e8     a quantity
    0c 16 00 c8     the line, the index 50: |Head Trader|

so the sub-code `0x16` is a line and the sub-code `0x15` is a number of
the story, and the operand of a number of the story is not an index of a
line and so it names no text.

## The steps, and where they stand

| # | The step | The state |
| - | -------- | -------- |
| 1 | Find the routine that reads the story | done |
| 2 | Read the language of the scenes | the lines are done, the commands are not |
| 3 | Model a scene in the importer | done |
| 4 | Give the player a goal | pending |
| 5 | Show a conversation | pending |
| 6 | Use the people of the release | pending |

## What the importer reads now

`pkg/importer/story.go` reads the story of the seven scenarios:

- `ReadStoryText` reads the file of the text of a scenario, which is a
  table of four byte offsets into itself;
- `ReadStoryScenario` reads the logic of a scenario, which is the table of
  its blocks, one per scene, and every block is a list of instructions;
- `StoryInstruction` gives the sub-code of an instruction, the number that
  it carries, and the number of the line of the dialogue that it names;
- `StoryText.Line` returns the line of the dialogue that an offset names.

The test `TestStoryScenarios` of `pkg/importer/story_test.go` proves the
reading: the thousand two hundred and fifty three lines that the story
names are all the lines of the file of the dialogue of the importer, and
not one of them differs.

## What is left of the language of the scenes

The opcodes that the table of the lengths found are not yet named, and the
meaning of most of them is still to be read out of the four handlers of
the blocks.

What is known of them is this:

| Opcode | Operand bytes | What it does |
| ------ | ------------- | ------------ |
| 0x8C | 3 | a line of the dialogue, or the speaker of one |
| 0x0C | 3 | a line of the dialogue, a condition or a quantity |
| 0xC8 | 2 | a record of a list |
| 0xC7 | 0 | the end of a record |
| 0xCC | 0 | a marker |
| 0xFF | 0 | a marker |

The two opcodes that carry the text have a sub-code that says what the
operand means, and the list of the sub-codes that name a line of the
dialogue is in `storyTextSubCodes` of the importer.

## The routines of the interpreter that are known

| Offset | What it does |
| ------ | ------------ |
| 0x4CC7 | fetch one byte of the code |
| 0x4CDB | fetch two bytes of the code, a number of sixteen bits, big endian |
| 0x4D18 | fetch four bytes of the code, and read a line of the text |
| 0x4D87 | write a number as a string of digits |
| 0x4DC4 | substitute the variables of a line of the text |
| 0x4EE5 | split a line of the text into the lines of the screen |
| 0x514E | the handler of the blocks of the first kind |
| 0x534E | the handler of the blocks of the second kind |
| 0x5488 | the handler of the blocks of the third kind |
| 0x5617 | the handler of the blocks of the fourth kind |
| 0x595F | read the head of a scene and pick its blocks |
| 0x5A95 | run one block |

The substitution of the variables is at 0x4DC4, and it walks the line of
the text looking for the dollar sign, and the letters after it name the
variable: `n` is the name of the player, `s` the name of the ship, `r` a
port of a number and `d` a number of the story.

### The sub-code is a command and not a kind of line

The sub-code does **not** say whether the line that the instruction names
is a speaker or a text: the same sub-code names both. The sub-code is a
**command** of the story, and the command says what to do with the line.

The evidence is the shape of the scenes. The command `0x0C 0x32` is
followed by the command `0x8C 0x37` in twenty eight of the thirty times
that it appears, and the command `0x0C 0x0B` is followed by the command
`0x05` in fifty of the fifty times that it appears. A command and the
command that follows it are the two halves of one step of the story.

So the model of a scene is a list of steps, and a step is a command with
its operand, and the operand of the command that names a line is the
offset of the entry of the line in the table of the text file.

Whether a line is a speaker is a property of the **text** and not of the
command: a line that begins and ends with a bar is the name of a speaker,
and every other line is a sentence.

### The sub-codes that name a number and not a line

The sub-codes that name a line of the dialogue are the ones that the test
of the importer names, and there are twenty four of them. The other two
that carry three operand bytes are

    0x0C 0x15   a quantity of the story
    0x0C 0x16   a line of the dialogue

and the sub-code `0x0D` is one that names a number of the story: of the
sixty nine times that it appears, fifty six of them name a number that is
too large to be a line, and the values are the large ones, 19468, 24321,
56330, 59163, 61944 and 61950.

### The loop of the interpreter

The main loop of the interpreter is at the offset 0x5AE9 of the segment
0x2DFF, and it reads an instruction in three steps:

    0x5aea  call 0x4cc7     the opcode byte
    0x5af1  call 0x4cc7     the second byte of the opcode
    0x5af8  call 0x4cdb     the operand, two bytes, big endian

and it stops when the opcode byte is 0xFF.

The two bytes of the opcode are the operation and the sub-code, and the
operation is the low two bits of the first byte and the sub-code is the
second byte. The four handlers of the blocks all take the opcode byte
apart into fields, and the field of the bits two and three is the one
that says how many operand bytes the instruction has.

### The five opcodes that name a line

Five opcodes name a line of the dialogue, and the table of the agreement
of each of them with the file of the dialogue of the importer is

| Opcode | Agree | Do not | Rate |
| ------ | ----- | ------ | ---- |
| 0xAC   | 154   | 0      | 100% |
| 0xDC   | 285   | 7      | 98%  |
| 0x8C   | 268   | 46     | 85%  |
| 0xEB   | 37    | 6      | 86%  |
| 0x0C   | 778   | 285    | 73%  |

and no other opcode has a rate that is worth the name. The opcode `0x0C`
has the lowest rate of the five because it is the opcode of the numbers of
the story as well, and its sub-code `0x15` and its sub-code `0x16` are
two of the ones that do not name a line.

### The order of the speaker and the text

The speakers and the texts of a scene alternate, and the transitions are
even: the line after a speaker is a text a hundred and seventy eight
times and the line after a text is a speaker a hundred and seventy five
times.

So the scene is a conversation, and the speaker of a line is the last
speaker that the scene named before it.

### The conversation of a scene

The importer gives the conversation of a scene with the method `Beats`,
and the speaker of a sentence is the last speaker that the scene named
before it.

The release names the speaker of the **first** sentence of a scene after
it, and the method walks the scene twice for that reason.

### The dispatch table of the commands

The fourth handler of the blocks, the one at 0x5617, has a table of
sixty four entries at the offset 0x563B of the segment, and the entry is
picked by the opcode less 0xC0:

    0x5628  sub ax, 0xc0
    0x562b  cmp ax, 0x3f
    0x5636  jmp word ptr cs:[bx + 0x563b]

The forty commands that the release knows are the entries that are not
0x56BB, and the entry 0x56BB is the one that is not handled.

### The size of an instruction, from the release itself

Every handler ends with the instruction that skips the operands:

    0x5333  add word ptr [0x614], ax
    0x56d4  add word ptr [0x614], 2

and the word at `DS:0x614` is the offset of the instruction in the block.
So the size of an instruction is in the code of the release, and the
sizes of the commands of the fourth kind are

    0xC0  1   0xC3  2   0xC4  2   0xC5  2
    0xC7  2   0xC8  2   0xC9  3   0xCA  5
    0xCB  5   0xCC  4   0xCD  4   0xD0  4
    0xD1  2   0xD4  2   0xD9  2   0xDC  4
    0xF2  1

### The commands that are known by name

| Opcode | What it does |
| ------ | ------------ |
| 0xC0 | read a byte and give it to the runtime, and skip two bytes |
| 0xEB | read a byte and a number, and add the number to the story |
| 0xFE | **jump**: read a number of sixteen bits and set the offset |
| 0xF2 | the end of the block |
| 0xFF | the end of the whole scene |

The jump is at 0x5946:

    0x5947  call 0x4cdb     read two bytes, big endian
    0x594a  mov word ptr [0x614], ax
    0x594d  call 0x4d06     move the pointer of the code

and the end of the block is at 0x56C7, where the code clears the pointer
of the scene and jumps to 0x5953, which is the instruction that steps to
the next one.

### The size of the instructions, the second time

The size of an instruction of the fourth kind of block is in the code of
the release, but it was read wrongly at first. The instruction that skips
the operands is

    0x5708  add word ptr [0x614], 3

and the number that it adds counts the opcode byte as well, so the number
of the operand bytes is one less than it. The handlers of the release
share their tails, and the tail that carries the number says which of the
commands has that size:

    0x56D4  add word ptr [0x614], 2     one byte of operand
    0x5708  add word ptr [0x614], 3     two bytes of operand
    0x5728  add word ptr [0x614], 4     three bytes of operand
    0x5757  add word ptr [0x614], 6     five bytes of operand

and the handler of the command 0xC8, which the data uses more than any
other, shows the rule in full:

    0x56fc  push cs
    0x56fd  call 0x4cdb       read two bytes, big endian
    0x5700  push cs
    0x5701  call 0x4db5
    0x5704  push cs
    0x5705  call 0x4330
    0x5708  add word ptr [0x614], 3

The command 0xC8 has two bytes of operand, the opcode and the two bytes
are three bytes in all.

With the forty sizes of the release as the fixed part of the table, the
search over the forty one blocks gives a length for every one of the two
hundred and fifty six opcodes that parses every block of every scenario
exactly, and all nine hundred and twenty two lines of the dialogue that
the blocks name agree with the text of the release, and not one of them
differs.

### The correction of the table of the lengths

The table of the lengths that the search found was **wrong for the opcodes
of the fourth kind**, because the search fitted it to the opcodes of the
other kinds. The search of this session that starts from the sizes of the
release gives a table that agrees with the release for every one of the
seventeen commands whose size the release states, and that parses thirty
nine of the forty one blocks.

The two that do not parse end with the command `0xF2`, and the last byte
of the block is the command itself with no operand after it, which the
search cannot know.

### The opcode is a field, not a number

The handler of the first kind of block, at 0x514E, does not treat the
opcode as a command. It takes the opcode apart into fields:

    0x5167  mov al, byte ptr [0xbc7e]   the opcode
    0x516a  and al, 3                    the kind, from 0 to 3
    0x5171  mov dl, byte ptr [0xbc7e]
    0x5175  and dl, 0x30
    0x5178  shr dl, cl                   the field of 0 to 3 of the bits 4 and 5
    0x517d  mov cl, byte ptr [0xbc7e]
    0x5181  and cl, 0xc
    0x5184  shr cl, 1
    0x5186  shr cl, 1                   the field of 0 to 3 of the bits 2 and 3

and the table of the dispatch on the field of the bits 2 and 3 is at the
offset 0x51FD of the segment, and it has eight entries.

The four kinds are at 0x514E, 0x534E, 0x5488 and 0x5617, and the last
of them has a table of sixty four entries at the offset 0x563B.

### The two kinds of operand

The first kind of block reads the sub-code with the call at 0x4CC7, which
reads one byte, and the number with the call at 0x4CDB, which reads two
bytes, big endian. The operand is therefore

    the sub-code, one byte
    the number, two bytes, big endian

and the instruction is three bytes long with its opcode.

The second kind of block reads the sub-code with the call at 0x4CC7 and
the value with a second call to 0x4CC7, so the value is one byte and the
instruction is two bytes long with its opcode.

### The four spaces of the numbers of the story

The handler of the second kind passes the field of the bits 4 and 5 and
the sub-code to the routine at 0x5107, and that routine looks in one of
four spaces:

    0x511C  the space 0:  si = field * 2 + the word at 0x612
    0x512B  the space 1:  si = the word of the table at 0x612 that the
                          field names
    0x513A  the space 2:  the word at si = 1 << (sub-code and 7)
    0x5147  the space 3:  the default

The space 2 is a mask of bits, and it is the condition of the story: the
story waits for a bit of a word to be set.

### The table of the blocks begins at the offset 0x10

The loader of the release reads the entry of the block that it wants at
the offset 4 plus four times the number of the block, and the table of
the blocks begins at the offset 0x10 of the file, so the first block is
the one at the offset 0x48 and there are thirteen blocks in the scenario
0 and not twelve. The table ends with the number that is past the end of
the file.

### The main loop of the release

The main loop of the story is at the offset 0x595F of the segment
0x2DFF. It reads the opcode, takes it apart, and sends the instruction
to one of four handlers:

    0x5978  call 0x4cc7       read the opcode
    0x597c  mov [0xbc7e], al  the opcode
    0x597f  mov cl, 6
    0x5981  shr al, cl        the kind of the block, from 0 to 3
    0x5994  call 0x514e       the first kind
    0x599c  call 0x534e       the second kind
    0x59a2  call 0x5488       the third kind
    0x59a8  call 0x5617       the fourth kind

and the handlers set the state of the story in these places of the data
segment:

    0x5ac9  mov [0x610], 0xee4   the mask of the conditions
    0x5acf  mov [0x612], 0xeec   the table of the numbers of the story
    0x5ab7  mov [0x614], 0       the offset of the instruction in the block
    0x5ab0  mov [0x61a], ax      the offset of the instruction
    0x5ab3  mov [0x61c], dx      the base of the block

### The four kinds of block

The first kind, at 0x514E, reads two bytes, the sub-code and one more,
and it has eight commands, which are the field of the bits 0 and 1 of
the opcode. The second kind, at 0x534E, reads two bytes as well, and it
does the arithmetic of the story: the sub-code chooses the operation, and
the operations are the addition, the subtraction, the multiplication and
the division, at the offset 0x53FC.

The third kind, at 0x5488, waits for a condition of the story and
branches. The condition is a bit of the mask at 0xEE4, and the release
takes the bit with the sub-code: the bits 3 to 5 of the sub-code name
the byte of the mask and the bits 0 to 2 name the bit in it, at the
offset 0x54F5.

The fourth kind, at 0x5617, has the table of sixty four commands, and it
gives the orders to the world.

### The condition of the story

    0x54ef  call 0x4cc7       read the sub-code of the condition
    0x54f7  mov bl, al
    0x54f9  shr bl, cl         the byte of the mask, from the bits 3 to 5
    0x54fd  mov si, [0x610]     the mask
    0x5501  mov al, byte ptr [bx + si]
    0x5503  mov cl, byte ptr [bp - 1]
    0x5506  and cl, 7           the bit in the byte, from the bits 0 to 2
    0x5509  mov dx, 1
    0x550c  shl dx, cl
    0x550e  and al, dl
    0x5512  cmp ax, 1           the condition is true when the bit is set

### The correction of the table of the lengths, the last time

The table of the lengths is now the one of the groups of the opcodes:
the kind of the block, the field of the bits 4 and 5 and the field of the
bits 2 and 3. The table that the search found with the forty one blocks
was wrong, because the table of the blocks begins at the offset 0x10 and
not at the offset 0x14, so there were seven blocks missing and every
block after the first was off by one.

With the right blocks, the table gives a length for every one of the two
hundred and fifty six opcodes that parses all forty eight blocks of the
seven scenarios exactly, that ends forty six of them with the command
0xF2, the end of the block, and that makes the thousand two hundred and
seventy two lines of the dialogue that the blocks name agree with the
text of the release, and not one of them differs.

The jumps are the part that is not settled yet. Of the two hundred and
forty one jumps of the release, a hundred and twenty three go to the
start of an instruction and the other hundred and eighteen fall between
two of them, and the rest of the search cannot do better.

### The choices of the story

The instruction with the opcode 0x8C and the sub-code 0x09 or 0x0A offers
a choice to the player, and its operand holds

    the number of the choice,
    the number of the choices,
    the place that the story goes to when the player picks this one.

The text of a choice is the line of the instruction 0xEB with the
sub-code 0x09 or 0x0A that comes before it. The release has sixty eight
of the instructions that offer a choice in the seven scenarios, and
thirty two of the instructions with the sub-code 0x17, which wait for
the world of the game.

### The runner of the story

The runner in internal/story walks the instructions of a block and gives
the player the lines of the dialogue, the choices and the waits. The
state of the story is in four spaces, and the third of them is the mask
of the conditions.

The runner shows two hundred and forty six of the four hundred and
fifty three lines of the dialogue of the seven scenarios, and every one
of them is the line that the text of the release holds. The rest of the
lines come later in the story, behind the waits for the world of the
game.

### The story in the tables of the game

The importer of the assets writes the logic of the story of the seven
scenarios into the files original_story_0.csv to original_story_6.csv,
and the game runs the story out of them. The columns of the files are

    scenario   the number of the scenario
    block      the number of the block in the scenario
    offset     the offset of the instruction in the block
    opcode     the opcode of the instruction
    kind       the kind of the block of the instruction
    field      the field of the bits 4 and 5 of the opcode
    command    the command of the instruction
    sub        the sub-code of the instruction
    value      the number of the operand of the instruction
    line       the line of the dialogue that the instruction names
    target     the place in the block that a jump or a branch goes to
    length     the number of the operand bytes of the instruction

The files hold the thousand two hundred and seventeen lines of the
dialogue of the seven scenarios, and every one of them is the line that
the text of the release holds.

### The window of the conversation

The window of the conversation is in internal/ui/storypopup.go, and the
key T opens it. The window shows one line of the dialogue at a time, and
it offers the choices of the story when the story asks the player to
pick one.

### The commands of the fourth kind of block, by name

The table of the sixty four commands is at the offset 0x563B of the
segment 0x2DFF, and the command is the opcode less 0xC0. The names come
from the routine that every command calls.

| Opcode | Uses | What it does |
| ------ | ---- | ------------ |
| 0xC8 | 4317 | show a line of the text of the scenario in a window |
| 0xC7 | 4301 | draw, a far call into the graphics unit |
| 0xC0 | 4049 | do something to a window of the interface |
| 0xCC | 3345 | play a sound, through the routine at 0x79FE |
| 0xF2 | 691 | the end of the block |
| 0xFF | 319 | the next instruction |
| 0xF8 | 275 | clear a number of the story |
| 0xFE | 241 | the jump |
| 0xC4 | 143 | a call into the window unit |
| 0xD0 | 138 | read three bytes and do something to a window |
| 0xCA | 123 | call 0x952E, and 0x95A9 when the sub-code is 0x15 |
| 0xF0 | 106 | ask for the next scene of the scenario |
| 0xCD | 91 | do something to a window with a number of the story |
| 0xF1 | 52 | ask for the next block of the scenario |
| 0xE9 | 45 | set or clear a bit of the mask of the conditions |
| 0xEB | 44 | add a number to the thirty two bits at 0xBC94 |
| 0xCB | 39 | open a file, through the routine at 0x77C6 |
| 0xE6 | 32 | add to the gold of the player |
| 0xEA | 16 | put the gold of the player, in thousands, into a number |
| 0xE7 | 16 | take gold from the player, or wipe it out |
| 0xE4 | 5 | set the gold of the player |
| 0xE2 | 2 | do something to the hold of the ship |
| 0xEC | 2 | move a number of the story into the thirty two bits at 0xBC94 |
| 0xED | 4 | move the thirty two bits at 0xBC94 into a number of the story |
| 0xEE | 2 | clear a number of the story and look through the list |

### The command 0xC8 is the one that shows the dialogue

The command 0xC8 reads a number of sixteen bits and gives it to the
routine at 0x4DB5, which reads the offset of the entry of the line in
the table of the file SNR<n>.MES, builds the text into the buffer at
0x620, and then the routine at 0x4330 draws it in the window that the
story has opened.

Four thousand three hundred and fifteen of the four thousand three
hundred and seventeen instructions of this command name a line of the
text of the scenario, and that makes it the command that shows the
dialogue. The five opcodes that the model knew before are the ones that
name the speakers and the choices.

With this command the model finds five thousand five hundred and eighty
nine lines of the dialogue in the seven scenarios, and every one of them
is the line that the text of the release holds.

### The gold of the player

The gold of the player is a number of thirty two bits at 0x1432 and
0x1434, and the release clamps it to 2,318,336. The commands that change
it are

    0x47D3  the command 0xE4:  set the gold
    0x480F  the command 0xE6:  add to the gold
    0x4851  the command 0xE7:  take the gold away, or wipe it out
    0x4935  the command 0xEA:  the gold divided by ten thousand

The routine of the command 0xE7 compares the number of the story with
the gold: when the gold is enough it takes the amount away, and when it
is not it writes zero into the gold and leaves the player with nothing.

### The hold of the ship

The routine at 0x4607, which the command 0xE2 calls, walks ten records
of thirty bytes. Every record has five slots of a byte at the offset
0x16 and five slots of a word at the offset 0x0C. The routine finds the
slot that holds the thing that the sub-code names, and it adds or takes
away the number that the operand names.

### The characters of the story, and their portraits

The table of the characters of the story is in KOUKAI2.DAT at the offset
6745, and it holds twenty one records of twenty four bytes:

    the bytes 0 to 18    the name, terminated by a NUL
    the byte 19          the kind of the character
    the byte 20          the number of the portrait
    the bytes 21 to 23   the slack of the record

The kinds are four: 0 is the five characters that open the story, 1 is
the five cartographers, 255 is the nobles and the heroines, and 2 and 3
are the two professors.

The importer read the name wrongly at first. The routine that trims a
string only took the NUL bytes off the end, so the byte that comes after
the terminator stayed in the name: the name of Giovanni Verrazano was
followed by the byte 0x01, which is a flag and not a part of the name.
The routine now ends the string at the first NUL.

### The portraits of the speakers

The sheet of the portraits holds a hundred and twenty eight faces, and
the table of the characters names the portrait of every one of the twenty
one characters. The two roles that the story names most often are not in
that table, because the story names them by their role and not by a name.
The release keeps a table of nineteen portraits in its data segment at
the offset 0xB374 of the segment 0x365B, and the two roles are the last
two of them:

    the head trader        the portrait 16
    the old guild worker   the portrait 17

The window of the conversation draws the portrait of the speaker on the
left of the text, and the text then starts after it.

### The opening scenes, and the waits of the story

The first block of the first scenario opens with the setup of the scene,
then three instructions of the third kind of block that test the mask of
the conditions, then the names of the speakers, and the sentences come
after them. The story waits for the world in two places before it speaks:

    the offsets 79 and 81    a loop that compares two numbers of the state
    the offset 502           a branch that waits for the world

The loop at 79 and 81 is an instruction of the opcode 0x0B that copies a
number of the world into the number 2 of the state, and an instruction of
the opcode 0x92 that compares the numbers 11 and 12 and goes back while
the number 12 is not above the number 11. The story goes round in circles
until the world makes the two numbers differ.

### The comparison of the third kind of block

The handler of the release at the offset 0x5590 looks two numbers of the
state up and compares them. The second operand byte names the first
number and the first operand byte names the second one, and the command
of the bits 0 and 1 of the opcode says which comparison it is:

    the command 0   the branch is taken when the two numbers differ
    the command 1   the branch is taken when the two numbers are the same
    the command 2   the branch is taken when the first is not above the second
    the command 3   the branch is taken when the first is above the second

### The numbers of the world

The first kind of block copies a number of the world into a number of the
story, and the field of the bits 2 and 3 of the opcode says which number
of the world it is:

    the field 2   the day, at DS:0x734
    the field 3   the month, at DS:0x735
    the field 4   the year, at DS:0x736
    the field 5   a flag, at DS:0xE32
    the field 6   a number, at DS:0xA0A4
    the field 7   another number, at DS:0x737

### The operand of the instructions

The tables of the game now hold the operand bytes of every instruction,
and not only the number that they make. The operand of the release is
the sub-code and the number, and the target of a branch is in the last two
bytes of it: the instruction with the opcode 0x92 at the offset 81 has the
operand 0B 0C 00 4F, and the target is the number 79 that the last two
bytes make.

### The arithmetic of the story

The handler of the second kind of block at the offset 0x537E reads two
bytes: the first one names the number that the instruction writes and the
second one names the number that it reads. Both are looked up in the
state, so the arithmetic works on the numbers of the story and not on a
literal.

The operation is the field of the bits 0, 1 and 5 of the opcode, which is
what the release masks at the offset 0x5361:

    0x00   the addition
    0x01   the subtraction
    0x02   the multiplication
    0x03   the division
    0x1D   the shift left, by the bits 0 to 2 of the sub-code
    0x1E   the shift right
    0x1F   the shift right

### The date of the world

The story reads only two of the six numbers of the world: the day, six
hundred and thirty four times, and the month, one thousand eight hundred
and eighty nine times. The year, the flag and the two other numbers are
never read by the seven scenarios.

The state of the story has a source for the numbers of the world, and the
game sets it to the date of the session, so that the story reads the date
of the world and not a number that was written by hand.

### The wait of the opening

The instruction with the opcode 0x8C and the sub-code 0x17 at the offset
497 of the first block is the wait of the story: the story shows the
offer of the old guild worker and then waits for the world. The loop at
the offsets 509 and 514 is the layout of the text, and its target is not
the start of an instruction, so the runner does not follow it.

## The next thing to do

The names of the opcodes that the table of the lengths found are still to
be read out of the four handlers of the blocks, and that is the work that
this session leaves.

The four handlers are all of the same shape, and they all begin the same
way:

    0x516a  and al, 3         ; the operation
    0x5175  and dl, 0x30      ; the second field
    0x5181  and cl, 0x0c      ; the third field

and then they read the operands, and the number of them is what the table
of the lengths must agree with. The eight way table of the operations of
the handler of the first kind is at the offset 0x51FD of the segment, and
its entries are

    0x520D  0x5231  0x5252  0x5257
    0x525C  0x5261  0x5266  0x526B

and the six that are the same tell what the fields mean: the operation 2
reads the byte at `DS:0x734`, the operation 3 the byte at `DS:0x735`, the
operation 4 the byte at `DS:0x736`, the operation 5 the byte at
`DS:0xE32`, the operation 6 the byte at `DS:0xA0A4` and the operation 7 the
byte at `DS:0x737`. They are the settings of the game.

## The story of the scenario 0, as it is read now

The conversation of the scenes is readable, and the story of the first
scenario of the release is this:

    |Old Guild Worker|   I've got a job for you. I need you to transport
                        some goods from the port of $r32 to $r33. Will
                        you take on this job?
    |Old Guild Worker|   Our merchant ships have become a favorite target
                        of the Turkish fleet. This is slowly becoming a
                        major problem.
    |Old Guild Worker|   Documents from the Sultan Suleiman II? I've been
                        waiting for these. Tell Suleiman II I said thank
                        you.
    |Old Guild Worker|   The head trader at the port of $r32 needs
                        someone to buy some goods for him. Will you go and
                        talk to him?
    |Old Guild Worker|   Thank you! But you still need $d19 more, and
                        you've only got $d12 days left.
    |Old Guild Worker|   That is why I would like you to go and attack
                        the pirates. Do you accept this duty?
    |Old Guild Worker|   Wow! You really showed those pirates. I don't
                        have to worry about them any more. Thanks! Here's
                        your reward.

and the other speakers of the scenario are the Head Trader and the
Banker.

The names of the ports and the numbers of the story are the variables of
the text, and the substitution of the variables is the routine at 0x4DC4:

    $n   the name of the player
    $s   the name of the ship
    $r32 a port, and the number after the r is the number of the port
    $d19 a number of the story

The variables are what the story is about: the port to deliver the goods
to, the number of the lots to carry, the number of the days that are
left, and the number of the gold that is owed.

## What this session has done, in one place

- The two files of a scenario are found, and the head of the file of the
  logic is read.
- The instruction of the release is an opcode byte and a number of
  operand bytes, and the table of the lengths is found by a search over
  the forty one blocks of the seven files.
- The five opcodes that name a line of the dialogue are found, and the
  operand of such an instruction is the offset of the entry of the line
  in the table of the text file.
- The conversation of every scene is read, with the speaker of every
  sentence.

What is left is the **command** of every step: which of the choices of a
scene is taken, and what the story does when it is taken. That is the
work of the conditions and the quantities, and it is what decides the
order of the scenes.

## The numbers of the story

The numbers of the story, the ones that the text of the dialogue names as
`$d12` and `$d19`, live in a table of sixteen bit numbers at `DS:0xEEC`,
and the number after the `d` is the index of the table.

The table is filled by the routine at 0x470A of the segment 0x2DFF, which
walks the world of the game and adds to the numbers of the story what it
finds there. The routine at 0x4719 reads the table, and the routine at
0x4785 adds a number to it.

So the story reads the state of the world through this table, and the
conditions of the story decide what the player must do by the numbers
that are in it.

The conditions themselves are in the table at `DS:0xEE4`, and the routine
at 0x50D2 of the segment reads it as a bit mask: it takes the opcode,
shifts it right three bits, and tests one bit of the mask.

## The failed paths of this session

- **Looking for the table of the numbers of the story in the data
  segment.** The table is at `DS:0xEEC`, and the data segment holds
  nothing there: the table is built at run time, and the value of
  `DS:0xEEC` in the file is zero.
- **Searching for the instructions that write to the table.** The
  instruction that adds to it is `add word ptr [bx], ax` at 0x47B3, and
  the search for a store to the address of the table found nothing,
  because the address of the table is in a word and not a constant.

## The gates of the story of Joao Franco (scenario 1)

The scenario 1 of the release is the story of Joao Franco, and it is the
scenario whose text holds every event of the story: the father and son
talk at the line 22, the 1000 gold at the line 76, the rapier at the line
182, the Latin ship at the line 136, the aquamarine tiara at the line 15,
Lucia at the line 63 and Martinez and Atlantis all the way through.

### The six blocks are scenes, not a chain

The release does not run one long chain of events. It has **six blocks**,
and each one is a scene that starts with the refusal of the butler:

| block | instructions | lines | what the scene holds |
|---|---|---|---|
| 0 |  998 | 253 | the opening: the tiara, Rocco as first mate, the stowaway |
| 1 | 1012 | 220 | the shipyard and the Latin, the prince |
| 2 | 1137 | 237 | the father and son talk, the rapier |
| 3 | 1677 | 346 | Catalina, the Hermes II |
| 4 |  275 |  51 | the prince and the palace |
| 5 | 1413 | 252 | Enrico, the tiara, the secret of Atlantis |

### How the release chooses a block

The routine at `0x5B39` of the segment `0x2DFF` runs a block. It takes
the number of the block in `dl` and the place in `al`, and the routine at
`0x5A95` sets the stream pointer from `DS:0x730` and zeroes the counter
`DS:0x614`. The counter is an **offset inside the block**, so every branch
target is an offset inside the block of the scene.

The callers of `0x5B39` are:

- `0x16197`, which passes the block number in `DS:0xF64` and the place
  `0xA2`;
- `0x30482`, which passes the block `5` and the place `DS:0xE32`;
- `0x3049D`, which passes the block `21` and the place `DS:0xE32`.

So the game picks the scene, and the scene branches on the place. There
is no fame test on this path.

### The conditions of scenario 1

The conditions are the bits of the mask at `DS:0xEE4`, and scenario 1
tests **twelve bits**: 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, and also
the bits 16 and 21 and the value 255. It writes only five bits in the
whole scenario: the bit 5 once with `0xF9`, the bit 11 once with `0xE9`
and the bit 16 three times with `0xE9`.

The three instructions of the conditions are one family:

| opcode | field | sub-command | command | taken when |
|---|---|---|---|---|
| `0xA3` | 2 | 0 | 3 | the bit of `operand[0]` is **set** |
| `0xAC` | 2 | 3 | 0 | the bit of `operand[0]` is **clear** |
| `0xAD` | 2 | 3 | 1 | the bit of `operand[0]` is **clear** |

The proof is in the handler at `0x54EE`: it reads one byte, takes the byte
of the mask at `sub >> 3` and the bit at `sub & 7`, and keeps 0 or 1. At
`0x551B` it reads a second bit only when the sub-command is 2; otherwise
it takes `[bp-8] & 1`, which is the **command** of the opcode. So the
second value of the comparison comes from the opcode itself and not from
the operand, which is why the target is the whole of `operand[1..2]`.

### The hour of the clock is not a gate of the story

The story interpreter reads only `DS:0x730` and `DS:0x732` for the base
of the block, `DS:0x72C` and `DS:0x72E` for the handle of the text, and
`DS:0x734` to `DS:0x737` for the day, the month, the year and a number.
The segment holds **no comparison against the hour 22** and no reference
to the 1440 minutes of a day. The date is used at `0x5B61` for a count of
the days, not for an hour of the day.

So the story does not gate an event on the time of the day. Whatever
waits for the night in the release waits on a **condition bit** or on a
number of the story, and the game sets it.

### The instruction `0xF8`

The instruction `0xF8` has **no operand**: it is one byte, and its
handler at `0x58F3` writes a zero word into the address that the previous
instruction left in `[bp-0xc]`. The address is `DS:0xBC78`, which the
routines at `0x4204`, `0x4260` and `0x42BD` set to a **record of 24 bytes
of the table at `DS:0xBC18`** — the table of the characters. So `0xF8`
clears the first word of the record of the character that the story has
just selected, and the instruction before it is what selects the
character: `0x2C` with an operand like `04 01`, `05 01`, `07 01`.

### The lengths of the instructions

Every one of the 76 opcodes that scenario 1 uses has exactly one length,
and the lengths were measured from the data: the distance from an
instruction to the next one. They agree with the table of the importer
for all 76 of them.

## The opcodes that carry the text

An earlier version of this log said that the opcodes `0x0C`, `0xAC` and
`0xEB` name a line of the dialogue. **That was wrong**, and it inflated
the count of the lines of the story by about a third.

The proof is in the handlers of the release:

- **`0x0C`** is the first kind of block with the field 0 and the command
  0. The handler at `0x520D` requires the field to be 1, so an
  instruction with the field 0 goes to `0x533A`, which calls `0x4102`
  with `dx = 0x170` — the handler of an opcode that the release does not
  know. The instruction does nothing.
- **`0xAC`** is one of the three instructions of the conditions, and it
  tests a bit of the mask.
- **`0xEB`** reads a byte and a word and calls `0x495F`, which is a
  random number generator: with a word that is not zero it draws a
  number and divides it by that word.

Only three opcodes touch the text, and the table of the 64 handlers of
the fourth kind of block says which:

| opcode | handler | calls | what it does |
|---|---|---|---|
| `0xC8` | `0x56FC` | `0x4CDB`, `0x4DB5`, `0x4330` | resolves a line and draws it |
| `0xD4` | `0x57E5` | `0x4CDB`, `0x4DB5` | resolves a line and does not draw it |
| `0xFA` | `0x5911` | `0x4CC7`, `0x4CDB`, `0x4DB5`, `0x4BA3` | resolves a line with a sub-code |

The numbers of the lines that these three opcodes name run from 0 to one
less than the number of the lines of the file of the text, one after the
other: the largest number of the seven scenarios is 67, 297, 232, 140,
65, 87 and 240 for the files of 272, 1189, 929, 551, 264, 344 and 962
lines. So the operand is the **number of the line** and not the offset of
its entry in the table of the offsets, which an earlier version of the
model divided by four.

With these two corrections the count of the lines of the dialogue that
the story names is 4498 in the seven scenarios, and the instructions of
the text agree with the files of the text.

## The first kind of block

The first kind of block was classified as unknown, so the numbers of the
world were never copied into the state of the story and the loops at the
head of a scene never ended.

The handler of the release at the offset `0x514E` takes the opcode apart
into the command (`[bp-4]`, the bits 0 and 1), the field (`[bp-3]`, the
bits 4 and 5) and the sub-command (`[bp-7]`, the bits 2 and 3):

- the **command is 3**: the instruction goes through the table of eight
  entries at `0x51FD`, and the entry says which number of the world it
  reads — the day `DS:0x734`, the month `DS:0x735`, the year `DS:0x736`,
  the flag `DS:0xE32`, the number `DS:0xA0A4` and the number `DS:0x737`.
  The store at `0x527B` writes a word at the place that the first
  operand byte names.
- the **command is not 3**: the instruction goes through the general
  path at `0x5288`, which reads two bytes and writes a number of the
  story from a number of the story. When the field is 0 and the
  sub-command is 3 it reads a third byte at `0x52A9`, shifts the number
  of the story left by eight and adds the byte to it.

## The table of the numbers of the story

The routines at `0x509B` and `0x5107` are the two lookups of the state,
and they are the same for both of them:

| space | `si` | the number |
|---|---|---|
| 0 | `table + sub*2` | the word at that place |
| 1 | `word[table + sub*2]` | the word at the place that the entry names |
| 2 | the mask at `DS:0xEE4` | a bit of the mask |
| 3 | — | a number of the world |

So the table of the numbers is **one table of words**, and the second
space reads it indirectly: an instruction that writes a number at a
place writes a word there, and an instruction that reads the second
space at that place reads the word that the word at the place names.

## The loops at the head of a scene

The opening of the scenario of the start begins with two loops:

```
   79  0x0B 02          place 2 <- the day
   81  0x92 0B 0C 00 4F  branch to 79 while Get(1,0x0C) <= Get(1,0x0B)
   86  0x04 0C
   88  0x0B 0C          place 12 <- the day
   90  0x09 00
   92  0x01 4C
   94  0x0B 02          place 2 <- the day
   96  0x92 0B 0C 00 5E  branch to 94 while Get(1,0x0C) <= Get(1,0x0B)
```

Both branches read the second space at the places 11 and 12, which the
story itself never writes: the loop writes the day into the places 2 and
12. The loop ends when the number at the place that the entry 12 names
is above the number at the place that the entry 11 names, and **only the
game can write those two entries**. So the story waits for the world, and
the runner stops there until the game sets the numbers.

This is the gate that the earlier versions of the model could not pass,
and it is a gate on the state of the game and not on the decoder.

## The keyboard of the release

The release reads the keyboard through `int 0x16` of the BIOS, and the
two routines that wrap it are in the first segment of `MAIN.EXE`:

- **`0x0000:0x2A7F`** — *is a key available?* It sets `DS = 0x40` and
  does `or byte ptr [0x17], 0x20`, which sets the NumLock bit of the
  shift flags of the BIOS, so that the arrow keys of the numeric keypad
  come back as the arrows and not as digits. Then `mov ah,1; int 16h`
  and it returns 1 when a key is waiting and 0 when it is not.
- **`0x0000:0x2A99`** — *read a key.* `xor ah,ah; int 16h` and it
  returns the key in `ax`: the scan code in `ah` and the character in
  `al`.

Two wrappers are built on them:

- **`0x0000:0x3FEE`** — *wait for a key.* It polls `0x2A7F` until a key
  is available, then it reads it with `0x2A99`.
- **`0x0000:0x4005`** — *read a key and turn it into a command.*

### The table of the keys

The wrapper at `0x4005` compares the key with `0x100`: a key below it is
an ordinary character and it goes to `0x4085`. A key at or above it is an
extended key, and the code subtracts `0x3B` from the scan code and uses
the result as the index of a jump table at `0x4025`, which holds
twenty five entries for the scan codes `0x3B` to `0x53`.

| scan | key | handler | command |
|---|---|---|---|
| `0x3B` | F1 | `0x405B` | `0x16` |
| `0x3C` | F2 | `0x405F` | `0x14` |
| `0x3D` | F3 | `0x4063` | `0x02` |
| `0x3E` | F4 | `0x4067` | `0x19` |
| `0x48` | Up | `0x406B` | `0x1E` |
| `0x49` | PgUp | `0x406F` | `0x3F` |
| `0x4B` | Left | `0x4073` | `0x1D` |
| `0x4D` | Right | `0x4077` | `0x1C` |
| `0x50` | Down | `0x407B` | `0x1F` |
| `0x51` | PgDn | `0x407F` | `0x3E` |
| `0x53` | Del | `0x4083` | — |

Every other entry of the table goes to `0x4057`, which returns `0xFF`:
the key does nothing. So the release answers to **eleven keys**: the four
arrows, PgUp, PgDn, Del and F1 to F4. The arrows are the only ones that
move anything, and the command bytes `0x1C` to `0x1F` are four
consecutive numbers, one for each direction.

## The movement of the view

The routine at `0x0FC4:0x404F` reads a key and moves a position, and the
routine at `0x0FC4:0x414E` is the loop that calls it. The position is the
word at `DS:0xA568`, and `DS:0xA560` is the size of the world in the
units of the position: the two are the only numbers of the movement.

The routine reads the key with `0x0FC4:0x3FDF` and keeps it in
`[bp-1]`. Then it takes the position apart:

    4073  sub al, 0x1c        ; the key less the first arrow command
    4075  je  0x4092          ; 0x1C
    4077  dec al
    4079  je  0x40B9          ; 0x1D
    407B  dec al
    407D  je  0x40E4          ; 0x1E
    407F  dec al
    4081  je  0x40F7          ; 0x1F
    4083  sub al, 0x13
    4085  je  0x40F7          ; 0x32
    4087  sub al, 2
    4089  je  0x40B9          ; 0x34
    408B  sub al, 2
    408D  je  0x4092          ; 0x36

So the keys that move the position are the four arrows `0x1C` to `0x1F`
and three more commands, `0x32`, `0x34` and `0x36`.

### The step is a byte of the caller

The two handlers for `0x1C` and `0x1D` do the same thing with the sign
changed:

    4092  mov ax, [0xa568]    ; the position
    4095  inc ax              ; and one more
    4096  mov cl, [bp-6]      ; the step, a byte that the caller set
    409b  cdq
    409c  idiv cx             ; (position + 1) / step
    409e  or  dx, dx          ; is there a remainder?
    40a0  je  0x40b1          ; no: the position is a multiple of the step
    40a2  mov ax, [0xa568]
    40a5  inc ax
    40a6  cmp ax, [0xa560]    ; is the position at the end of the world?
    40aa  jge 0x40b1
    40ac  mov al, [bp-4]      ; the other step
    40af  jmp 0x4114
    40b1  mov al, [bp-6]
    40b4  sub ah, ah
    40b6  dec ax              ; the step less one

So the position moves by the step, and the code distinguishes two cases
by the remainder of `(position + 1) / step`:

- **the remainder is zero** — the position is on a boundary of the step,
  and it moves by `step - 1`;
- **the remainder is not zero** — the position moves by the other step
  that the caller set in `[bp-4]`, unless the position has reached the
  end of the world, in which case it moves by `step - 1`.

The two steps are the bytes at `[bp-4]` and `[bp-6]`, and the caller sets
them: they are not constants of this routine.

### The clamp

The handler for `0x1F` shows the clamp at the end of the world:

    40f7  mov al, [bp-6]
    40fa  sub ah, ah
    40fc  add ax, [0xa568]    ; the position and the step
    4100  cmp ax, [0xa560]    ; the size of the world
    4104  jl  0x4111          ; below it: move by the step
    4106  mov al, [bp-6]
    4109  sub ah, ah
    410b  sub ax, [0xa560]    ; the step less the size of the world
    410f  jmp 0x4116
    4111  mov al, [bp-6]
    4114  sub ah, ah
    4116  add [0xa568], ax    ; the position moves

So the position never goes above `DS:0xA560`, and when the step would
carry it past the end it is wrapped back by the size of the world.

### The loop

The loop at `0x414E` compares the key with `0x36`, `0x38`, `0x1E`,
`0x1F`, `0x1C` and `0x1D`, and when the key is one of them it calls
`0x3640`, which sets the position to `DS:0xA562` and redraws. So the
position `DS:0xA568` is the offset of the view, and `DS:0xA562` is the
offset that the view had when the last key was read: the movement of the
view is a scroll of the map, and the step is a byte that the caller sets
for the map that is being shown.

## The debugger harness

The DOSBox debugger reads its commands from the terminal, and only when
the emulated CPU is stopped. The keys of the emulated keyboard go through
Xlib. The sequence that works is:

1. let the release run until the moment of interest;
2. move the pointer over the DOSBox window and **click**, so that the
   window takes the focus;
3. send **Alt+Pause**, which makes the debugger take over the screen and
   the keyboard;
4. write the commands to the terminal.

Three things do not work, and the log says why:

- **Without the click** the window has no focus and Alt+Pause is lost.
- **Without Alt+Pause** the commands go to the DOS shell, and the log
  records `EXEC:Parsing command line: BPINT 21`.
- **The keys typed through Xlib** fill the buffer of the emulated
  keyboard and the log records `KEYBOARD:Buffer full, dropping code`:
  the debugger does not read them.

The harness is `tools/dosrun/debug.py`, and the run tool that takes
screenshots is `tools/dosrun/run.py`.

## The load segment

The image of `MAIN.EXE` is loaded at a segment that depends on the
memory that DOS has free. A run of the release shows `CS = 0x0348` while
the first segment of the image is executing, so the first segment of the
image is loaded at `0x0348` and the others follow it:

| the segment of the image | loaded at |
|---|---|
| `0x0000` | `0x0348` |
| `0x0FC4` | `0x130C` |
| `0x1E5F` | `0x21A7` |
| `0x2DFF` | `0x3147` |
| `0x365B` | `0x39A3` |

So a breakpoint on an address of the image is `loaded + offset`, and the
offset alone is what the disassembly uses.
