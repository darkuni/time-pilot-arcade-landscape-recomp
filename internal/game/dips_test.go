package game

import (
	"os"
	"testing"

	"timepilot/internal/assets"
)

// TestLivesSwitch checks the DIP switches reach the game when it boots (the
// DIP screen's RESET boots a new game object with the switches set).
// Needs the ROM set: TIMEPLT_ROMS=path/to/timeplt.zip go test ./internal/game
func TestLivesSwitch(t *testing.T) {
	zip := os.Getenv("TIMEPLT_ROMS")
	if zip == "" {
		t.Skip("TIMEPLT_ROMS not set")
	}
	r, err := assets.Load(zip)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		dsw1 byte
		want byte
	}{{DefaultDsw1, 3}, {DefaultDsw1&^3 | 1, 5}, {DefaultDsw1 &^ 3, 0xff}} {
		g := New(r.Main[:])
		g.Dsw1 = c.dsw1
		g.Boot()
		if got := g.Peek(0xa9c1, 1)[0]; got != c.want {
			t.Errorf("DSW1 %02x: lives %d, want %d", c.dsw1, got, c.want)
		}
	}
}
