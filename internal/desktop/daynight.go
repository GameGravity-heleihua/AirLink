package desktop

import (
	"airlink/internal/cast"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 日夜配色与材质彼此独立。用 MyGo 的主题颜色让现有控件原地更新，
// 避免重建二维码、曲线历史、键盘焦点和投屏会话。
func tones(day, night string) s.Color {
	return s.LightDark(s.Hex(day), s.Hex(night))
}

var (
	canvas         = tones("#FFFFFF", "#0D1424")
	ink            = tones("#14203B", "#F2F6FF")
	body           = tones("#344561", "#D2DFF4")
	muted          = tones("#4C5F7A", "#B1C3DE")
	rule           = tones("#E4EAF3", "#354663")
	blue           = tones("#255DF4", "#8AB9FF")
	primary        = tones("#255DF4", "#2661EA")
	ice            = tones("#EEF4FF", "#213D68")
	quiet          = tones("#F3F6FB", "#1E2B42")
	hover          = tones("#F3F6FB", "#2B3C57")
	green          = tones("#10B58C", "#47D9B2")
	brick          = tones("#C94545", "#FF9B9F")
	teal           = tones("#03977E", "#55E4C8")
	danger         = tones("#E43F56", "#FF647C")
	amber          = tones("#874500", "#FFD190")
	honey          = tones("#FFF0D5", "#50381E")
	successText    = tones("#006752", "#7CE9CC")
	successFill    = tones("#D8F7EC", "#10463F")
	sidePanel      = tones("#F3F7FF", "#17243B")
	lifted         = tones("#FFFFFF", "#243753")
	liftedHover    = tones("#E4EEFF", "#314968")
	frameHover     = tones("#3757961F", "#C0D7FF24")
	framePress     = tones("#37579633", "#C0D7FF3D")
	toolbarHover   = tones("#FFFFFF52", "#C0D7FF26")
	toolbarDivider = tones("#15305530", "#D2E0FF3D")
	dialogPanel    = tones("#FFFFFF", "#152035")
	dialogDim      = tones("#0C162C5C", "#03091799")
	glassDim       = tones("#0C1E483D", "#03091780")
	rail           = tones("#EAF0F8", "#0D192D")
	railGlass      = tones("#5A75AE21", "#020C20A3")
	thumbFill      = tones("#FFFFFF", "#304C72")
	thumbGlass     = tones("#FFFFFFF0", "#315482ED")
	selectedText   = tones("#114FCF", "#E3F1FF")
	switchOff      = tones("#B4C1D5", "#526783")
	moonIcon       = glyph(`<path d="M20.8 14.4A9.3 9.3 0 0 1 9.6 3.2a9.1 9.1 0 1 0 11.2 11.2Z"/><path d="M16.5 2.8v5.4M13.8 5.5h5.4"/>`)
	classicIcon    = glyph(`<rect x="3" y="4" width="18" height="16" rx="4"/><path d="M9 4v16"/>`)
)

func desktopTheme(night bool) *ui.Theme {
	t := ui.LightTheme()
	if night {
		t = ui.DarkTheme()
	}
	t.Background = s.Transparent
	t.Accent = t.Resolve(primary)
	t.AccentHover = s.Hex("#1449CC")
	t.AccentPressed = s.Hex("#113DB9")
	t.AccentText = white
	t.Text = t.Resolve(ink)
	t.TextMuted = t.Resolve(muted)
	t.Surface = t.Resolve(quiet)
	t.SurfaceHover = t.Resolve(hover)
	t.SurfacePressed = t.Resolve(rule)
	t.Border = t.Resolve(rule)
	t.Focus = t.Resolve(blue)
	t.Radius = inputRadius
	return t
}

func (d *Desktop) loadPreferences(path string) {
	d.prefsFile = path
	p := cast.LoadPreferences(path)
	d.saved = p.Profile
	d.savedAppearance = 0
	if p.LiquidGlass {
		d.savedAppearance = 1
	}
	d.appearance.Set(d.savedAppearance)
	d.setNight(p.NightMode)
}

func (d *Desktop) setNight(night bool) {
	d.night.Set(night)
	d.engine.Theme.SetNight(night)
}

// 只保存已确认的外观和画质。投屏时的临时回退或待生效选项不应被这里改写。
func (d *Desktop) toggleNight() {
	night := !d.night.Peek()
	d.setNight(night)
	err := cast.SavePreferences(d.prefsFile, cast.Preferences{
		Profile: d.saved, LiquidGlass: d.savedAppearance == 1, NightMode: night,
	})
	d.nightSaveIssue.Set(err != nil)
}

func (d *Desktop) modeButton() {
	next := func() string {
		if d.night.Get() {
			return "日间模式"
		}
		return "夜间模式"
	}
	d.material(ui.ButtonBase().Label(func() string { return "切换到" + next() }).
		Tooltip(func() string { return "切换到" + next() + "，自动保存" }), toolGlass).
		Style(flat, feedback, s.Width(116), s.Height(42), s.Gap(7), s.Padding(0, 12), s.Background(quiet),
			s.When(d.liquid, glassControl), s.Hover(s.Background(liftedHover)), s.Pressed(s.Scale(.96)),
			s.FocusVisible(s.BorderColor(blue), s.BorderWidth(2))).OnClick(d.toggleNight).Children(func() {
		ui.Show(d.night.Get, func() {
			ui.Icon(sunIcon).Style(s.Width(20), s.Height(20), s.TextColor(s.Hex("#FFD479")))
		}, func() {
			ui.Icon(moonIcon).Style(s.Width(20), s.Height(20), s.TextColor(s.Hex("#3059B5")))
		})
		ui.Text(next).Style(s.NoWrap(true), s.FontSize(15), s.FontWeight(s.Semibold))
	})
}
