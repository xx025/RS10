package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"log"

	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/platform/graphics"
	"github.com/golang-gui/goui/ui"
)

//go:embed index.png
var posterPNG []byte

type wallpaper struct {
	source  image.Image
	texture graphics.Image
}

func loadPoster() wallpaper {
	img, err := png.Decode(bytes.NewReader(posterPNG))
	if err != nil {
		log.Fatal(err)
	}
	return wallpaper{source: img}
}

func headline(text string) ui.View {
	shadow := ui.OverlayItem(ui.Label(text).Style("heading")).OnPosition(func(_, _ geometry.Size, pos *geometry.Point) {
		pos.X, pos.Y = 0, 0
	})
	base := ui.HBox(ui.Label(text).Style("shadow")).Paddings(geometry.Insets{Left: 3, Top: 3})
	return row(ui.Overlay(base, shadow), slashes(68, 31))
}

func slashes(width, height float32) ui.View {
	return ui.DrawingArea(func(p gui.Painter, size geometry.Size) {
		for i := 0; i < 3; i++ {
			x := float32(i*16 + 5)
			ink := graphics.RGBA(255, 231, 43, 255)
			if i == 2 {
				ink = graphics.RGBA(156, 91, 255, 255)
			}
			p.DrawLine(geometry.Point{X: x, Y: size.Height - 4}, geometry.Point{X: x + 20, Y: 4}, 9, ink)
		}
	}).MinSize(width, height).MaxSize(width, height)
}

func (w *wallpaper) close() {
	if w.texture != nil {
		w.texture.Destroy()
		w.texture = nil
	}
}

func (w *wallpaper) view(dim bool, tree *searchTree) ui.View {
	return ui.DrawingArea(func(p gui.Painter, size geometry.Size) {
		if w.texture == nil {
			img, err := p.NewImage(w.source)
			if err != nil {
				return
			}
			w.texture = img
		}
		width, height := w.texture.Size()
		scale := max(size.Width/float32(width), size.Height/float32(height))
		dx, dy := float32(width)*scale, float32(height)*scale
		// Flip the wallpaper only. Controls and phone images retain their orientation.
		p.Save()
		p.SetTransform(geometry.Translate(size.Width, 0).Scale(-1, 1))
		p.DrawImage(geometry.Rect((size.Width-dx)*0.76, (size.Height-dy)*0.32, dx, dy), w.texture)
		p.Restore()
		if tree != nil {
			tree.draw(p, size)
		}
		if dim {
			p.FillRect(geometry.Rectangle{Size: size}, graphics.RGBA(10, 7, 20, 215))
		}
	})
}
