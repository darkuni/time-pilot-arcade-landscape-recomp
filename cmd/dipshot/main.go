// dipshot runs the game headless and writes PNGs of the widescreen picture
// (with the Time Pilot+ panels and the DIP SWITCHES button) and of the DIP
// switch screen (development tool):
//
//	dipshot <timeplt.zip> <out-prefix> <frames...>
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"strconv"

	"timepilot/internal/assets"
	"timepilot/internal/dipui"
	"timepilot/internal/game"
	"timepilot/internal/stats"
	"timepilot/internal/video"
)

func save(img image.Image, name string) {
	o, _ := os.Create(name)
	png.Encode(o, img)
	o.Close()
}

func main() {
	r, err := assets.Load(os.Args[1])
	if err != nil {
		panic(err)
	}
	g := game.New(r.Main[:])
	g.Boot()
	rd := video.New(r)
	tr := stats.New(g)
	tr.Icons = stats.EnemyIcons(g, rd)
	banks := []*byte{&g.Dsw0, &g.Dsw1}
	dip := dipui.New(game.DIPSpec, func(i int) byte { return *banks[i] }, func(i int, v byte) { *banks[i] = v })
	want := map[int]bool{}
	last := 0
	for _, a := range os.Args[3:] {
		n, _ := strconv.Atoi(a)
		want[n] = true
		if n > last {
			last = n
		}
	}
	up := image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH))
	hud := image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH))
	land := image.NewRGBA(image.Rect(0, 0, video.LandscapeW, video.LandscapeH))
	var ph [2]*image.RGBA
	for i := range ph {
		ph[i] = image.NewRGBA(image.Rect(0, 0, video.ScreenW, video.ScreenH))
	}
	button := dipui.Rect{X: 308, Y: 196, W: 72, H: 14}
	if v := os.Getenv("BUTTON"); v != "" {
		fmt.Sscanf(v, "%d,%d,%d,%d", &button.X, &button.Y, &button.W, &button.H)
	}
	for f := 0; f <= last; f++ {
		g.In0 = 0xff
		if f >= 600 && f < 604 {
			g.In0 &^= 1
		}
		if f >= 700 && f < 704 {
			g.In0 &^= 8
		}
		g.In1 = 0xff
		if f > 1100 {
			g.In1 &^= 0x10
			if f/40%2 == 0 {
				g.In1 &^= 0x01
			}
		}
		g.In2 = g.In1
		g.Frame()
		tr.Frame()
		if want[f] {
			rd.Draw(g, up)
			rd.DrawHUD(g, hud)
			var p [2]*image.RGBA
			for i := range p {
				if rd.DrawPlayerHUD(g, i, ph[i]) {
					p[i] = ph[i]
				}
			}
			video.Landscape(land, up, hud, p[0], p[1])
			stats.DrawPanels(land, tr)
			dip.DrawButton(land, button, false, tr.Playing)
			save(land, fmt.Sprintf("%s%05d.png", os.Args[2], f))
		}
	}
	g.Dsw1 = 0x48 // 255 lives
	dip.Focus = 10
	dip.Draw(land)
	save(land, os.Args[2]+"dips.png")
}
