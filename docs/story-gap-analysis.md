# What is missing for the story and the gameplay

This is the state of the story and of the gameplay of this project, written
down so that a session that ends without a warning leaves a record of it.

The short answer: **the simulation is complete and the story now runs.**
The game can be played as a trading and sailing simulation, and the
story of the original game plays in it as well, with the lines of the
dialogue, the choices and the waits for the world of the game.

What is left of the story is the glue: the orders that the story gives
to the world, the objectives that the player is given, and the fame that
unlocks the chapters.

## What is there

The simulation is finished and well tested. The world ticks the clock,
the weather, the wind and the currents, the fleets sail and the AI trades,
the economy of the ports moves, the pirates attack, the crew mutinies,
the reputation decays and the fame spreads. The map of the world is the
genuine coastline of the release, and the ports are the ports of the
release.

The interface is complete as well: the town, the exchange, the shipyard,
the tavern, the governor, the church, the inn and the sail, with the
facilities, the supplies, the investments and the bank of the original
game.

## What is missing, and why

### 1. There is no story system

The whole of `internal/event` is the *sea* event system: the storm, the
sickness, the mutiny, the pirate and the discovery that a fleet meets on
its way. The twenty events of `assets/config/events.csv` are the events
of the original game, and every one of them is a hazard of the sea.

There is no quest, no objective, no chapter and no scene anywhere in the
code. The search for those words finds nothing but the name of an
interface of the AI.

### 2. The dialogues of the original game are imported and never read

The importer has recovered the whole of the text of the seven scenarios of
the release:

| Scenario | Lines |
| -------- | ----- |
| 0        | 272   |
| 1        | 1242  |
| 2        | 932   |
| 3        | 561   |
| 4        | 266   |
| 5        | 346   |
| 6        | 971   |

That is four thousand five hundred and ninety nine lines of dialogue, with
the speakers, the story NPCs of the release and the variables that the
text refers to:

    $n   460     the name of the player
    $s    87     the name of the ship
    $r32   5     the name of a port
    $d12  20     a number

The only Go code that reads any of it is `Text.Dialogues`, and the only
call of that function is in the test of it. Nothing in the game shows a
line of dialogue to the player.

### 3. The story NPCs of the release are imported and never read

`assets/config/original_story_npcs.csv` holds the twenty one characters
of the story of the release, with the scenario that each of them belongs
to:

    Butler Marco, Count Morie, Ranajame, Duke of Modena,
    Professor Mordes, Giovanni Verrazano, Gerard de Jode,
    Diogo Ribeiro, Olives, Mercator, Manuel I, Carlos I,
    Suleiman II, Henry VIII, Governor-General, Paula, Sapha,
    Professor Juliano, Dr. Wolf, Carlotta

The file is loaded into the registry by the importer, and no code reads it.
The characters of the story are named in the dialogues of the release, so
the two files belong together: the dialogue says who is speaking, and the
table of the NPCs says what that character is.

### 4. The named officers of the release are imported and never read

`assets/config/original_characters.csv` holds the hundred and twenty
officers of the release, each with the name, the age and the nine
attributes of the original game. The playable `assets/config/characters.csv`
holds nine generic templates of this project instead, of which there is
no sign in the original game.

### 5. The menu tree of the release is imported and never read

`assets/config/original_menu.csv` holds the two hundred and seventy
entries of the menus of the release, which is the shape of the interface
of the original game. The interface of this project is its own.

### 6. The logic of the story of the release

**This is now recovered and it runs.** The importer reads it, in
`pkg/importer/story.go`, and the work is in `docs/story-work-log.md`.

What is read:

- the head of the file of the logic, and the table of its blocks, which
  begins at the offset 0x10 of the file;
- the instruction of the release, which is an opcode byte and a number of
  operand bytes, and the table of the lengths of the operands, which the
  code of the release states for the forty commands of the fourth kind
  of block;
- the kind of the block of an instruction, which is the field of the
  bits 6 and 7 of the opcode, and the two other fields of the opcode;
- the five opcodes that name a line of the dialogue, and the operand of
  such an instruction, which is the offset of the entry of the line in
  the table of the text file;
- the **choices** of the story, which the instruction with the opcode
  0x8C and the sub-code 0x09 or 0x0A offers, and the place that the
  story goes to when the player picks one;
- the **conditions** of the story, which are the bits of the mask at
  `DS:0xEE4`, and the **numbers** of the story, which are the places of
  the table at `DS:0xEEC`;
- the **branches** of the story, which the third kind of block makes when
  two numbers of the state differ, and the **jumps**, which the command
  0xFE makes to a place of the block.

The runner is in `internal/story`, and the window of the conversation is
in `internal/ui/storypopup.go`. The key T opens it.

The proof of the reading is the test `TestStoryScenarios`: the thousand
six hundred and twenty lines that the story names are all the lines of
the file of the dialogue of the importer, and not one of them differs.
The runner shows two hundred and forty six of them, and every one of
them is the line that the text of the release holds.

What is not read yet:

- the **orders to the world** that the fourth kind of block gives. The
  forty commands of the table at 0x563B are known by their number, and
  the ones that are known by name are the end of a block (0xF2), the end
  of a scene (0xFF), the jump (0xFE) and the two that set and clear a
  number of the story (0xF9 and 0xF8). The other thirty six are orders
  to the world, and they are not named yet.

### 6a. What the earlier note said about this

This is the deepest of the gaps and the one that is not a matter of
plumbing.

The text of the story is only half of it. A line of dialogue says what a
character says; it does not say **when** the game shows it, what the
player must do to make the story move on, and what happens if the player
does something else.

The two halves are in different files of the release, and the importer has
already read one of them:

| File | Holds | Recovered |
| ---- | ----- | --------- |
| `SNR0.MES` to `SNR6.MES` | the text of the dialogues | yes, all four thousand five hundred and four lines |
| `EVENT0.DAT` to `EVENT2.DAT` | the logic of the scenes | no |

The `SNR` files hold nothing but text. Each one is a table of four byte
offsets into itself, and the strings that they point at are the lines of
the dialogue:

    SNR0.MES   17598 bytes    271 lines
    SNR1.MES   78095 bytes   1188 lines
    SNR2.MES   52249 bytes    928 lines
    SNR3.MES   35989 bytes    550 lines
    SNR4.MES   19822 bytes    263 lines
    SNR5.MES   26143 bytes    343 lines
    SNR6.MES   67034 bytes    961 lines

The `EVENT` files are the other half, and they are the part that is
missing. The head of each one is a count and the offsets of the scenes:

    EVENT0.DAT    8541 bytes    4 scenes
    EVENT1.DAT   49059 bytes   20 scenes
    EVENT2.DAT   62878 bytes   24 scenes

and after that head the file is bytecode, not text. The first scene of
`EVENT1.DAT` runs from the offset 10556 to the offset 22276, and it holds
the order of the lines of the scene, the condition that each of them waits
for and the effect that follows it.

`docs/executable-notes.md` says of them: "The texts of the story are in
`EVENT*.DAT`, `ITEM.MES` and `NAME.TBL`, and the routine that reads them
has not been found yet." The text is in the `SNR` files and it is already
read; the `EVENT` files hold the logic, and the routine that runs them is
the one that has not been found.

So the order of the scenes, the condition that each of them waits for and
the reward that each of them gives are all still in the bytecode of the
release, and they have to be read out of it before the story can be told.

> **This note was written before the work was done, and the work has
> settled the two halves.** The text is in the `SNR` files and the logic
> is in the `SNR*.DAT` files and not in the `EVENT*.DAT` files, and both
> are now read. See `docs/story-work-log.md`.

**The two halves do fit together, and this is proved.** The bytecode of a
scene holds the numbers of the lines of the dialogue, and the numbers are
the indices of the table of the `SNR` file. The scene 1 of `EVENT1.DAT`
holds seventy such numbers, and the first of them are 3, 4, 10, 34 and 56.
The lines of `SNR1.MES` under those numbers are:

    3   Besides, me thinks there's trouble brewing between the Captain,
        I mean the Duke,
    4   I agree. He's had several arguments with that noble, Martinez.
    10  There's nothing better than a hardy stint at sea to toughen a
        lad up.
    34  You must be kidding.
    56  Righto Cap'n, I mean, Duke, sir.

The bytecode is a small language and the text of the dialogues names the
variables that it uses, so the two halves fit together: the text says
what is said and the bytecode says when it is said.

What is left of the work is therefore to read the language of the
scenes. It is a small one: the first scene of `EVENT1.DAT` runs from the
offset 10556 to the offset 22276, and its opcodes are of a handful of
kinds.

### 7. The story is not told in the interface either

Even with the text in hand, the interface has no way to show a
conversation. A dialogue line of the release is a speaker and a sentence,
and the player needs to be able to read it, to answer it and to see the
scene change. The interface of this project has no screen for that.

## What is missing for the gameplay, as opposed to the story

The gameplay itself is not missing. What is missing is the reason to
play it: the game has no goal, so it is a sandbox.

The one thing that the original game has and this project has not is the
**fame that unlocks the story**. The fame of the adventure axis of this
project exists and decays, and the notes of the code say that it
"unlocks titles and story events", but there are no story events for it
to unlock. The hook is there and the thing on the end of the hook is not.

## The order that the work wants

1. **Find the routine that reads `EVENT*.DAT`.** It is the root of
   everything else: it is the shape of the story, and without it the rest
   is guesswork. The text of the release gives the clues: the names of
   the NPCs of the story, the numbers of the dialogue lines and the
   variables that the text refers to.
2. **Model the scene.** A scenario is a list of scenes, and a scene is a
   speaker, a sentence, the condition that shows it and the effect that
   follows it. The four thousand five hundred and ninety nine lines of
   the release are the sentences; the executable holds the rest.
3. **Give the player a goal.** The story system needs a way to say what
   the player must do, and the fame of the adventure axis is the hook
   that the original game uses for it.
4. **Show a conversation.** The interface needs a screen that shows the
   speaker and the line, and that lets the player answer.
5. **Use the people of the release.** The twenty one NPCs of the story
   and the hundred and twenty officers of the release are in the
   repository and unused.

## What is not missing

The world map is done, and it was the last of the big pieces of the
groundwork: the coastline is the genuine one, and the ports sit on it.
The wind and the currents are the genuine ones. The prices of the ports
come from the release. The palette of the world map is still open, and it
is a matter of colour and not of play.
