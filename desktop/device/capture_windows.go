package device

import (
	"errors"
	"github.com/kbinani/screenshot"
	"github.com/lxn/win"
	"image"
	"os"
	"os/exec"
	"syscall"
)

func configure(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }

const Delay = 3
const Hint = "点击截图后，3 秒内切换到游戏窗口。"
const Button = "3 秒后截图"

// Foreground captures only the visible client area of the selected window.
func Foreground() (image.Image, error) {
	hwnd := win.GetForegroundWindow()
	var pid uint32
	var rect win.RECT
	var origin win.POINT
	win.GetWindowThreadProcessId(hwnd, &pid)
	if pid == 0 || pid == uint32(os.Getpid()) || !win.GetClientRect(hwnd, &rect) || !win.ClientToScreen(hwnd, &origin) || rect.Right <= 0 || rect.Bottom <= 0 {
		return nil, errors.New("请在倒计时内切换到微信小程序窗口。")
	}
	return screenshot.Capture(int(origin.X), int(origin.Y), int(rect.Right), int(rect.Bottom))
}
