package main

import (
	"fmt"
	"math"
	"time"

	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/ui"
)

type activity struct {
	tree        searchTree
	timer       *ui.Timer
	started     time.Time
	budget      time.Duration
	done, total int
	unit        string
}

func (s *studio) beginWait() {
	s.busy = true
	s.started = time.Now()
	s.timer = s.app.TickFunc(50*time.Millisecond, s.app.RequestUpdate)
	s.app.RequestUpdate()
}

func (s *studio) endWait() {
	s.timer.Stop()
	s.activity = activity{}
	s.busy = false
}

func (s *studio) waitView() ui.View {
	elapsed := time.Since(s.started).Seconds()
	detail := fmt.Sprintf("%.1f 秒", elapsed)
	const width = 418
	// A travelling segment indicates work of unknown duration.
	length := float32(94)
	offset := (width - length) * float32(1-math.Cos(elapsed*3.6)) / 2
	switch {
	case s.qr != nil:
		left := max(0, 120-int(elapsed))
		detail = fmt.Sprintf("有效期 %d:%02d", left/60, left%60)
		length, offset = width*float32(left)/120, 0
	case s.total > 0:
		detail = fmt.Sprintf("%d / %d %s", s.done, s.total, s.unit)
		length, offset = width*float32(s.done)/float32(s.total), 0
	case s.budget > 0:
		detail = fmt.Sprintf("%.1f / %g 秒", elapsed, s.budget.Seconds())
		length, offset = width*float32(min(1, elapsed/s.budget.Seconds())), 0
	}
	segment := func(size float32, style string) ui.View {
		return ui.HBox().Style(style).MinSize(size, 6).MaxSize(size, 6).Padding(0)
	}
	bar := ui.HBox(segment(offset, "track"), segment(length, "fill"), segment(max(0, width-offset-length), "track")).Padding(0).Spacing(0)
	return ui.VBox(row(ui.Label(s.message).Style("accent"), space(), ui.Label(detail).Style("hint")), bar).Padding(0).Spacing(12).CrossAlign(layout.CrossStretch).MinWidth(width).MaxWidth(width)
}
