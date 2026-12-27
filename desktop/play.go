package main

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"time"

	"github.com/golang-gui/goui/ui"
	"github.com/xx025/RS10/desktop/device"
	"github.com/xx025/RS10/desktop/solver"
	"github.com/xx025/RS10/desktop/vision"
)

type runMode int

const (
	inspect runMode = iota
	single
	continuous
)

func (s *studio) stopPlay() {
	if s.cancelPlay != nil {
		s.cancelPlay()
		s.message = "正在停止…"
		s.app.RequestUpdate()
	}
}

func (s *studio) playButtons() []ui.View {
	if s.cancelPlay != nil {
		return []ui.View{action("停止执行", true, s.stopPlay)}
	}
	return []ui.View{
		row(action("自动开始", true, func() { s.play(continuous) }).Content(row(icon("play", 23, "inverse"), ui.Label("自动开始").Style("inverse"))).MinSize(190, 56),
			action("单步执行", false, func() { s.play(single) }),
			action("仅识别", false, func() { s.play(inspect) })).Enabled(!s.busy),
	}
}

func formatBoard(board solver.Board) string {
	var text strings.Builder
	for i, digit := range board {
		switch {
		case i > 0 && i%solver.Width == 0:
			text.WriteByte('\n')
		case i > 0:
			text.WriteString("   ")
		}
		if digit == 0 {
			text.WriteRune('·')
		} else {
			text.WriteByte('0' + digit)
		}
	}
	return text.String()
}

func (s *studio) play(mode runMode) {
	if s.busy || len(s.devices) == 0 {
		return
	}
	engine := s.engine
	timing := s.timing
	if mode != inspect {
		if s.coreError != nil {
			s.message = s.coreError.Error()
			s.app.RequestUpdate()
			return
		}
		budget, ok := parseBudget(s.seconds)
		if !ok {
			s.message = "请输入有效秒数，最小 0.001 秒。"
			s.app.RequestUpdate()
			return
		}
		timing.budget = budget
	}
	serial := s.devices[s.selected]
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelPlay = cancel
	s.beginWait()
	s.message = "正在获取手机画面"
	s.clearBoard()
	s.app.RequestUpdate()
	progress := func(p phoneProgress) {
		s.app.Post(func() {
			if ctx.Err() != nil {
				return
			}
			if p.sample != nil {
				s.tree.add(*p.sample)
				s.app.RequestUpdate()
				return
			}
			s.message = p.status
			if p.budget > 0 {
				s.started = time.Now()
			}
			s.budget = p.budget
			s.done, s.total, s.unit = p.done, p.total, p.unit
			if p.img != nil {
				s.shot = p.img
			}
			if p.board != (solver.Board{}) {
				s.digits = formatBoard(p.board)
				s.showDigits = mode == inspect
			}
			s.app.RequestUpdate()
		})
	}
	go func() {
		status, err := runPhone(ctx, serial, mode, timing, engine, progress)
		s.app.Post(func() {
			if ctx.Err() != nil {
				status = "已停止，请重新识别当前棋盘。"
			} else if err != nil {
				status = err.Error()
			}
			cancel()
			s.cancelPlay = nil
			s.endWait()
			s.message = status
			s.app.RequestUpdate()
		})
	}()
}

type phoneProgress struct {
	sample      *solver.RouteSample
	status      string
	img         image.Image
	board       solver.Board
	budget      time.Duration
	done, total int
	unit        string
}

func runPhone(ctx context.Context, serial string, mode runMode, timing phoneTiming, engine solver.Engine, progress func(phoneProgress)) (string, error) {
	window, err := device.GameWindow(ctx, serial)
	if err != nil {
		return "", err
	}
	img, err := device.Frame(ctx, serial)
	if err != nil {
		return "", err
	}
	progress(phoneProgress{status: "正在识别棋盘数字", img: img})
	grid, err := vision.ReadWithProgress(ctx, img, func(done, total int) {
		if done == total {
			progress(phoneProgress{status: "正在校验同盘数字"})
			return
		}
		progress(phoneProgress{status: "正在识别棋盘数字", done: done, total: total, unit: "格"})
	})
	if err != nil {
		return "", err
	}
	if grid.Board == (solver.Board{}) {
		return "", errors.New("当前棋盘没有数字。")
	}

	progress(phoneProgress{status: "识别完成", board: grid.Board})
	if mode == inspect {
		return "识别完成，右侧可切换数字和原图。", nil
	}
	progress(phoneProgress{status: "规划中 · " + engine.Label(), budget: timing.budget})
	plan, err := engine.Plan(ctx, grid.Board, timing.budget, func(sample solver.RouteSample) {
		progress(phoneProgress{sample: &sample})
	})
	if err != nil {
		return "", err
	}
	if len(plan.Moves) == 0 {
		return "当前棋盘没有可消除的矩形。", nil
	}
	expected := plan.Score
	if mode == single {
		plan.Moves = plan.Moves[:1]
		board := grid.Board
		expected = board.Clear(plan.Moves[0])
	}
	dragCurve, pauseCurve := newTimingCurve(), newTimingCurve()
	start := time.Now()
	for i, m := range plan.Moves {
		if err := timing.waitBeforeMove(ctx, i, pauseCurve); err != nil {
			return "", err
		}
		progress(phoneProgress{status: fmt.Sprintf("正在执行 · 预计消除 %d 格", expected), done: i, unit: "步", total: len(plan.Moves)})
		dragMS := dragCurve.sample(i, timing.dragMS, timing.jitterLimit, minDragMS, maxDragMS)
		if err := device.Drag(ctx, serial, window, grid.Center(m.From), grid.Center(m.To), dragMS); err != nil {
			return "", fmt.Errorf("第 %d 步停止，%w", i+1, err)
		}
	}
	return fmt.Sprintf("已发送 %d 步，耗时 %.1f 秒，预计消除 %d 格。", len(plan.Moves), time.Since(start).Seconds(), expected), nil
}

func (s *studio) engineMenu() ui.View {
	if s.coreError != nil {
		return label(s.coreError.Error())
	}
	var native, python, cuda []*ui.MenuItemDecl
	item := func(engine solver.Engine) *ui.MenuItemDecl {
		return ui.MenuItem(engine.Strategy.Name, func() {
			s.engine = engine
			s.app.RequestUpdate()
		})
	}
	for _, strategy := range s.engines {
		engine := solver.Engine{Strategy: strategy}
		if strategy.Native {
			native = append(native, item(engine))
		} else {
			python = append(python, item(engine))
		}
		if strategy.CUDA {
			engine.GPU = true
			cuda = append(cuda, item(engine))
		}
	}
	groups := []*ui.MenuItemDecl{}
	for _, group := range []struct {
		title string
		items []*ui.MenuItemDecl
	}{
		{"原生 CPU", native}, {"CUDA", cuda}, {"Python CPU", python},
	} {
		if len(group.items) > 0 {
			groups = append(groups, ui.MenuItem(group.title).Submenu(group.items...))
		}
	}
	return row(label("求解算法"), ui.MenuButton(s.engine.Label()).Menu(groups...).Padding(6).MinWidth(178))
}
