package main

import (
	"context"
	"fmt"
	"image"
	"log"
	"strings"

	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/ui"
	"github.com/xx025/RS10/desktop/device"
	"github.com/xx025/RS10/desktop/solver"
)

type studio struct {
	engines       []solver.Strategy
	engine        solver.Engine
	coreError     error
	cancelPreview context.CancelFunc
	control       *device.Controller
	screen        image.Point
	cancelAudio   context.CancelFunc
	forwardAudio  bool
	audioError    string
	frame         image.Image
	previewError  string
	poster        wallpaper
	timing        phoneTiming
	fineTune      bool
	seconds       string
	cancelPlay    context.CancelFunc
	manual        bool
	manage        bool
	qr            *device.Pairing
	cancelQR      context.CancelFunc
	app           ui.App
	help          bool
	devices       []string
	selected      int
	shot          image.Image
	message       string
	busy          bool
	digits        string
	showDigits    bool
	activity
	mirroring                   bool
	pairAddr, code, connectAddr string
}

func (s *studio) toggleHelp() {
	s.stopPreview()
	s.help = !s.help
	s.app.RequestUpdate()
}

func (s *studio) connection() string {
	id := s.devices[s.selected]
	if strings.Contains(id, "._adb-tls-connect") || strings.Contains(id, ":") {
		return "无线 ADB · " + device.DisplayID(id)
	}
	return "USB · " + device.DisplayID(id)
}

func (s *studio) clearBoard() {
	s.shot = nil
	s.digits = ""
}

func (s *studio) scan() {
	if s.busy {
		return
	}
	s.beginWait()
	s.message = "正在查找设备…"
	s.stopPreview()
	s.devices = nil
	s.clearBoard()
	s.app.RequestUpdate()
	go func() {
		ids, err := device.Devices()
		s.app.Post(func() {
			s.endWait()
			s.selected = 0
			s.devices = ids
			if len(ids) > 0 {
				s.manage = false
				s.manual = false
			}
			if err != nil {
				s.message = err.Error()
			} else {
				s.message = ""
			}
			s.app.RequestUpdate()
		})
	}()
}

func (s *studio) capture() {
	if s.busy || len(s.devices) == 0 {
		return
	}
	serial := s.devices[s.selected]
	s.message = "正在获取手机画面"
	s.clearBoard()
	s.beginWait()
	go func() {
		img, err := device.Phone(serial)
		s.app.Post(func() {
			s.endWait()
			if err != nil {
				s.message = err.Error()
			} else {
				s.shot = img
				s.message = fmt.Sprintf("画面尺寸  %d × %d", img.Bounds().Dx(), img.Bounds().Dy())
			}
			s.app.RequestUpdate()
		})
	}()
}

func (s *studio) mirror() {
	if s.mirroring || len(s.devices) == 0 {
		return
	}
	serial := s.devices[s.selected]
	s.stopAudio()
	s.mirroring = true
	s.message = "启动投屏 · " + device.DisplayID(serial)
	s.app.RequestUpdate()
	go func() {
		err := device.Mirror(serial)
		s.app.Post(func() {
			s.mirroring = false
			s.startAudio()
			if s.busy {
				s.app.RequestUpdate()
				return
			}
			if err != nil {
				s.message = err.Error()
			} else {
				s.message = "投屏已结束。"
			}
			s.app.RequestUpdate()
		})
	}()
}

func (s *studio) source() ui.View {
	var controls []ui.View
	title := "连接安卓手机"
	hint := "手机和电脑连接同一 Wi-Fi，打开开发者选项中的无线调试。"
	ready := len(s.devices) > 0 && !s.busy
	if s.cancelPlay != nil {
		title = ""
		hint = "请保持手机前台和棋盘位置不变。"
		controls = s.playButtons()
	} else if s.qr != nil {
		controls = []ui.View{ui.Label("开发者选项 → 无线调试 → 使用二维码配对设备").Style("title"), action("取消扫码", false, func() { s.stopQR(); s.app.RequestUpdate() })}
	} else {
		if len(s.devices) > 0 && !s.manage {
			title = ""
			hint = "请打开微信或抖音小游戏，执行期间保持棋盘位置不变。"
			controls = append(controls, s.playButtons()...)
			controls = append(controls, ui.VBox().MinSize(455, 1).MaxHeight(1).Style("separator"))
			controls = append(controls, s.engineMenu())
			controls = append(controls, s.timingControls()...)

		}
		if len(s.devices) == 0 || s.manage {
			other := "使用配对码"
			if s.manual {
				other = "收起手动连接"
			}
			controls = append(controls, row(action("扫码连接", true, s.showQR).Enabled(!s.busy), action(other, false, func() { s.manual = !s.manual; s.code = ""; s.app.RequestUpdate() }).Enabled(!s.busy)))
			if s.manual {
				controls = append(controls, s.fields()...)
			}
			controls = append(controls, row(action("刷新设备", false, s.scan).Enabled(!s.busy), action("连接帮助", false, s.toggleHelp).Enabled(!s.busy)))
			if len(s.devices) > 1 {
				controls = append(controls, action("切换设备", false, func() {
					s.stopPreview()
					s.selected = (s.selected + 1) % len(s.devices)
					s.clearBoard()
					s.message = "已切换设备。"
					s.app.RequestUpdate()
				}).Enabled(ready))
			}
		}
	}
	var left []ui.View
	if title != "" {
		left = append(left, headline(title))
	}
	if len(s.devices) > 0 && s.qr == nil {
		connection := row(icon("phone", 17, "green"), ui.Label(s.connection()).Style("hint"))
		if s.cancelPlay == nil {
			caption := "管理连接"
			if s.manage {
				caption = "收起连接"
			}
			connection = row(connection, ui.Button().Content(ui.Label(caption).Style("accent")).Style("tool").Padding(6).OnClick(func() { s.stopPreview(); s.manage = !s.manage; s.app.RequestUpdate() }).Enabled(!s.busy))
		}
		if s.cancelPreview != nil && !s.mirroring {
			connection = row(connection, s.audioButton())
		}
		left = append(left, connection)
	}
	if s.message == "" || s.manage || len(s.devices) == 0 {
		left = append(left, ui.Label(hint).Style("hint"))
	}
	if s.busy {
		left = append(left, s.waitView())
	} else if s.message != "" {
		left = append(left, label(s.message))
	}
	left = append(left, controls...)

	if s.audioError != "" {
		left = append(left, label(s.audioError))
	}
	if s.previewError != "" {
		left = append(left, label(s.previewError))
	}
	var preview ui.View
	var panel ui.View = space()
	img := s.shot
	if s.cancelPreview != nil {
		img = s.frame
	}

	if s.qr != nil {
		preview = ui.VBox(ui.Image(s.qr.Image).ContentSize(266, 266), label("请使用手机无线调试扫码")).Spacing(10).CrossAlign(layout.CrossCenter)
	} else if s.showDigits && s.digits != "" {
		var rows []ui.View
		for _, line := range strings.Split(s.digits, "\n") {
			rows = append(rows, ui.Label(line).Style("title"))
		}
		preview = ui.VBox(rows...).Spacing(5).CrossAlign(layout.CrossCenter)
	} else if img != nil {
		var control phoneControl
		if s.cancelPreview != nil && !s.busy && s.control != nil {
			control = s.control
		}
		panel = phoneImage(img, 85, control, s.screen)
	} else if s.cancelPreview != nil {
		preview = label("正在连接视频流…")
	}
	if preview != nil {
		panel = ui.VBox(ui.VBox(preview).CrossAlign(layout.CrossCenter).MainAlign(layout.MainCenter).MainWeight(1)).Style("section").MinWidth(296).CrossAlign(layout.CrossCenter).Padding(5)
	}
	if s.qr == nil && len(s.devices) > 0 && !s.manage {
		if s.cancelPlay != nil {
			left = append(left, s.previewButton())
		} else {
			tools := []ui.View{
				s.previewButton(),
				action("打开投屏", false, s.mirror).Enabled(!s.busy && !s.mirroring).MinSize(105, 40),
				action("获取截图", false, func() { s.stopPreview(); s.capture() }).Enabled(!s.busy).MinSize(105, 40),
			}
			if s.digits != "" {
				caption := "查看数字"
				if s.showDigits {
					caption = "查看原图"
					if s.cancelPreview != nil {
						caption = "返回预览"
					}
				}
				tools = append(tools, action(caption, false, func() {
					s.showDigits = !s.showDigits
					s.app.RequestUpdate()
				}).MinSize(105, 40))
			}
			left = append(left, row(tools...).Spacing(8))
		}
	}
	card := ui.VBox(left...).Style("controls").Spacing(10).Padding(20).CrossAlign(layout.CrossStart).MinWidth(510).MaxWidth(510)
	column := ui.VBox(card).Padding(12).MainAlign(layout.MainEnd).CrossAlign(layout.CrossStart)
	return ui.HBox(column, panel).CrossAlign(layout.CrossStretch).Spacing(24).Padding(12).MainWeight(1)
}

func (s *studio) build(app ui.App) ui.RootView {
	if s.app == nil {
		s.app = app
		app.Post(s.scan)
	}
	var body ui.View
	if !s.help {
		body = s.source()
	} else {
		body = ui.VBox(
			headline("无线 ADB 和 USB 连接"),
			label("1    Android 11 及以上点击扫码连接，在手机「开发者选项 → 无线调试」选择使用二维码配对。"),
			label("2    扫码发现失败时，选择使用配对码配对，填入弹窗地址和 6 位码，点击配对。"),
			label("3    若未自动连接，回到无线调试主页，输入主页地址并连接。两处端口通常不同。"),
			label("4    使用 USB 时打开 USB 调试，插入数据线并授权，点击刷新设备。"),
			ui.Label("实时投屏").Style("title"),
			label("「实时预览」支持左键点击、长按和拖拽，滚轮滑动，右键返回，中键回桌面。"),
			label("自动执行时暂停预览操作。「打开投屏」可使用独立窗口。"),
			label("开启预览后，声音默认转发至电脑。点「停止转发」恢复手机播放。"),
			action("返回手机连接", true, s.toggleHelp),
		).MainAlign(layout.MainCenter).CrossAlign(layout.CrossStart).Spacing(22).Padding(55).MainWeight(1)
	}
	content := ui.VBox(s.header(), body).Padding(0).Spacing(0).CrossAlign(layout.CrossStretch)
	window := ui.Window("rs10").Title("强制咏唱-RS10 "+version).Chrome(ui.WindowChromeIntegrated).Appearance(ui.WindowAppearanceDark).
		Size(1280, 760).MinSize(1140, 700).Center(true).OnDestroy(func() { s.stopPlay(); s.stopQR(); s.stopPreview(); s.poster.close(); app.Quit() }).
		Content(ui.Overlay(s.background(), ui.OverlayItem(content).Fill(true)).Style("canvas"))
	return ui.Root().StyleSheet(sheet(app.Settings().FontFamily())).Windows(window)
}
func main() {
	s := &studio{poster: loadPoster(), timing: defaultTiming(), seconds: "8"}
	s.engines, s.coreError = solver.Catalog()
	if s.coreError == nil {
		s.engine.Strategy = s.engines[0]
	}
	if err := ui.Run("com.xx025.rs10", s.build); err != nil {
		log.Fatal(err)
	}
}
