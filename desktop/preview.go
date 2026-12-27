package main

import (
	"context"
	"image"
	"sync/atomic"

	"github.com/golang-gui/goui/ui"
	"github.com/xx025/RS10/desktop/device"
)

func (s *studio) stopPreview() {
	s.forwardAudio = false
	s.stopAudio()
	if s.control != nil {
		s.control.Release()
		s.control = nil
	}
	s.screen = image.Point{}
	if s.cancelPreview != nil {
		s.cancelPreview()
		s.cancelPreview = nil
	}
	s.frame = nil
	s.previewError = ""
}

func (s *studio) togglePreview() {
	if s.cancelPreview != nil {
		s.stopPreview()
		s.app.RequestUpdate()
		return
	}
	if len(s.devices) == 0 {
		return
	}
	serial := s.devices[s.selected]
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelPreview = cancel
	s.previewError = ""
	s.showDigits = false
	s.forwardAudio = true
	s.startAudio()
	s.app.RequestUpdate()
	go func() {
		err := device.Control(ctx, serial, func(c *device.Controller) {
			s.app.Post(func() {
				if ctx.Err() == nil {
					s.control = c
					s.app.RequestUpdate()
				}
			})
		})
		s.app.Post(func() {
			if ctx.Err() != nil {
				return
			}
			s.control = nil
			if err != nil {
				s.previewError = "鼠标控制连接失败，请检查 scrcpy 和 ADB 后重新开启预览。"
			}
			s.app.RequestUpdate()
		})
	}()
	go func() {
		// Keep at most one frame queued when the UI is busy.
		var pending atomic.Bool
		err := device.Preview(ctx, serial, func(img image.Image, screen image.Point) {
			if !pending.CompareAndSwap(false, true) {
				return
			}
			s.app.Post(func() {
				defer pending.Store(false)
				if ctx.Err() == nil {
					s.frame = img
					s.screen = screen
					s.app.RequestUpdate()
				}
			})
		})
		s.app.Post(func() {
			if ctx.Err() != nil {
				return
			}
			s.stopPreview()
			if err != nil {
				s.previewError = err.Error()
			}
			s.app.RequestUpdate()
		})
	}()
}

func (s *studio) previewButton() ui.View {
	caption := "实时预览"
	if s.cancelPreview != nil {
		caption = "关闭预览"
	}
	return action(caption, false, s.togglePreview).MinSize(105, 40)
}

func (s *studio) stopAudio() {
	if s.cancelAudio != nil {
		s.cancelAudio()
		s.cancelAudio = nil
	}
	s.audioError = ""
}

func (s *studio) audioButton() ui.View {
	caption := "转发声音"
	if s.cancelAudio != nil {
		caption = "停止转发"
	}
	return ui.Button().Content(ui.Label(caption).Style("accent")).Style("tool").Padding(6).OnClick(s.toggleAudio)
}

func (s *studio) toggleAudio() {
	s.forwardAudio = s.cancelAudio == nil
	if !s.forwardAudio {
		s.stopAudio()
		s.app.RequestUpdate()
		return
	}
	s.startAudio()
}

func (s *studio) startAudio() {
	if !s.forwardAudio || s.cancelAudio != nil || s.cancelPreview == nil || len(s.devices) == 0 || s.mirroring {
		return
	}
	serial := s.devices[s.selected]
	ctx, cancel := context.WithCancel(context.Background())
	s.cancelAudio = cancel
	s.audioError = ""
	s.app.RequestUpdate()
	go func() {
		err := device.Audio(ctx, serial)
		s.app.Post(func() {
			if ctx.Err() != nil {
				return
			}
			s.stopAudio()
			if err != nil {
				s.audioError = "声音转发失败，请检查手机和电脑的音频输出。"
			}
			s.app.RequestUpdate()
		})
	}()
}
