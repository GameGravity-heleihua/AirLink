package desktop

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/sys/windows"
)

// 相邻的圆角从外到内递减。分段选项的滑块与底槽共用圆心。
const (
	windowRadius = 26
	panelRadius  = 30
	cardRadius   = 20
	inputRadius  = 16
	pillRadius   = 24
)

type windowActions interface {
	Minimize()
	ToggleMaximize()
	Close()
}

// 保留系统的贴靠与调整大小操作。在 Windows 10 上让 MyGo 连同弹层一起裁剪，
// Windows 11 使用系统合成器提供的圆角、阴影和贴靠菜单。
func (d *Desktop) NewWindow(title string) *mygo.Window {
	nativeCorners := windows.RtlGetVersion().BuildNumber >= 22000
	options := mygo.WindowOptions{
		Title: title, Width: 940, Height: 638, MinWidth: 864, MinHeight: 592,
		AutoHideMenuBar: true, Content: ui.View(d.View),
		CornerRadius: windowRadius,
	}
	if nativeCorners {
		options.TitleBarStyle = mygo.TitleBarHidden
		options.HideWindowButtons = true
		options.BackgroundColor = "#FFFFFF"
		if d.night.Peek() {
			options.BackgroundColor = "#0D1424"
		}
	} else {
		options.Frameless = true
		options.Transparent = true
		options.DisableShadow = true
	}
	d.nativeFrame = true
	w := mygo.NewWindow(options)
	d.window = w
	update := func() { w.Update(func() { d.maximized.Set(w.IsMaximized()) }) }
	w.OnMaximize(update)
	w.OnUnmaximize(update)
	w.OnRestore(update)
	update()
	return w
}

var (
	minimizeIcon = glyph(`<path d="M5 12h14"/>`)
	maximizeIcon = glyph(`<rect x="5" y="5" width="14" height="14" rx="3.6"/>`)
	restoreIcon  = glyph(`<rect x="3.8" y="7.8" width="12.4" height="12.4" rx="3"/><path d="M8 5.2q.8-1.5 2.8-1.5h6.3q3.1 0 3.1 3.1v6.4q0 2-1.6 2.7"/>`)
	closeIcon    = glyph(`<path d="m5.5 5.5 13 13m0-13-13 13"/>`)
)

// 标题栏按钮包含完整键盘焦点和无障碍名称，按下、悬停时仍保持圆形。
func (d *Desktop) windowButtons() {
	button := func(title string, symbol *ui.SVG, maximize, closeButton bool, fn func(windowActions)) {
		b := ui.ButtonBase().Label(title).Tooltip(title).Style(centered, feedback, s.Width(36), s.Height(36), s.Radius(18), s.TextColor(body),
			s.Cursor(s.CursorPointer), s.Hover(s.Background(frameHover), s.TextColor(ink)),
			s.Pressed(s.Background(framePress), s.Scale(.93)), s.FocusVisible(s.BorderWidth(2), s.BorderColor(blue)))
		if maximize {
			b.MaximizeButton()
		}
		if closeButton {
			b.Style(s.Hover(s.Background(s.Hex("#D92E47")), s.TextColor(white)), s.Pressed(s.Background(s.Hex("#B52038")), s.TextColor(white)))
		}
		b.OnClick(func() {
			if d.window != nil {
				fn(d.window)
			}
		}).Children(func() { icon(symbol, 19) })
	}
	ui.Row().Style(s.Gap(3), s.MarginLeft(10)).Children(func() {
		button("最小化窗口", minimizeIcon, false, false, func(w windowActions) { w.Minimize() })
		ui.Show(d.maximized.Get, func() {
			button("还原窗口", restoreIcon, true, false, func(w windowActions) { w.ToggleMaximize() })
		}, func() {
			button("最大化窗口", maximizeIcon, true, false, func(w windowActions) { w.ToggleMaximize() })
		})
		button("关闭窗口", closeIcon, false, true, func(w windowActions) { w.Close() })
	})
}
