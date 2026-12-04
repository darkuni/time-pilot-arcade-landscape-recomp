package game

import "timepilot/internal/dipui"

// Factory DIP settings (MAME timeplt driver): 1 coin 1 credit on both
// chutes; 3 lives, upright, bonus at 10000 / 50000, difficulty 4, demo
// sounds on. Bits are active low: a switch that is ON pulls its bit to 0.
// The game reads them once, at boot (see Boot).
const (
	DefaultDsw0 = 0xff
	DefaultDsw1 = 0x4b
)

// konamiCoinage is MAME's KONAMI_COINAGE table for one chute (4 bits).
var konamiCoinage = []dipui.Setting{
	{Value: 0x2, Name: "4 COINS 1 CREDIT"}, {Value: 0x5, Name: "3 COINS 1 CREDIT"}, {Value: 0x8, Name: "2 COINS 1 CREDIT"},
	{Value: 0x4, Name: "3 COINS 2 CREDITS"}, {Value: 0x1, Name: "4 COINS 3 CREDITS"}, {Value: 0xf, Name: "1 COIN 1 CREDIT"},
	{Value: 0x3, Name: "3 COINS 4 CREDITS"}, {Value: 0x7, Name: "2 COINS 3 CREDITS"}, {Value: 0xe, Name: "1 COIN 2 CREDITS"},
	{Value: 0x6, Name: "2 COINS 5 CREDITS"}, {Value: 0xd, Name: "1 COIN 3 CREDITS"}, {Value: 0xc, Name: "1 COIN 4 CREDITS"},
	{Value: 0xb, Name: "1 COIN 5 CREDITS"}, {Value: 0xa, Name: "1 COIN 6 CREDITS"}, {Value: 0x9, Name: "1 COIN 7 CREDITS"},
	{Value: 0x0, Name: "FREE PLAY"},
}

func shifted(s []dipui.Setting, sh uint) []dipui.Setting {
	out := make([]dipui.Setting, len(s))
	for i, v := range s {
		out[i] = dipui.Setting{Value: v.Value << sh, Name: v.Name, Warn: v.Warn}
	}
	return out
}

// DIPSpec is Time Pilot's two switch banks for the DIP screen.
var DIPSpec = &dipui.Spec{
	Title: "TIME PILOT DIP SWITCHES",
	Banks: []dipui.Bank{
		{Name: "SW1", Port: "DSW0", Default: DefaultDsw0, Switch: dipui.Straight},
		{Name: "SW2", Port: "DSW1", Default: DefaultDsw1, Switch: dipui.Straight},
	},
	Fields: []dipui.Field{
		{Bank: 0, Mask: 0x0f, Name: "COIN A", Settings: konamiCoinage},
		{Bank: 0, Mask: 0xf0, Name: "COIN B", Settings: shifted(konamiCoinage, 4)},
		{Bank: 1, Mask: 0x03, Name: "LIVES", Settings: []dipui.Setting{{Value: 0x03, Name: "3"}, {Value: 0x02, Name: "4"}, {Value: 0x01, Name: "5"}, {Value: 0x00, Name: "255 (CHEAT)", Warn: true}}},
		{Bank: 1, Mask: 0x04, Name: "CABINET", Settings: []dipui.Setting{{Value: 0x00, Name: "UPRIGHT"}, {Value: 0x04, Name: "COCKTAIL"}}},
		{Bank: 1, Mask: 0x08, Name: "BONUS LIFE", Settings: []dipui.Setting{{Value: 0x08, Name: "10000 50000"}, {Value: 0x00, Name: "20000 60000"}}},
		{Bank: 1, Mask: 0x70, Name: "DIFFICULTY", Settings: []dipui.Setting{
			{Value: 0x70, Name: "1 (EASIEST)"}, {Value: 0x60, Name: "2"}, {Value: 0x50, Name: "3"}, {Value: 0x40, Name: "4"},
			{Value: 0x30, Name: "5"}, {Value: 0x20, Name: "6"}, {Value: 0x10, Name: "7"}, {Value: 0x00, Name: "8 (HARDEST)"}}},
		{Bank: 1, Mask: 0x80, Name: "DEMO SOUNDS", Settings: []dipui.Setting{{Value: 0x80, Name: "OFF"}, {Value: 0x00, Name: "ON"}}},
	},
	Notes: []string{
		"SETTINGS FROM MAME'S TIMEPLT DRIVER. SAVED WITH YOUR SETTINGS.",
		"F4 RESETS THE MACHINE ANY TIME.",
	},
}
