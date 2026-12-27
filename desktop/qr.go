package main

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/xx025/RS10/desktop/device"
)

func (s *studio) stopQR() {
	if s.qr == nil {
		return
	}
	s.cancelQR()
	s.qr = nil
	s.endWait()
	s.message = ""
}

func (s *studio) showQR() {
	if s.busy {
		return
	}
	p, err := device.NewPairing()
	if err != nil {
		s.message = "二维码生成失败。"
		s.app.RequestUpdate()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	s.qr = p
	s.cancelQR = cancel
	s.beginWait()
	s.code = ""
	s.message = "等待手机扫码"
	s.app.RequestUpdate()
	go func() {
		defer cancel()
		ip, err := p.Wait(ctx)
		var ids []string
		index := -1
		if err == nil {
			// ADB automatically connects paired devices over the advertised TLS port.
			for range 10 {
				if ctx.Err() != nil {
					break
				}
				ids, _ = device.Devices()
				for i, id := range ids {
					host, _, _ := net.SplitHostPort(id)
					if host == ip || p.DeviceID != "" && strings.TrimSuffix(id, "._adb-tls-connect._tcp") == p.DeviceID {
						index = i
						break
					}
				}
				if index >= 0 {
					break
				}
				time.Sleep(400 * time.Millisecond)
			}
		}
		s.app.Post(func() {
			if s.qr != p {
				return
			}
			s.stopQR()
			switch {
			case errors.Is(err, context.DeadlineExceeded):
				s.message = "二维码已过期，请重新生成或使用配对码。"
			case err != nil:
				s.message = err.Error()
			case index < 0:
				s.manual = true
				s.message = "已配对，请填写无线调试主页的连接地址。"
			default:
				s.manual = false
				s.devices = ids
				s.selected = index
				s.clearBoard()
				s.message = "配对完成，请在页面顶部确认设备。"
			}
			s.app.RequestUpdate()
		})
	}()
}
