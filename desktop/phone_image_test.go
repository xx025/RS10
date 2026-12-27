package main

import (
	"image"
	"image/color"
	"testing"

	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/platform/events"
)

func TestPreviewOpacity(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{255, 255, 255, 255})
	cache := phoneTexture{frame: src}
	for _, opacity := range []int{85, 70, 100, 85} {
		cache.opacity = opacity
		got := color.RGBAModel.Convert(cache.displayFrame().At(0, 0)).(color.RGBA)
		want := uint8((opacity*255 + 50) / 100)
		if got.A != want || got.R != want || src.RGBAAt(0, 0).A != 255 {
			t.Fatalf("opacity %d: preview %v, original %v", opacity, got, src.RGBAAt(0, 0))
		}
	}
}

type previewHost struct{ area gui.Widget }

func (h *previewHost) Widget() gui.Widget             { return h.area }
func (*previewHost) FocusedWidget() gui.Widget        { return nil }
func (*previewHost) SetFocusedWidget(gui.Widget) bool { return false }

type previewInput struct {
	pressed, released, back, home int
	start, last                   image.Point
	delta                         float32
}

func (p *previewInput) Press(pt, screen image.Point) { p.pressed++; p.start = pt }
func (p *previewInput) Move(pt image.Point)          { p.last = pt }
func (p *previewInput) Release()                     { p.released++ }
func (p *previewInput) Navigate(home bool) {
	if home {
		p.home++
	} else {
		p.back++
	}
}
func (p *previewInput) Scroll(pt, screen image.Point, delta float32) { p.delta = delta }

func TestPreviewInput(t *testing.T) {
	input := &previewInput{}
	screen := image.Pt(1000, 2000)
	texture := phoneTexture{control: input, screen: screen, display: touchRect(geometry.Rect(100, 0, 200, 420), screen)}
	area := gui.NewDrawingArea(nil)
	texture.bind(area)
	area.Arrange(geometry.Rect(0, 0, 400, 420))
	host := &previewHost{area}
	var dispatcher gui.EventDispatcher
	send := func(e events.Event) {
		t.Helper()
		if err := dispatcher.DispatchEvent(host, e); err != nil {
			t.Fatal(err)
		}
	}
	center := geometry.Point{X: 200, Y: 210}
	for _, button := range []events.PointerButton{events.PointerButtonLeft, events.PointerButtonRight, events.PointerButtonMiddle} {
		send(events.PointerEvent{EventType: events.PointerDown, Button: button, Position: center})
		end := center
		if button == events.PointerButtonLeft {
			if input.pressed != 1 || input.released != 0 {
				t.Fatal("press must precede release")
			}
			end = geometry.Point{X: 410, Y: 415}
			send(events.PointerEvent{EventType: events.PointerMove, Buttons: events.PointerButtonLeftDown, Position: end})
		}
		send(events.PointerEvent{EventType: events.PointerUp, Button: button, Position: end})
	}
	send(events.WheelEvent{Position: center, Mode: events.WheelDeltaStep, DeltaY: 1})
	if input.start != image.Pt(500, 1000) || input.last != image.Pt(999, 1999) || input.released != 1 || input.back != 1 || input.home != 1 || input.delta != -1 {
		t.Fatalf("%+v", input)
	}
	if _, inside := texture.point(geometry.Point{X: 200, Y: 5}); inside {
		t.Fatal("letterbox accepted")
	}
	texture.control = nil
	send(events.PointerEvent{EventType: events.PointerDown, Button: events.PointerButtonLeft, Position: center})
	send(events.PointerEvent{EventType: events.PointerUp, Button: events.PointerButtonLeft, Position: center})
	if input.pressed != 1 {
		t.Fatal("disabled preview sent input")
	}
}
