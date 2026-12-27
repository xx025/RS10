package solver

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

// Strategy metadata comes from the installed rs10env core.
type Strategy struct {
	ID     string
	Name   string
	Native bool
	CUDA   bool
}

type Engine struct {
	Strategy Strategy
	GPU      bool
}

func Catalog() ([]Strategy, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "core", "strategies.json"))
	if os.IsNotExist(err) {
		// A legacy single-strategy core lives beside the desktop executable.
		return []Strategy{{Name: "覆盖约束", Native: true}}, nil
	}
	var entries []Strategy
	if err != nil || json.Unmarshal(data, &entries) != nil || len(entries) == 0 {
		return nil, errors.New("无法读取 core/strategies.json，请检查核心包。")
	}
	seen := make(map[string]bool)
	for _, entry := range entries {
		if entry.ID == "" || entry.Name == "" || seen[entry.ID] {
			return nil, errors.New("核心的策略清单无效。")
		}
		seen[entry.ID] = true
	}
	return entries, nil
}

func (e Engine) Label() string {
	switch {
	case e.GPU:
		return "CUDA · " + e.Strategy.Name
	case e.Strategy.Native:
		return "CPU · " + e.Strategy.Name
	default:
		return "Python · " + e.Strategy.Name
	}
}

func (e Engine) python() bool { return e.GPU || !e.Strategy.Native }

func (e Engine) command(ctx context.Context, dir string, budget time.Duration) (*exec.Cmd, error) {
	args := []string{"--seconds", strconv.FormatFloat(budget.Seconds(), 'f', -1, 64)}
	if e.Strategy.ID != "" {
		dir = filepath.Join(dir, "core")
		args = append(args, "--strategy", e.Strategy.ID)
	}
	if !e.python() {
		binary := "rs10-core"
		if runtime.GOOS == "windows" {
			binary += ".exe"
		}
		path := filepath.Join(dir, binary)
		if _, err := os.Stat(path); err != nil {
			return nil, errors.New("找不到 rs10env 求解核心，请检查 core 目录。")
		}
		return exec.CommandContext(ctx, path, args...), nil
	}
	device := "cpu"
	if e.GPU {
		if !e.Strategy.CUDA {
			return nil, errors.New("该策略未提供 CUDA 后端。")
		}
		device = "cuda"
	}
	python := os.Getenv("RS10_PYTHON")
	if e.GPU && os.Getenv("RS10_CUDA_PYTHON") != "" {
		python = os.Getenv("RS10_CUDA_PYTHON")
	}
	if python == "" {
		local := "python-cpu"
		if e.GPU {
			local = "python-cuda"
		}
		if runtime.GOOS == "windows" {
			local += ".exe"
		}
		candidate := filepath.Join(dir, local)
		if _, err := os.Stat(candidate); err == nil {
			python = candidate
		}
	}
	if python == "" {
		python = "python3"
		if runtime.GOOS == "windows" {
			python = "python.exe"
		}
	}
	path, err := exec.LookPath(python)
	if err != nil {
		return nil, errors.New("该策略需要 Python，请配置 RS10_PYTHON 或选择原生 CPU 策略。")
	}
	script := filepath.Join(dir, "plan.py")
	if _, err = os.Stat(script); err != nil {
		return nil, errors.New("缺少 core/plan.py，请检查核心包。")
	}
	args = append([]string{"-B", script, "--device", device}, args...)
	return exec.CommandContext(ctx, path, args...), nil
}

func (e Engine) failure(err error) error {
	var exit *exec.ExitError
	if e.python() && errors.As(err, &exit) {
		switch exit.ExitCode() {
		case 3:
			return errors.New("策略依赖缺失，请检查 Python 环境中的 torch、gymnasium 和 numba。")
		case 4:
			return errors.New("CUDA 不可用，请检查显卡驱动和 PyTorch 或选择 CPU。")
		case 5:
			return errors.New("该 CUDA 策略需要 cuda-core 和 NVRTC。")
		}
	}
	return errors.New("求解失败，请检查核心版本和运行环境。")
}
