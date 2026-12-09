package board

import "github.com/darkuni/kicker-arcade-recomp/internal/dipui"

// coinage is Konami's standard coin table (one nibble per coin slot).
var coinage = []dipui.Setting{
	{Value: 0x0f, Name: "1 COIN 1 CREDIT"}, {Value: 0x0e, Name: "1 COIN 2 CREDITS"},
	{Value: 0x0d, Name: "1 COIN 3 CREDITS"}, {Value: 0x0c, Name: "1 COIN 4 CREDITS"},
	{Value: 0x0b, Name: "1 COIN 5 CREDITS"}, {Value: 0x0a, Name: "1 COIN 6 CREDITS"},
	{Value: 0x09, Name: "1 COIN 7 CREDITS"}, {Value: 0x08, Name: "2 COINS 1 CREDIT"},
	{Value: 0x07, Name: "2 COINS 3 CREDITS"}, {Value: 0x06, Name: "2 COINS 5 CREDITS"},
	{Value: 0x05, Name: "3 COINS 1 CREDIT"}, {Value: 0x04, Name: "3 COINS 2 CREDITS"},
	{Value: 0x03, Name: "3 COINS 4 CREDITS"}, {Value: 0x02, Name: "4 COINS 1 CREDIT"},
	{Value: 0x01, Name: "4 COINS 3 CREDITS"},
}

func shifted(s []dipui.Setting, n uint) []dipui.Setting {
	out := make([]dipui.Setting, len(s))
	for i, v := range s {
		out[i] = dipui.Setting{Value: v.Value << n, Name: v.Name, Warn: v.Warn}
	}
	return out
}

// DIPSpec is the board's three switch banks, from MAME's shaolins driver.
var DIPSpec = &dipui.Spec{
	Title: "KICKER DIP SWITCHES",
	Banks: []dipui.Bank{
		{Name: "DIPSW1", Port: "DSW1", Default: DefaultDSW1, Switch: dipui.Straight},
		{Name: "DIPSW2", Port: "DSW2", Default: DefaultDSW2, Switch: dipui.Straight},
		{Name: "DIPSW3", Port: "DSW3", Default: DefaultDSW3, Switch: [8]int{1, 2, 3, 4}},
	},
	Fields: []dipui.Field{
		{Bank: 0, Mask: 0x0f, Name: "COIN A", Settings: append(coinage, dipui.Setting{Value: 0x00, Name: "FREE PLAY"})},
		{Bank: 0, Mask: 0xf0, Name: "COIN B", Settings: append(shifted(coinage, 4), dipui.Setting{Value: 0x00, Name: "INVALID", Warn: true})},
		{Bank: 1, Mask: 0x03, Name: "LIVES", Settings: []dipui.Setting{{Value: 0x03, Name: "2"}, {Value: 0x02, Name: "3"}, {Value: 0x01, Name: "5"}, {Value: 0x00, Name: "7"}}},
		{Bank: 1, Mask: 0x04, Name: "CABINET", Settings: []dipui.Setting{{Value: 0x00, Name: "UPRIGHT"}, {Value: 0x04, Name: "COCKTAIL"}}},
		{Bank: 1, Mask: 0x18, Name: "BONUS LIFE", Settings: []dipui.Setting{{Value: 0x18, Name: "30K AND EVERY 70K"}, {Value: 0x10, Name: "40K AND EVERY 80K"}, {Value: 0x08, Name: "40K"}, {Value: 0x00, Name: "50K"}}},
		{Bank: 1, Mask: 0x60, Name: "DIFFICULTY", Settings: []dipui.Setting{{Value: 0x60, Name: "EASY"}, {Value: 0x40, Name: "MEDIUM"}, {Value: 0x20, Name: "HARD"}, {Value: 0x00, Name: "HARDEST"}}},
		{Bank: 1, Mask: 0x80, Name: "DEMO SOUNDS", Settings: []dipui.Setting{{Value: 0x00, Name: "ON"}, {Value: 0x80, Name: "OFF"}}},
		{Bank: 2, Mask: 0x01, Name: "FLIP SCREEN", Settings: []dipui.Setting{{Value: 0x01, Name: "OFF"}, {Value: 0x00, Name: "ON", Warn: true}}},
		{Bank: 2, Mask: 0x02, Name: "UPRIGHT CONTROLS", Settings: []dipui.Setting{{Value: 0x02, Name: "SINGLE"}, {Value: 0x00, Name: "DUAL"}}},
		{Bank: 2, Mask: 0x04, Name: "SERVICE MODE", Settings: []dipui.Setting{{Value: 0x04, Name: "OFF"}, {Value: 0x00, Name: "ON", Warn: true}}},
	},
	Notes: []string{
		"SETTINGS FROM MAME'S SHAOLINS DRIVER. SAVED WITH YOUR SETTINGS.",
		"F3 OR RIGHT STICK CLICK RESETS ANY TIME.",
	},
}
