package solver

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const DefaultBudget = 8 * time.Second

func Search(board Board) (Plan, error) {
	return Live(context.Background(), board, DefaultBudget)
}

func Live(parent context.Context, board Board, budget time.Duration) (Plan, error) {
	return LiveWithProgress(parent, board, budget, nil)
}

type RouteSample struct {
	Trials int
	Best   bool
	Score  int
	Prefix []int
}

type routeStream struct {
	pending []byte
	emit    func(RouteSample)
}

func (r *routeStream) Write(data []byte) (int, error) {
	r.pending = append(r.pending, data...)
	for {
		line, rest, ok := bytes.Cut(r.pending, []byte("\n"))
		if !ok {
			if len(r.pending) > 1024 {
				r.pending = nil
			}
			return len(data), nil
		}
		r.pending = rest
		r.parse(line)
	}
}

func (r *routeStream) parse(line []byte) {
	fields := bytes.Fields(line)
	if len(fields) < 4 || len(fields) > 14 || string(fields[0]) != "route" {
		return
	}
	flag := string(fields[1])
	score, err := strconv.Atoi(string(fields[2]))
	if err != nil || score < 0 || score > len(Board{}) || (flag != "0" && flag != "1") {
		return
	}
	sample := RouteSample{Best: flag == "1", Score: score}
	prefix := fields[3:]
	if count, ok := bytes.CutPrefix(prefix[0], []byte("trials=")); ok {
		sample.Trials, err = strconv.Atoi(string(count))
		if err != nil || sample.Trials < 0 {
			return
		}
		prefix = prefix[1:]
	}
	if len(prefix) == 0 || len(prefix) > 10 {
		return
	}
	for _, field := range prefix {
		id, err := strconv.Atoi(string(field))
		if err != nil || id < 0 || id >= 7320 {
			return
		}
		sample.Prefix = append(sample.Prefix, id)
	}
	r.emit(sample)
}

func LiveWithProgress(parent context.Context, board Board, budget time.Duration, emit func(RouteSample)) (Plan, error) {
	entries, err := Catalog()
	if err != nil {
		return Plan{}, err
	}
	return (Engine{Strategy: entries[0]}).Plan(parent, board, budget, emit)
}

func (e Engine) Plan(parent context.Context, board Board, budget time.Duration, emit func(RouteSample)) (Plan, error) {
	if budget <= 0 {
		return Plan{}, errors.New("搜索预算必须大于零。")
	}
	exe, err := os.Executable()
	if err != nil {
		return Plan{}, err
	}
	overhead := 7 * time.Second
	if e.python() {
		// Allow cold imports and JIT compilation outside the search budget.
		overhead = 90 * time.Second
	}
	if budget > time.Duration(1<<63-1)-overhead {
		return Plan{}, errors.New("搜索预算过大。")
	}
	ctx, cancel := context.WithTimeout(parent, budget+overhead)
	defer cancel()
	cmd, err := e.command(ctx, filepath.Dir(exe), budget)
	if err != nil {
		return Plan{}, err
	}
	var input bytes.Buffer
	for _, cell := range board {
		input.WriteByte('0' + cell)
	}
	cmd.Stdin = &input
	if emit != nil {
		cmd.Env = append(os.Environ(), "RS10_PROGRESS=1")
		cmd.Stderr = &routeStream{emit: emit}
	}
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return Plan{}, errors.New("求解核心超时。")
		}
		if ctx.Err() != nil {
			return Plan{}, ctx.Err()
		}
		return Plan{}, e.failure(err)
	}
	return replay(board, out)
}

func replay(b Board, out []byte) (Plan, error) {
	var plan Plan
	invalid := errors.New("核心返回的路线未通过回放校验。")
	for _, line := range bytes.Split(bytes.TrimSpace(out), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var top, left, bottom, right int
		if n, err := fmt.Sscan(string(line), &top, &left, &bottom, &right); err != nil || n != 4 {
			return Plan{}, invalid
		}
		found := false
		for _, m := range b.candidates(nil) {
			x1, x2 := m.From%Width, m.To%Width
			if m.From/Width == top && m.To/Width == bottom && min(x1, x2) == left && max(x1, x2) == right {
				plan.Moves = append(plan.Moves, m)
				plan.Score += b.Clear(m)
				found = true
				break
			}
		}
		if !found {
			return Plan{}, invalid
		}
	}
	if len(plan.Moves) == 0 && len(b.candidates(nil)) > 0 {
		return Plan{}, invalid
	}
	return plan, nil
}
