package desktop

import (
	"airlink/internal/brand"
	"airlink/licenses"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const Version = "1.8.0"
const MobileVersion = "1.4.0"

var aboutIcon = glyph(`<circle cx="12" cy="12" r="9.3"/><path d="M12 11v6M12 7h.01" stroke-width="2.4"/>`)

type credit struct {
	name, author, license, file string
}

var credits = []credit{
	{"MyGo", "MyGo contributors", "MIT", "MyGo.txt"},
	{"scrcpy", "Genymobile · Romain Vimont", "Apache 2.0", "scrcpy-android.txt"},
	{"ZXing", "ZXing 项目贡献者", "Apache 2.0", "ZXing.txt"},
	{"SDL3", "Sam Lantinga 及 SDL 贡献者", "zlib", "SDL3.txt"},
	{"FFmpeg", "FFmpeg 开发团队", "LGPL 2.1+", "FFmpeg-COPYING.LGPLv2.1.txt"},
	{"libusb", "libusb 项目贡献者", "LGPL 2.1+", "libusb.txt"},
	{"Android ADB", "Android 开源项目", "Apache 2.0", "adb.txt"},
	{"go-qrcode", "Tom Harwood", "MIT", "go-qrcode.txt"},
	{"Go", "The Go Authors", "BSD 3-Clause", "Go.txt"},
	{"x/sys", "The Go Authors", "BSD 3-Clause", "go-sys.txt"},
	{"x/text", "The Go Authors", "BSD 3-Clause", "go-text.txt"},
	{"purego", "Ebitengine 贡献者", "Apache 2.0", "purego.txt"},
	{"typesetting", "The go-text authors", "BSD / Unlicense", "typesetting.txt"},
}

func about() {
	active := ui.NewSignal(-1)
	ui.DynamicOn(active.Get, func(i int) {
		if i >= 0 {
			item := credits[i]
			ui.Row().Style(s.Gap(10)).Children(func() {
				action("返回署名", nil, s.Of(flat, s.Background(ice), s.TextColor(blue)), func() { active.Set(-1) })
				label(item.name+"  ·  "+item.license, 17, ink, s.Semibold)
			})
			data, _ := licenses.Files.ReadFile(item.file)
			ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.Padding(12, 16), s.Background(quiet), s.Radius(cardRadius)).Children(func() {
				ui.Text(strings.TrimSpace(string(data))).Style(s.FontSize(15), s.TextColor(body), s.LineHeight(1.6))
			})
			return
		}
		ui.Row().Style(s.Padding(13, 16), s.Background(ice), s.Radius(cardRadius), s.Gap(14)).Children(func() {
			ui.Image(logo).Style(s.Width(49), s.Height(49))
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Text(brand.Name).Style(s.Font(brand.WordmarkFont), s.FontSize(22), s.TextColor(ink), s.FontWeight(s.Bold), s.LetterSpacing(-.8))
				label("桌面端 v"+Version+"     ·     内置手机版 v"+MobileVersion, 15, body, s.Medium)
			})
		})
		subheading("开源项目署名", func() string { return "向下滚动查看全部 · 点击项目查看许可" })
		ui.ScrollView().Style(s.Grow(1), s.MinHeight(0), s.PaddingRight(8)).Children(func() {
			for j, item := range credits {
				ui.ButtonBase().Label(item.name+" 许可").Style(flat, s.Radius(inputRadius), s.Height(43), s.Padding(0, 12), s.Gap(10), s.Justify(s.Start)).OnClick(func() { active.Set(j) }).Children(func() {
					ui.Text(item.name).Style(s.FontSize(16), s.TextColor(ink), s.FontWeight(s.Semibold), s.Width(120))
					ui.Text(item.author).Style(s.FontSize(15), s.TextColor(body), s.Grow(1))
					label(item.license, 14, muted, s.Medium)
					icon(arrow, 17)
				})
			}
		})
	})
}
