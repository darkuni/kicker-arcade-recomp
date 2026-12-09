# Kicker+

Konami's 1985 **Kicker** (Shao-lin's Road in Japan), running natively in
Go - not an emulator front end: the GX477 board (6809, scrolling tile map,
sprites, colour PROMs with eight palette banks) and its two SN76489A sound
chips are rebuilt in this program, with a widescreen layout and the
**Kicker+** statistics in the side bars. Press P for the plain original, L
for the original upright picture.

Part of [MonroeWorld's Arcade++](https://github.com/darkuni/monroeworld-arcade-plus-plus).

## ROMs

None of Konami's data is included. Put your own `kicker.zip` (MAME's
`kicker` set; `shaolins.zip` works too) next to the program, in a `roms`
folder there, or drag it onto the exe.

## Kicker+

- **This game:** score, kicks, jumps, foes beaten and hit rate (foes per
  kick).
- **All time:** games, best score, kicks, jumps, foes beaten, overall hit
  rate and your best single game (most foes beaten).
- **DIP switches** on screen (Tab, the button in the left bar, or the left
  stick click), with the settings from MAME's driver; saved with your
  settings.

## Controls

| | Keyboard | Gamepad |
| --- | --- | --- |
| Move (4-way) | Arrow keys | D-pad / left stick |
| Kick | Z / Space / Left Ctrl | A |
| Jump | X / Left Alt | B |
| Coin | 5 | Select |
| Start | 1 / 2 | Start / X or Y |
| Kicker+ on / off | P | Left bumper |
| View | L | Right bumper |
| DIP switches | Tab | Left stick click |
| Reset | F3 | Right stick click |
| Full screen | F11 | |
| Quit | Esc | Hold Select + Start |

## Building

`go build ./cmd/kicker` (Linux needs `libgl1-mesa-dev xorg-dev
libasound2-dev`). Publishing a GitHub release builds Windows, Linux (SteamOS)
and macOS and attaches them.
