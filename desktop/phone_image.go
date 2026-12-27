package main

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/platform/events"
	"github.com/golang-gui/goui/platform/graphics"
	"github.com/golang-gui/goui/ui"
)

type phoneControl interface {
	Press(image.Point, image.Point)
	Move(image.Point)
	Release()
	Navigate(bool)
	Scroll(image.Point, image.Point, float32)
}

type phoneImageView struct {
	ui.ViewBase[phoneImageView]
	frame   image.Image
	opacity int
	control phoneControl
	screen  image.Point
}

type phoneTexture struct {
	frame   image.Image
	opacity int
	layer   *image.RGBA
	dirty   bool
	texture graphics.Image
	control phoneControl
	screen  image.Point
	display geometry.Rectangle
}

func phoneImage(frame image.Image, opacity int, control phoneControl, screen image.Point) ui.View {
	v := &phoneImageView{frame: frame, opacity: opacity, control: control, screen: screen}
	v.Self = v
	return v.MainWeight(1)
}

func (v *phoneImageView) Mount(ctx ui.BuildContext) gui.Widget {
	cache := &phoneTexture{}
	ctx.SetState(cache)
	area := gui.NewDrawingArea(cache.paint)
	cache.bind(area)
	return area
}

func (v *phoneImageView) Update(ctx ui.BuildContext, widget gui.Widget) {
	cache := ctx.State().(*phoneTexture)
	if cache.control != v.control || cache.screen != v.screen {
		cache.release()
		cache.control, cache.screen = v.control, v.screen
	}
	if cache.frame != v.frame || cache.opacity != v.opacity {
		cache.opacity = v.opacity
		cache.frame = v.frame
		cache.dirty = true
		widget.RequestPaint()
	}
}

func (*phoneImageView) Unmount(ctx ui.BuildContext, _ gui.Widget) {
	cache := ctx.State().(*phoneTexture)
	cache.release()
	if cache.texture != nil {
		cache.texture.Destroy()
	}
}

// Apply opacity to the preview copy only. OCR reads the original pixels.
func (t *phoneTexture) displayFrame() image.Image {
	if t.opacity == 100 {
		return t.frame
	}
	bounds := t.frame.Bounds()
	if t.layer == nil || t.layer.Bounds() != bounds {
		t.layer = image.NewRGBA(bounds)
	}
	mask := image.NewUniform(color.Alpha{A: uint8((t.opacity*255 + 50) / 100)})
	draw.DrawMask(t.layer, bounds, t.frame, bounds.Min, mask, image.Point{}, draw.Src)
	return t.layer
}

func (t *phoneTexture) paint(p gui.Painter, size geometry.Size) {
	if t.dirty {
		frame := t.displayFrame()
		bounds := t.frame.Bounds()
		if t.texture != nil {
			w, h := t.texture.Size()
			if w != bounds.Dx() || h != bounds.Dy() || t.texture.Update(frame) != nil {
				t.texture.Destroy()
				t.texture = nil
			}
		}
		if t.texture == nil {
			img, err := p.NewImage(frame)
			if err != nil {
				return
			}
			t.texture = img
		}
		t.dirty = false
	}
	if t.texture == nil {
		return
	}
	width, height := t.texture.Size()
	scale := min(size.Width/float32(width), size.Height/float32(height))
	w, h := float32(width)*scale, float32(height)*scale
	rect := geometry.Rect((size.Width-w)*0.70, (size.Height-h)/2, w, h)
	p.DrawImage(rect, t.texture)
	t.display = touchRect(rect, t.screen)
}

var _ ui.WidgetView = (*phoneImageView)(nil)

// Android screenrecord centers the screen inside its aligned encoder surface.
func touchRect(rect geometry.Rectangle, screen image.Point) geometry.Rectangle {
	if screen.X <= 0 || screen.Y <= 0 {
		return geometry.Rectangle{}
	}
	scale := min(rect.Size.Width/float32(screen.X), rect.Size.Height/float32(screen.Y))
	w, h := float32(screen.X)*scale, float32(screen.Y)*scale
	return geometry.Rect(rect.Pos.X+(rect.Size.Width-w)/2, rect.Pos.Y+(rect.Size.Height-h)/2, w, h)
}

func (t *phoneTexture) point(pos geometry.Point) (image.Point, bool) {
	r := t.display
	if r.Size.Width <= 0 || r.Size.Height <= 0 {
		return image.Point{}, false
	}
	x, y := pos.X-r.Pos.X, pos.Y-r.Pos.Y
	pixel := func(offset, extent float32, pixels int) int {
		return max(0, min(pixels-1, int(offset*float32(pixels)/extent)))
	}
	return image.Pt(pixel(x, r.Size.Width, t.screen.X), pixel(y, r.Size.Height, t.screen.Y)), x >= 0 && y >= 0 && x < r.Size.Width && y < r.Size.Height
}

func (t *phoneTexture) release() {
	if t.control != nil {
		t.control.Release()
	}
}

func (t *phoneTexture) bind(area *gui.DrawingArea) {
	drag := gui.NewDragEventController()
	drag.ConnectBegin(func(_ gui.EventContext, e gui.DragInfo) {
		if pt, inside := t.point(e.Position); inside && t.control != nil {
			t.control.Press(pt, t.screen)
		}
	})
	move := func(_ gui.EventContext, e gui.DragInfo) {
		if t.control != nil {
			pt, _ := t.point(e.Position)
			t.control.Move(pt)
		}
	}
	drag.ConnectUpdate(move)
	drag.ConnectEnd(func(ctx gui.EventContext, e gui.DragInfo) {
		move(ctx, e)
		t.release()
	})
	drag.ConnectCanceled(func(gui.GestureCancelReason) { t.release() })
	area.AddEventController(drag)
	for _, button := range []events.PointerButton{events.PointerButtonRight, events.PointerButtonMiddle} {
		click := gui.NewClickEventController()
		click.SetButton(button)
		click.ConnectClicked(func(_ gui.EventContext, e gui.ClickInfo) {
			if _, inside := t.point(e.Position); inside && t.control != nil {
				t.control.Navigate(button == events.PointerButtonMiddle)
			}
		})
		area.AddEventController(click)
	}
	wheel := gui.NewWheelEventController()
	wheel.ConnectScroll(func(ctx gui.EventContext, e gui.WheelInfo) {
		pt, inside := t.point(e.Position)
		if !inside || t.control == nil || e.DeltaY == 0 {
			return
		}
		delta := -e.DeltaY
		if e.Mode == events.WheelDeltaPixel {
			delta /= 40
		}
		t.control.Scroll(pt, t.screen, delta)
		ctx.StopPropagation()
	})
	area.AddEventController(wheel)
}
