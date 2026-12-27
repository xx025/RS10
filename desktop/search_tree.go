package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/gui"
	"github.com/golang-gui/goui/platform/graphics"
	"github.com/golang-gui/goui/ui"
	"github.com/xx025/RS10/desktop/solver"
)

const maxBranches = 18

type searchTree struct {
	trials           int
	best             solver.RouteSample
	recent           [][]int
	paths            [][]int
	nodes            []treeNode
	started, updated time.Time
}

func (t *searchTree) add(sample solver.RouteSample) {
	t.trials = max(t.trials, sample.Trials)
	if sample.Best && sample.Score > t.best.Score {
		t.best = sample
	}
	// Keep distinct recent prefixes, and always include the best route.
	t.recent = slices.DeleteFunc(t.recent, func(path []int) bool {
		return slices.Equal(path, sample.Prefix) || slices.Equal(path, t.best.Prefix)
	})
	if !slices.Equal(sample.Prefix, t.best.Prefix) {
		t.recent = append(t.recent, sample.Prefix)
	}
	if len(t.recent) >= maxBranches {
		t.recent = t.recent[1:]
	}
	t.paths = append(t.paths[:0], t.recent...)
	if t.best.Prefix != nil {
		t.paths = append(t.paths, t.best.Prefix)
	}
	slices.SortFunc(t.paths, slices.Compare[[]int])
	t.layout(time.Now())
}

func (s *studio) background() ui.View {
	if s.help || s.budget <= 0 || s.tree.best.Score == 0 {
		return s.poster.view(s.help, nil)
	}
	caption := fmt.Sprintf("本局最高  %d 格", s.tree.best.Score)
	if s.tree.trials > 0 {
		caption += fmt.Sprintf("   ·   第 %d 轮", s.tree.trials)
	}
	score := ui.OverlayItem(ui.Label(caption).Style("score")).OnPosition(func(area, label geometry.Size, pos *geometry.Point) {
		pos.X = area.Width*0.46 - label.Width/2
		pos.Y = area.Height*0.15 - label.Height/2
	})
	return ui.Overlay(s.poster.view(false, &s.tree), score)
}

// Each prefix keeps its position when nearby routes enter or leave the sample.
type treeNode struct {
	prefix     [10]int
	parent     int
	from, to   geometry.Point
	best, leaf bool
}

func (n treeNode) position(progress float32) geometry.Point {
	return geometry.Point{X: n.from.X + (n.to.X-n.from.X)*progress, Y: n.from.Y + (n.to.Y-n.from.Y)*progress}
}

func (t *searchTree) progress(now time.Time) float32 {
	u := max(0, min(1, float32(now.Sub(t.updated).Seconds()/0.32)))
	return 1 - (1-u)*(1-u)*(1-u)
}

func (t *searchTree) layout(now time.Time) {
	if t.started.IsZero() {
		t.started = now
	}
	previous := make(map[[10]int]geometry.Point, len(t.nodes))
	progress := t.progress(now)
	for _, node := range t.nodes {
		previous[node.prefix] = node.position(progress)
	}
	t.updated = now
	t.nodes = t.nodes[:0]
	root := geometry.Point{X: 0.46, Y: 0.21}
	t.nodes = append(t.nodes, treeNode{from: root, to: root, best: true})
	// Sorted routes with a common prefix occupy contiguous leaves.
	var branch func(parent, depth, first, end int)
	branch = func(parent, depth, first, end int) {
		for i := first; i < end; {
			path := t.paths[i]
			if depth >= len(path) {
				i++
				continue
			}
			j := i + 1
			for j < end && t.paths[j][depth] == path[depth] {
				j++
			}
			lane := float32(i+j)/float32(len(t.paths)) - 1
			u := float32(depth+1) / 10
			spread := u * (1.7 - 0.7*u)
			target := geometry.Point{
				X: root.X + 0.30*lane*spread - 0.04*u,
				Y: root.Y + u*(0.49-0.13*lane*lane),
			}
			prefix := t.nodes[parent].prefix
			prefix[depth] = path[depth] + 1
			from, ok := previous[prefix]
			if !ok {
				from = t.nodes[parent].from
			}
			best := t.nodes[parent].best && depth < len(t.best.Prefix) && path[depth] == t.best.Prefix[depth]
			index := len(t.nodes)
			t.nodes = append(t.nodes, treeNode{prefix: prefix, parent: parent, from: from, to: target, best: best, leaf: len(t.paths[j-1]) == depth+1})
			branch(index, depth+1, i, j)
			i = j
		}
	}
	branch(0, 0, 0, len(t.paths))
}

func (t *searchTree) draw(p gui.Painter, size geometry.Size) {
	now := time.Now()
	progress := t.progress(now)
	seconds := now.Sub(t.started).Seconds()
	points := make([]geometry.Point, len(t.nodes))
	var violet, gold graphics.Path
	var trail []geometry.Point
	for i, node := range t.nodes {
		pos := node.position(progress)
		sway := float32(math.Sin(seconds*1.6 + float64(pos.Y)*8 + float64(pos.X)*5))
		pt := geometry.Point{X: pos.X*size.Width + (pos.Y-0.21)*12*sway, Y: pos.Y * size.Height}
		points[i] = pt
		if node.best {
			trail = append(trail, pt)
		}
		if i == 0 {
			continue
		}
		parent := points[node.parent]
		dx, dy := pt.X-parent.X, pt.Y-parent.Y
		path := &violet
		if node.best {
			path = &gold
		}
		*path = path.MoveTo(parent.X, parent.Y).BezierTo(parent.X+dx*0.18, parent.Y+dy*0.46, pt.X-dx*0.18, pt.Y-dy*0.46, pt.X, pt.Y)
	}
	if len(trail) < 2 {
		return
	}
	root := points[0]
	if len(points) > len(trail) {
		p.DrawPath(violet, 4, graphics.RGBA(133, 70, 255, 25))
		p.DrawPath(violet, 1.25, graphics.LinearGradient{Start: root, End: geometry.Point{X: root.X, Y: size.Height * 0.7}, StartColor: graphics.RGBA(225, 194, 255, 165), EndColor: graphics.RGBA(139, 117, 255, 74)})
	}
	p.DrawPath(gold, 8, graphics.RGBA(255, 165, 59, 30))
	p.DrawPath(gold, 3.5, graphics.RGBA(255, 195, 60, 80))
	p.DrawPath(gold, 1.6, graphics.RGBA(255, 239, 166, 235))
	for i, node := range t.nodes {
		pt := points[i]
		if node.best {
			radius := float32(2.4)
			if i == 0 || node.leaf {
				radius = 5
			}
			spark(p, pt, radius)
		} else if node.leaf {
			p.FillEllipse(pt, 5, 5, graphics.RGBA(155, 105, 255, 55))
			p.FillEllipse(pt, 2, 2, graphics.RGBA(217, 195, 255, 185))
		} else {
			p.FillEllipse(pt, 1.4, 1.4, graphics.RGBA(216, 192, 255, 115))
		}
	}
	// Follow the same cubic as the gold branch.
	phase := float32(math.Mod(seconds*0.54, 1)) * float32(len(trail)-1)
	index := min(int(phase), len(trail)-2)
	a, b := trail[index], trail[index+1]
	u := phase - float32(index)
	ease := func(k float32) float32 { return u*u*(3-2*u) + 3*k*u*(1-u)*(1-2*u) }
	spark(p, geometry.Point{X: a.X + (b.X-a.X)*ease(0.18), Y: a.Y + (b.Y-a.Y)*ease(0.46)}, 4)
	ring := float32(12 + 1.6*math.Sin(seconds*3))
	p.DrawEllipse(root, ring, ring, 1, graphics.RGBA(255, 223, 144, 147))
}

func spark(p gui.Painter, pt geometry.Point, r float32) {
	p.FillEllipse(pt, 2*r, 2*r, graphics.RGBA(255, 178, 42, 44))
	p.FillEllipse(pt, r, r, graphics.RGBA(255, 219, 90, 210))
	p.FillEllipse(pt, r*0.55, r*0.55, graphics.RGBA(255, 254, 227, 245))
	if r >= 4 {
		p.FillEllipse(pt, 0.8, 3*r, graphics.RGBA(255, 244, 186, 210))
		p.FillEllipse(pt, 2*r, 0.8, graphics.RGBA(255, 244, 186, 210))
	}
}
