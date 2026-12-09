package board

import "github.com/darkuni/pooyan-arcade-recomp/internal/dipui"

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

// DIPSpec is Pooyan's two switch banks, from MAME's pooyan driver.
var DIPSpec = &dipui.Spec{
	Title: "POOYAN DIP SWITCHES",
	Banks: []dipui.Bank{
		{Name: "SW1", Port: "DSW0", Default: DefaultDSW0, Switch: dipui.Straight},
		{Name: "SW2", Port: "DSW1", Default: DefaultDSW1, Switch: dipui.Straight},
	},
	Fields: []dipui.Field{
		{Bank: 0, Mask: 0x0f, Name: "COIN A", Settings: append(coinage, dipui.Setting{Value: 0x00, Name: "FREE PLAY"})},
		{Bank: 0, Mask: 0xf0, Name: "COIN B", Settings: append(shifted(coinage, 4), dipui.Setting{Value: 0x00, Name: "INVALID", Warn: true})},
		{Bank: 1, Mask: 0x03, Name: "LIVES", Settings: []dipui.Setting{{Value: 0x03, Name: "3"}, {Value: 0x02, Name: "4"}, {Value: 0x01, Name: "5"}, {Value: 0x00, Name: "255 (CHEAT)", Warn: true}}},
		{Bank: 1, Mask: 0x04, Name: "CABINET", Settings: []dipui.Setting{{Value: 0x00, Name: "UPRIGHT"}, {Value: 0x04, Name: "COCKTAIL"}}},
		{Bank: 1, Mask: 0x08, Name: "BONUS LIFE", Settings: []dipui.Setting{{Value: 0x08, Name: "50K AND EVERY 80K"}, {Value: 0x00, Name: "30K AND EVERY 70K"}}},
		{Bank: 1, Mask: 0x70, Name: "DIFFICULTY", Settings: []dipui.Setting{
			{Value: 0x70, Name: "1 (EASIEST)"}, {Value: 0x60, Name: "2"}, {Value: 0x50, Name: "3"}, {Value: 0x40, Name: "4"},
			{Value: 0x30, Name: "5"}, {Value: 0x20, Name: "6"}, {Value: 0x10, Name: "7"}, {Value: 0x00, Name: "8 (HARDEST)"}}},
		{Bank: 1, Mask: 0x80, Name: "DEMO SOUNDS", Settings: []dipui.Setting{{Value: 0x00, Name: "ON"}, {Value: 0x80, Name: "OFF"}}},
	},
	Notes: []string{
		"SETTINGS FROM MAME'S POOYAN DRIVER. SAVED WITH YOUR SETTINGS.",
		"F3 OR RIGHT STICK CLICK RESETS ANY TIME.",
	},
}
