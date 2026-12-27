package main

import (
	"strings"
	"time"

	"github.com/golang-gui/goui/ui"
	"github.com/xx025/RS10/desktop/device"
)

func (s *studio) wireless(pair bool) {
	if s.busy {
		return
	}
	addr := strings.TrimSpace(s.connectAddr)
	code := ""
	if pair {
		addr = s.pairAddr
		code = s.code
		s.code = ""
		s.message = "正在与手机配对…"
	} else {
		s.message = "正在连接手机…"
	}
	s.beginWait()
	s.app.RequestUpdate()
	go func() {
		err := device.Wireless(addr, code, pair)
		var ids []string
		if err == nil {
			for range 4 {
				ids, _ = device.Devices()
				if len(ids) > 0 {
					break
				}
				time.Sleep(350 * time.Millisecond)
			}
		}
		s.app.Post(func() {
			s.endWait()
			if err != nil {
				s.message = err.Error()
			} else {
				s.devices = ids
				s.selected = 0
				for i, id := range ids {
					if id == addr {
						s.selected = i
					}
				}
				s.clearBoard()
				switch {
				case pair:
					s.message = "配对成功。若未自动连接，请填写主页的连接地址。"
				case len(ids) == 0:
					s.message = "等待手机上线，请稍后刷新设备。"
				default:
					s.message = "已连接，请在页面顶部核对设备。"
				}
			}
			s.app.RequestUpdate()
		})
	}()
}

func (s *studio) fields() []ui.View {
	field := func(dst *string, placeholder string, width float32) *ui.TextInputView {
		return ui.TextInput().Text(*dst).Placeholder(placeholder).Padding(9).MinSize(width, 39).
			OnText(func(text string) { *dst = text }).Enabled(!s.busy)
	}
	return []ui.View{
		ui.Label("首次配对 · 手机选择「使用配对码配对设备」").Style("title"),
		row(field(&s.pairAddr, "配对 IP:端口", 195), field(&s.code, "6 位配对码", 125).Obscured(true), action("配对", false, func() { s.wireless(true) }).Enabled(!s.busy)),
		ui.Label("无线连接 · 使用无线调试主页的 IP 和端口").Style("title"),
		row(field(&s.connectAddr, "例如 192.168.1.8:39317", 330), action("连接", true, func() { s.wireless(false) }).Enabled(!s.busy)),
	}
}
