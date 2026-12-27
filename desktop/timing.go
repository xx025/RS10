package main

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"github.com/golang-gui/goui/ui"
	"github.com/xx025/RS10/desktop/solver"
)

const (
	minDragMS  = 20
	maxDragMS  = 1000
	maxPauseMS = 2000
)

type phoneTiming struct {
	budget time.Duration
	pace
}

type pace struct {
	dragMS      int
	pauseMS     int
	jitterLimit int
}

// Ordered by the nominal time between the starts of consecutive gestures.
var paces = [...]pace{
	{dragMS: 30, pauseMS: 0, jitterLimit: 10},
	{dragMS: 60, pauseMS: 0, jitterLimit: 25},
	{dragMS: 90, pauseMS: 0, jitterLimit: 50},
	{dragMS: 120, pauseMS: 30, jitterLimit: 40},
	{dragMS: 160, pauseMS: 90, jitterLimit: 30},
	{dragMS: 250, pauseMS: 250, jitterLimit: 20},
	{dragMS: 400, pauseMS: 600, jitterLimit: 10},
}

func (p pace) nearest() int {
	total := p.dragMS + p.pauseMS
	for i := 1; i < len(paces); i++ {
		prev, next := paces[i-1], paces[i]
		if 2*total < prev.dragMS+prev.pauseMS+next.dragMS+next.pauseMS {
			return i - 1
		}
	}
	return len(paces) - 1
}

func defaultTiming() phoneTiming {
	return phoneTiming{budget: solver.DefaultBudget, pace: paces[2]}
}

// The first 100 fractional digits of each constant. Only the two starting
// positions are random. Each subsequent sample combines both digit streams.
const piDigits = "14159265358979323846264338327950288419716939937510" +
	"58209749445923078164062862089986280348253421170679"
const eDigits = "71828182845904523536028747135266249775724709369995" +
	"95749669676277240766303535475945713821785251664274"

type timingCurve struct {
	piStart, eStart int
}

func newTimingCurve() timingCurve {
	return timingCurve{piStart: rand.IntN(len(piDigits)), eStart: rand.IntN(len(eDigits))}
}

func digitPair(digits string, pos int) int {
	return 10*int(digits[pos%len(digits)]-'0') + int(digits[(pos+1)%len(digits)]-'0')
}

func (c timingCurve) mixed(step int) int {
	pi := digitPair(piDigits, c.piStart+step)
	e := digitPair(eDigits, c.eStart+3*step)
	return (pi + e) % 100
}

func (c timingCurve) sample(step, base, limit, low, high int) int {
	if limit == 0 || base == 0 {
		return base
	}
	// Reserve the first two samples for phases, then vary amplitude at every step.
	piPhase := 2 * math.Pi * float64(c.mixed(0)) / 100
	ePhase := 2 * math.Pi * float64(c.mixed(1)) / 100
	n := float64(step)
	wave := (math.Sin(piPhase+n*math.Pi/6) + math.Sin(ePhase+n*math.E/3)) / 2
	amplitude := float64(limit) * float64(c.mixed(step+2)) / 99
	offset := int(math.Round(float64(base) * amplitude * wave / 100))
	bound := base * limit / 100
	return min(high, base+bound, max(low, base-bound, base+offset))
}

func (t phoneTiming) waitBeforeMove(ctx context.Context, index int, curve timingCurve) error {
	if index == 0 || t.pauseMS == 0 || ctx.Err() != nil {
		return ctx.Err()
	}
	delay := curve.sample(index-1, t.pauseMS, t.jitterLimit, 0, maxPauseMS)
	select {
	case <-ctx.Done():
	case <-time.After(time.Duration(delay) * time.Millisecond):
	}
	return ctx.Err()
}

func (s *studio) timingControls() []ui.View {
	budget := slider(5, 1200, 5, int(s.timing.budget/(100*time.Millisecond)), func(tenths int) {
		s.timing.budget = time.Duration(tenths) * 100 * time.Millisecond
		s.seconds = strconv.FormatFloat(s.timing.budget.Seconds(), 'f', 1, 64)
		s.app.RequestUpdate()
	})
	field := ui.TextInput().Text(s.seconds).MinSize(62, 34).MaxWidth(62).Padding(6).OnText(func(value string) {
		s.seconds = value
		if duration, ok := parseBudget(value); ok {
			s.timing.budget = duration
			s.app.RequestUpdate()
		}
	})
	index := s.timing.nearest()
	control := slider(0, len(paces)-1, 1, index, func(i int) {
		s.timing.pace = paces[i]
		s.app.RequestUpdate()
	})
	caption := "微调"
	if s.fineTune {
		caption = "收起"
	}
	toggle := ui.Button().Content(ui.Label(caption).Style("accent")).Style("tool").Padding(6).OnClick(func() {
		s.fineTune = !s.fineTune
		s.app.RequestUpdate()
	})
	summary := fmt.Sprintf("拖拽 %d ms  ·  等待 %d ms  ·  扰动 ≤ %d%%", s.timing.dragMS, s.timing.pauseMS, s.timing.jitterLimit)
	if s.timing.pace != paces[index] {
		summary = "自定义  ·  " + summary
	}
	rows := []ui.View{
		row(label("搜索预算"), budget, field, label("秒")),
		row(label("执行节奏"), label("快"), control, label("慢"), toggle),
	}
	if !s.fineTune {
		return append(rows, ui.Label(summary).Style("hint"))
	}
	duration := func(title string, value *int, low, high, step int) ui.View {
		control := slider(low, high, step, *value, func(ms int) {
			*value = ms
			s.app.RequestUpdate()
		})
		return row(label(title), control, ui.Label(strconv.Itoa(*value)+" 毫秒").Style("accent"))
	}
	jitter := slider(0, 50, 1, s.timing.jitterLimit, func(percent int) {
		s.timing.jitterLimit = percent
		s.app.RequestUpdate()
	})
	amount := "关闭"
	if s.timing.jitterLimit > 0 {
		amount = "0–" + strconv.Itoa(s.timing.jitterLimit) + "%"
	}
	return append(rows,
		duration("拖拽时长", &s.timing.dragMS, minDragMS, maxDragMS, 5),
		duration("步间等待", &s.timing.pauseMS, 0, maxPauseMS, 10),
		row(label("扰动上限"), jitter, ui.Label(amount).Style("accent")),
	)
}

func parseBudget(text string) (time.Duration, bool) {
	seconds, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || !(seconds >= 0.001 && seconds <= float64((1<<63-1)/time.Second)-8) {
		return 0, false
	}
	return time.Duration(seconds * float64(time.Second)), true
}
