package device

import (
	"context"
	"errors"
	"github.com/godbus/dbus/v5"
	"image"
	"image/png"
	"net/url"
	"os"
	"os/exec"
	"time"
)

const Delay = 0
const Hint = "在系统截图工具中选择微信窗口或棋盘区域。"
const Button = "选择截图区域"

func configure(cmd *exec.Cmd) {}

func Foreground() (image.Image, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, errors.New("无法连接 Linux 桌面会话。")
	}
	defer conn.Close()
	signals := make(chan *dbus.Signal, 8)
	conn.Signal(signals)
	defer conn.RemoveSignal(signals)
	if err := conn.AddMatchSignal(dbus.WithMatchSender("org.freedesktop.portal.Desktop"), dbus.WithMatchInterface("org.freedesktop.portal.Request"), dbus.WithMatchMember("Response")); err != nil {
		return nil, errors.New("无法订阅系统截图结果。")
	}
	portal := conn.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop")
	var handle dbus.ObjectPath
	options := map[string]dbus.Variant{"interactive": dbus.MakeVariant(true)}
	if err := portal.CallWithContext(ctx, "org.freedesktop.portal.Screenshot.Screenshot", 0, "", options).Store(&handle); err != nil {
		return nil, errors.New("请检查桌面截图服务 xdg-desktop-portal。")
	}
	for {
		select {
		case <-ctx.Done():
			conn.Object("org.freedesktop.portal.Desktop", handle).Call("org.freedesktop.portal.Request.Close", dbus.FlagNoReplyExpected)
			return nil, errors.New("等待截图超时。")
		case sig, ok := <-signals:
			if !ok {
				return nil, errors.New("截图服务已关闭。")
			}
			if sig.Path != handle {
				continue
			}
			var code uint32
			var result map[string]dbus.Variant
			if dbus.Store(sig.Body, &code, &result) != nil || code != 0 {
				return nil, errors.New("截图已取消或权限不足。")
			}
			raw, _ := result["uri"].Value().(string)
			path, err := url.Parse(raw)
			if err != nil || path.Scheme != "file" || path.Host != "" {
				return nil, errors.New("截图地址无效。")
			}
			f, err := os.Open(path.Path)
			if err != nil {
				return nil, errors.New("无法打开系统截图。")
			}
			defer f.Close()
			return png.Decode(f)
		}
	}
}
