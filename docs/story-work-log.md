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

## The steps, and where they stand

| # | The step | The state |
| - | -------- | -------- |
| 1 | Find the routine that reads `EVENT*.DAT` | in hand |
| 2 | Read the language of the scenes | pending |
| 3 | Model a scene in the importer | pending |
| 4 | Give the player a goal | pending |
| 5 | Show a conversation | pending |
| 6 | Use the people of the release | pending |
