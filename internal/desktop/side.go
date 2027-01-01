package desktop

import (
	"airlink/internal/cast"
	"airlink/internal/session"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (d *Desktop) side() {
	type key struct {
		phase session.Phase
		mode  session.Mode
	}
	ui.DynamicOn(func() key { v := d.data.Get(); return key{v.Phase, v.Mode} }, func(k key) {
		ui.Column().Style(fill, centered, s.Padding(0, 24)).Children(func() {
			switch k.phase {
			case session.Pairing:
				ui.Icon(lens).Style(s.Width(68), s.Height(68), s.TextColor(blue), s.MarginBottom(22))
				heading("用无线调试扫码")
				description("在手机开发者选项中打开无线调试\n选择「使用二维码配对设备」\n扫描左侧二维码")
				ui.Text("ADB 权限高于屏幕共享，请只授权可信电脑。\n可在手机的无线调试页面撤销授权。").Style(s.FontSize(15), s.TextAlign(s.Center), s.TextColor(muted), s.LineHeight(1.65), s.MarginTop(20))
			case session.Failed:
				heading("未能开始投屏")
				description(func() string { return d.data.Get().Note })
				ui.Box().Style(s.Height(20))
				if k.mode == session.Direct && d.data.Peek().Profile.Output(false) == cast.Computer {
					action("调整声音设置", sound, accentBtn, func() { d.openSettings(2) })
				} else if k.mode == session.Direct {
					action("试用流畅画质", bolt, accentBtn, func() { d.saveProfile(d.data.Peek().Profile.WithQuality(cast.Smooth())); d.reset() })
				} else {
					action("手动连接", networkIcon, accentBtn, func() { d.manual.Set(true) })
				}
			default:
				art := func(svg *ui.SVG) {
					ui.Image(svg).Fit(ui.Contain).Style(s.Width(s.Percent(92)), s.MaxWidth(334), s.Height(s.Percent(41)), s.MaxHeight(204), s.MarginBottom(18)).AccessHidden(true)
				}
				ui.Show(d.night.Get, func() { art(invitationNight) }, func() { art(invitationArt) })
				if k.mode == session.Direct {
					ui.Text("扫码投屏").Style(s.FontSize(36), s.FontWeight(s.Bold), s.TextColor(ink), s.LetterSpacing(-1))
					description("用手机 AirLink 扫描左侧二维码\n在手机上确认共享屏幕")
					d.material(ui.ButtonBase().Label("安装说明"), lightGlass).Style(flat, feedback, s.Pressed(s.Scale(.975)), s.When(d.liquid, glassControl), s.Gap(7), s.MarginTop(24), s.Background(lifted), s.Padding(10, 16), s.Radius(20), s.TextColor(blue), s.Hover(s.Background(liftedHover))).OnClick(func() { d.info.Set(true) }).Children(func() {
						icon(phoneIcon, 18)
						label("首次安装，请用系统相机扫码", 15, body, s.Medium)
						icon(arrow, 16)
					})
				} else {
					heading("ADB 免安装")
					description("授权后请用手机相机扫码\n保持无线调试开启，电脑可用网线")
					ui.Row().Style(s.MarginTop(22), s.Gap(10)).Children(func() {
						action("首次授权", lens, accentBtn, d.pair)
						action("手动连接", networkIcon, s.Of(flat, s.Background(lifted)), func() { d.manual.Set(true) })
					})
				}
				ui.Show(func() bool { return d.data.Get().Note != "" }, func() {
					ui.Text(func() string { return d.data.Get().Note }).Style(s.MarginTop(12), s.FontSize(15), s.TextAlign(s.Center), s.TextColor(blue))
				})
			}
		})
	})
}

func heading(title string) {
	ui.Text(title).Style(s.FontSize(29), s.FontWeight(s.Bold), s.TextColor(ink), s.LetterSpacing(-.5))
}
func description[T string | func() string](text T) {
	ui.Text(text).Style(s.TextColor(body), s.TextAlign(s.Center), s.MaxWidth(328), s.FontSize(18), s.LineHeight(1.7), s.MarginTop(12))
}
func caption(text string) { ui.Text(text).Style(s.FontSize(15), s.TextColor(body), s.LineHeight(1.65)) }
