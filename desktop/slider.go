package main

import (
	"math"

	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/platform/graphics"
	"github.com/golang-gui/goui/ui"
)

const sliderWidth = 268
const sliderInset = 12

type sliderView struct {
	ui.ViewBase[sliderView]
	low, high, step, value int
	change                 func(int)
}

func slider(low, high, step, value int, change func(int)) ui.View {
	v := &sliderView{low: low, high: high, step: step, value: value, change: change}
	v.Self = v
	return v.MinSize(sliderWidth, 36).MaxSize(sliderWidth, 36).Cursor(ui.CursorPointing)
}

func (v *sliderView) Mount(ctx ui.BuildContext) gui.Widget {
	area := gui.NewDrawingArea(nil)
	drag := gui.NewDragEventController()
	move := func(_ gui.EventContext, info gui.DragInfo) {
		fraction := max(0, min(1, (info.Position.X-sliderInset)/(sliderWidth-2*sliderInset)))
		ticks := (v.high - v.low) / v.step
		v.change(v.low + v.step*int(math.Round(float64(fraction)*float64(ticks))))
	}
	drag.ConnectBegin(move)
	drag.ConnectUpdate(move)
	area.AddEventController(drag)
	return area
}

func (v *sliderView) Update(_ ui.BuildContext, widget gui.Widget) {
	widget.(*gui.DrawingArea).SetDrawFunc(func(p gui.Painter, size geometry.Size) {
		accent := graphics.RGBA(157, 94, 255, 255)
		track := graphics.RGBA(67, 54, 87, 255)
		width := size.Width - 2*sliderInset
		fraction := float32(max(v.low, min(v.value, v.high))-v.low) / float32(v.high-v.low)
		y := size.Height / 2
		p.FillRoundRect(geometry.Rect(sliderInset, y-3, width, 6), 3, track)
		p.FillRoundRect(geometry.Rect(sliderInset, y-3, width*fraction, 6), 3, accent)
		center := geometry.Point{X: sliderInset + width*fraction, Y: y}
		p.FillEllipse(center, 11, 11, graphics.RGBA(14, 11, 25, 255))
		p.FillEllipse(center, 9, 9, graphics.RGBA(255, 231, 43, 255))
	})
}

func (*sliderView) Unmount(_ ui.BuildContext, widget gui.Widget) {
	widget.(*gui.DrawingArea).SetDrawFunc(nil)
}

var _ ui.WidgetView = (*sliderView)(nil)
