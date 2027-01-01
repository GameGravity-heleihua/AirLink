package desktop

import (
	"airlink/internal/cast"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 共用一个滑块，文字与点击区域留在原位。按键、单击和快速改选都走同一条路径。
func (d *Desktop) selectionRail(id string, index *ui.Signal[int], labels []string, glyphs []*ui.SVG, tabs bool, changed func()) {
	height, font := 39, 15
	if tabs {
		height = 46
		font = 16
	}
	if id == "外观" {
		height = 37
	}
	if id == "曲线范围" {
		height = 34
		font = 14
	}
	wrap := ui.Box().Style(s.Height(height), s.Radius(pillRadius), s.Background(rail), s.Padding(3),
		s.When(d.liquid, s.Background(railGlass)))
	if tabs {
		d.material(wrap, glass.Glass{Tint: tones("#BFD2F64F", "#0B1B359E")})
	}
	wrap.Children(func() {
		var group ui.Element
		var part func() ui.Element
		if tabs {
			t := ui.TabsBase(index)
			group, part = t.List, t.Tab
		} else {
			a := ui.SegmentedBase(index)
			group, part = a.Group, a.Segment
		}
		if changed != nil {
			group.OnChange(changed)
		}
		group.Label(id).Style(fill, s.Align(s.Stretch)).Children(func() {
			marker := ui.Box().Label(id+"指示器").AccessHidden(true).Style(
				s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0),
				s.Width(s.Percent(100/float32(len(labels)))),
				s.Pose(func() s.Transform { return s.Transform{XPercent: 100 * float32(max(0, index.Get()))} }),
				s.When(func() bool { return index.Get() < 0 }, s.Opacity(0)), moveSelection)
			marker.Children(func() {
				thumb := ui.Box().Style(fill, s.Radius(pillRadius), s.Background(thumbFill),
					s.Shadow(s.BoxShadow{Y: 1, Blur: 4, Color: s.RGBA(22, 59, 121, .18)}),
					s.When(d.liquid, s.Background(thumbGlass)))
				if !tabs {
					d.material(thumb, glass.Glass{Tint: tones("#FFFFFF91", "#426394C7")})
				}
			})
			for i, title := range labels {
				part().Label(title).Style(centered, s.Direction(s.Horizontal), s.Grow(1), s.Width(0), s.MinWidth(0), s.Gap(6),
					s.Cursor(s.CursorPointer), s.Radius(pillRadius), s.FontSize(font), s.TextColor(body), s.FontWeight(s.Medium),
					s.Hover(s.Background(s.RGBA(58, 112, 209, .055)), s.TextColor(ink)),
					s.Checked(s.TextColor(selectedText), s.FontWeight(s.Semibold)),
					s.Pressed(s.Background(s.RGBA(16, 54, 117, .10)), s.Scale(.966)),
					s.FocusVisible(s.BorderColor(blue), s.BorderWidth(2)), feedback).Children(func() {
					if len(glyphs) > i && glyphs[i] != nil {
						icon(glyphs[i], 17)
					}
					ui.Text(title).Style(s.NoWrap(true))
				})
			}
		})
	})
}

func (f draft) tabs() {
	f.desktop.selectionRail("设置页", f.tab,
		[]string{"画面质量", "电脑解码", "声音与延迟", "连接方式", "关于软件"},
		[]*ui.SVG{screen, bolt, sound, networkIcon, aboutIcon}, true, nil)
}
func (d *Desktop) themePicker() {
	ui.Column().Style(s.Width(234)).Children(func() {
		d.selectionRail("外观", d.appearance,
			[]string{"经典", "液态玻璃"}, []*ui.SVG{classicIcon, dropIcon}, false, nil)
	})
}

func (f draft) options(title string, labels []string, chosen func(int) bool, selectItem func(int)) {
	index := ui.NewSignal(-1)
	ui.Watch(func() int {
		for i := range labels {
			if chosen(i) {
				return i
			}
		}
		return -1
	}, func(i, prev int) { index.Set(i) })
	f.desktop.selectionRail(title, index, labels, nil, false, func() {
		if i := index.Peek(); i >= 0 && i < len(labels) {
			selectItem(i)
		}
	})
}

func (f draft) toggle(field cast.Fields, title string, enabled func() bool, flip func()) {
	state := ui.NewSignal(enabled())
	ui.Watch(enabled, func(v, old bool) { state.Set(v) })
	ui.SwitchBase(state).Label(title).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Height(38),
		s.Radius(pillRadius), s.Padding(0, 6), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.RGBA(61, 109, 189, .055))),
		s.FocusVisible(s.BorderColor(blue), s.BorderWidth(2))).OnChange(flip).Children(func() {
		label(title, 16, body, s.Medium)
		ui.Box().Style(s.Width(9))
		f.badge(field)
		ui.Spacer()
		ui.Row().Style(s.Width(48), s.Height(28), s.Radius(15), s.Padding(3), s.Background(switchOff),
			s.When(state, s.Background(primary)), feedback).Children(func() {
			knob := ui.Box().Style(s.Width(22), s.Height(22), s.Radius(11), s.Background(white), s.When(state, s.X(20)),
				s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(25, 51, 88, .22)}), moveSelection)
			f.desktop.material(knob, glass.Glass{Tint: s.RGBA(255, 255, 255, .85)})
		})
	})
}
