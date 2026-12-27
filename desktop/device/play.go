package device

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
)

func GameWindow(ctx context.Context, serial string) (string, error) {
	out, err := adbContext(ctx, "", "-s", serial, "shell", "dumpsys window | grep mCurrentFocus")
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if !strings.Contains(line, "mCurrentFocus=Window{") {
			continue
		}
		if strings.Contains(line, " com.tencent.mm/") || strings.Contains(line, " com.ss.android.ugc.aweme/") {
			return strings.TrimSuffix(line, "\r"), nil
		}
	}
	return "", errors.New("请在手机前台打开微信或抖音小游戏。")
}

func Drag(ctx context.Context, serial, window string, from, to image.Point, durationMS int) error {
	// Keep one command in flight so Stop never leaves a queue of gestures.
	// Compare the focused window on the handset to avoid another ADB round trip.
	if window == "" || strings.ContainsAny(window, "'\r\n") {
		return errors.New("无法校验前台窗口。")
	}
	command := fmt.Sprintf("if dumpsys window | grep -F -x '%s' >/dev/null; then input swipe %d %d %d %d %d; else echo changed; fi", window, from.X, from.Y, to.X, to.Y, durationMS)
	out, err := adbContext(ctx, "", "-s", serial, "shell", command)
	if strings.TrimSpace(string(out)) == "changed" {
		return errors.New("前台窗口已变化。")
	}
	if err != nil || len(strings.TrimSpace(string(out))) > 0 {
		return errors.New("拖拽失败，请检查手机的输入控制权限。")
	}
	return nil
}
