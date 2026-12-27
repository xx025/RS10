package main

import (
	"image/color"
	"strings"

	"github.com/golang-gui/goui/core/geometry"
	"github.com/golang-gui/goui/icon/svg"
	"github.com/golang-gui/goui/layout"
	"github.com/golang-gui/goui/style"
	"github.com/golang-gui/goui/theme/modern"
	"github.com/golang-gui/goui/ui"
)

func rgb(v int) color.NRGBA {
	return color.NRGBA{R: byte(v >> 16), G: byte(v >> 8), B: byte(v), A: 255}
}

func sheet(font string) style.StyleSheet {
	yellow, paper, purple := rgb(0xffe72b), rgb(0xfff9ef), rgb(0x9250ff)
	rules := modern.Rules(modern.Options{Dark: true, FontFamily: font, FontSize: 12, AccentColor: purple})
	rules = append(rules,
		style.Name("canvas").BackgroundColor(rgb(0x100e19)),
		style.Name("glass").BackgroundColor(color.NRGBA{R: 13, G: 10, B: 29, A: 176}),
		style.Name("controls").BackgroundColor(color.NRGBA{R: 13, G: 9, B: 33, A: 194}).
			BorderColor(color.NRGBA{R: 217, G: 198, B: 255, A: 100}).BorderWidth(1).Radius(17),
		style.Name("track").BackgroundColor(rgb(0x413653)),
		style.Name("fill").BackgroundColor(yellow).Radius(2),
		style.Name("tool").BackgroundColor(color.Transparent).BorderWidth(0).Radius(5),
		style.Name("tool").State(style.Hovered).BackgroundColor(rgb(0x493071)),
		style.Name("separator").BackgroundColor(rgb(0x513878)),
		style.Name("section").BackgroundColor(color.NRGBA{R: 18, G: 12, B: 40, A: 162}).BorderColor(rgb(0x574082)).BorderWidth(1).Radius(16),
		style.Name("primary").BackgroundColor(yellow).BorderColor(rgb(0xfff38b)).BorderWidth(2).Radius(5),
		style.Name("primary").State(style.Hovered).BackgroundColor(rgb(0xfff591)),
		style.Name("primary").State(style.Pressed).BackgroundColor(rgb(0xffbb24)),
		style.Name("secondary").BackgroundColor(color.NRGBA{R: 50, G: 31, B: 86, A: 186}).BorderColor(rgb(0xa372ff)).BorderWidth(2).Radius(5),
		style.Name("secondary").State(style.Hovered).BackgroundColor(rgb(0x6336ac)),
		style.Name("secondary").State(style.Pressed).BackgroundColor(rgb(0x482683)),
		style.Name("text-input").BackgroundColor(rgb(0x241c36)).ForegroundColor(paper).BorderColor(rgb(0x7552aa)).Radius(4),
		style.Name("score").ForegroundColor(color.NRGBA{R: 255, G: 235, B: 95, A: 220}).FontSize(21).FontWeight(900),
		style.Name("heading").ForegroundColor(paper).FontSize(30).FontWeight(900),
		style.Name("shadow").ForegroundColor(purple).FontSize(30).FontWeight(900),
		style.Name("brand").ForegroundColor(yellow).FontSize(17).FontWeight(900),
		style.Name("title").ForegroundColor(paper).FontSize(15).FontWeight(800),
		style.Name("hint").ForegroundColor(rgb(0xe2daef)).FontSize(12),
		style.Name("ink").ForegroundColor(paper).FontSize(12).FontWeight(500),
		style.Name("accent").ForegroundColor(yellow).FontSize(12).FontWeight(700),
		style.Name("buttonText").ForegroundColor(paper).FontSize(13).FontWeight(700),
		style.Name("inverse").ForegroundColor(rgb(0x151021)).FontSize(14).FontWeight(900),
		style.Name("green").ForegroundColor(rgb(0x6bffc3)),
	)
	return style.Sheet(rules...)
}

var paths = map[string]string{
	"play":  "M14 2L4 14H11L10 22L20 9H13Z",
	"phone": "M7 2H17Q19 2 19 4V20Q19 22 17 22H7Q5 22 5 20V4Q5 2 7 2ZM10 18H14",
	"board": "M3 3H21V21H3ZM3 9H21M3 15H21M9 3V21M15 3V21",
	"back":  "M20 12H4M11 5L4 12L11 19",
	"help":  "M3 12a9 9 0 1 0 18 0a9 9 0 1 0 -18 0M9 9a3 3 0 1 1 5 2.2L12 13V14M12 17V17.1",
}
var icons = map[string]*svg.Source{}

func icon(key string, size float32, ink string) ui.View {
	if icons[key] == nil {
		source, err := svg.Parse(strings.NewReader(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="none" stroke="#000" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.9" d="` + paths[key] + `"/></svg>`))
		if err != nil {
			panic(err)
		}
		icons[key] = source
	}
	return ui.Icon(icons[key]).Size(size).Style(ink)
}

func row(items ...ui.View) *ui.BoxView {
	return ui.HBox(items...).CrossAlign(layout.CrossCenter).Spacing(10).Padding(0)
}
func space() *ui.BoxView     { return ui.HBox().MainWeight(1) }
func label(s string) ui.View { return ui.Label(s).Style("ink") }
func action(text string, primary bool, click func()) *ui.ButtonView {
	bg, fg := "secondary", "buttonText"
	if primary {
		bg, fg = "primary", "inverse"
	}
	return ui.Button().Content(ui.Label(text).Style(fg)).Style(bg).Padding(9).MinSize(119, 44).OnClick(click)
}

func tool(key, tip string, click func()) *ui.ButtonView {
	return ui.Button().Content(icon(key, 19, "ink")).Style("tool").Tooltip(tip).Padding(0).MinSize(34, 34).MaxSize(34, 34).OnClick(click)
}

// The release build sets version from the desktop-vX.Y.Z tag.
var version = "dev"

const repositoryURL = "https://github.com/xx025/RS10"

func (s *studio) header() ui.View {
	brand := row(icon("board", 23, "accent"), ui.Label("强制咏唱-RS10").Style("brand"), ui.Label(version).Style("hint"))
	repo := ui.Button().Content(ui.Label("GitHub ↗").Style("accent")).Style("tool").
		Tooltip(repositoryURL).Padding(6).OnClick(func() {
		if err := s.app.OpenURL(repositoryURL); err != nil {
			s.message = "请在浏览器中打开 " + repositoryURL
			s.app.RequestUpdate()
		}
	})
	help := tool("help", "连接帮助", s.toggleHelp).Enabled(!s.busy)
	if s.help {
		help = tool("back", "返回手机连接", s.toggleHelp)
	}
	return ui.HeaderBar(row(brand, space(), repo, help)).Style("glass").Paddings(geometry.Insets{Top: 8, Bottom: 8, Left: 24, Right: 14})
}
