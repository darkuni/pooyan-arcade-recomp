# Pooyan+

Konami's 1982 **Pooyan**, running natively in Go - not an emulator front end:
the board (main Z80, tiles and sprites, colour PROMs) and the Time Pilot
sound board (second Z80, two AY-3-8910s and the six switchable RC filters)
are rebuilt in this program, with a widescreen layout and the **Pooyan+**
statistics in the side bars. Press P for the plain original, L for the
original upright picture.

Part of [MonroeWorld's Arcade++](https://github.com/darkuni/monroeworld-arcade-plus-plus).

## ROMs

None of Konami's data is included. Put your own `pooyan.zip` (MAME's
`pooyan` set) next to the program, in a `roms` folder there, or drag it onto
the exe.

## Pooyan+

- **This game:** score, arrows shot, wolves beaten, accuracy, and how many
  wolves are left in the round.
- **All time:** games, best score, arrows, wolves, overall accuracy and your
  best single-game accuracy (games of 20 arrows or more).
- **DIP switches** on screen (Tab, the button in the left bar, or the left
  stick click), with the settings from MAME's driver; saved with your
  settings.

## Controls

| | Keyboard | Gamepad |
| --- | --- | --- |
| Move Mama | Up / Down | D-pad / left stick |
| Shoot | Z / Space / Left Ctrl | A or B |
| Coin | 5 | Select |
| Start | 1 / 2 | Start / X or Y |
| Pooyan+ on / off | P | Left bumper |
| View | L | Right bumper |
| DIP switches | Tab | Left stick click |
| Reset | F3 | Right stick click |
| Full screen | F11 | |
| Quit | Esc | Hold Select + Start |

## Building

`go build ./cmd/pooyan` (Linux needs `libgl1-mesa-dev xorg-dev
libasound2-dev`). Publishing a GitHub release builds Windows, Linux (SteamOS)
and macOS and attaches them.
