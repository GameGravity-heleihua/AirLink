package desktop

import (
	"airlink/internal/brand"
	"airlink/internal/cast"
	"airlink/internal/session"
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strings"
)

func (d *Desktop) dashboard() {
	ui.Row().Style(fill, s.MaxWidth(1090), s.MaxHeight(572), s.Align(s.Stretch), s.Gap(28)).Children(func() {
		d.endPanel()
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(12), s.Padding(4, 1, 3, 0), s.When(d.liquid, readingPanel, s.Background(tones("#FFFFFFCF", "#0E1B31DE")), s.Padding(9, 18, 9, 18), s.Gap(9))).Children(func() {
			d.numbers()
			d.traffic()
			d.resources()
		})
	})
}

func (d *Desktop) endPanel() {
	ui.Column().Style(s.Width(s.Percent(31)), s.MinWidth(241), s.MaxWidth(310), s.Background(primary), s.Radius(panelRadius), s.When(d.liquid, s.Radius(31), paneShadow), s.Overflow(s.Clip), centered).Children(func() {
		d.blueBackdrop()
		ui.Row().Style(s.Position(s.Absolute), s.Top(24), s.Left(23), s.Right(23), s.TextColor(white), s.Gap(9)).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(s.Hex("#79FFCC")))
			ui.Text(func() string {
				if d.data.Get().Phase == session.Playing {
					return "正在投屏"
				}
				return "正在连接"
			}).Style(s.FontSize(16), s.FontWeight(s.Semibold))
			ui.Spacer()
			ui.Text(d.countdown).Style(s.Font("Consolas"), s.FontSize(16))
		})
		ui.Column().Style(centered, s.MarginTop(-14), s.When(func() bool { return d.data.Get().Meter.Display.Panel.Known() }, s.MarginTop(-40))).Children(func() {
			for i, n := range []int{220, 192} {
				ui.Box().Style(s.Position(s.Absolute), s.Left((160-n)/2), s.Top((160-n)/2), s.Width(n), s.Height(n), s.Radius(n/2), s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, .23)), s.Background(s.RGBA(255, 255, 255, .04+float32(i)*.055)))
			}
			d.material(ui.ButtonBase().Label("结束投屏"), lightGlass).Style(feedback, s.Pressed(s.Scale(.96)), s.Direction(s.Vertical), centered, s.Width(160), s.Height(160), s.Radius(80), s.Gap(13),
				s.Cursor(s.CursorPointer), s.Background(lifted), s.Shadow(s.BoxShadow{Y: 12, Blur: 29, Color: s.RGBA(13, 38, 128, .28)}),
				s.Hover(s.Background(tones("#FFF3F5", "#3F304A"))), s.Pressed(s.Background(tones("#FFE3E9", "#552D46")))).OnClick(d.reset).Children(func() {
				ui.Box().Style(s.Width(42), s.Height(42), s.Radius(14), s.Background(danger))
				label("结束投屏", 17, ink, s.Semibold)
			})
		})
		ui.Column().Style(s.Position(s.Absolute), s.Left(5), s.Right(5), s.Bottom(23), centered, s.Gap(6)).Children(func() {
			ui.Text(func() string {
				m := d.data.Get().Meter
				if m.Width < 1 {
					return "等待画面"
				}
				if m.Display.Panel.Known() {
					return fmt.Sprintf("投屏 %d × %d", m.Width, m.Height)
				}
				return fmt.Sprintf("%d × %d", m.Width, m.Height)
			}).Style(s.FontSize(23), s.FontWeight(s.Semibold), s.TextColor(white))
			ui.Show(func() bool { return d.data.Get().Meter.Display.Panel.Known() }, func() {
				ui.Text(func() string {
					m := d.data.Get().Meter
					if m.Width == m.Display.Panel.Width && m.Height == m.Display.Panel.Height {
						return "与手机屏幕同尺寸"
					}
					return "手机原生 " + m.Display.Panel.String()
				}).Style(s.FontSize(15), s.FontWeight(s.Medium), s.TextColor(white))
			})
			ui.Text(func() string {
				v := d.data.Get()
				name := "手机直投"
				if v.Mode == session.Fast {
					name = "ADB 免安装"
				}
				if v.Meter.Codec == "" {
					return name
				}
				return name + "    ·    " + strings.Replace(strings.ToUpper(v.Meter.Codec), "H2", "H.2", 1)
			}).Style(s.FontSize(15), s.TextColor(white))
			ui.Show(func() bool { return d.data.Get().Meter.Sound != "" }, func() {
				ui.Row().Style(s.TextColor(white), s.Gap(7)).Children(func() {
					icon(sound, 17)
					ui.Text(func() string {
						switch d.data.Get().Meter.Sound {
						case cast.Computer:
							return "仅电脑播放"
						case cast.Both:
							return "两端播放"
						default:
							return "仅手机播放"
						}
					}).Style(s.FontSize(15), s.TextColor(white))
				})
			})
		})
	})
}

func (d *Desktop) numbers() {
	ui.Row().Style(s.Height(68), s.Gap(8)).Children(func() {
		for i, title := range []string{"实时帧率", "传输速率", "最近一秒跳帧"} {
			if i > 0 {
				ui.Box().Style(s.Width(1), s.Height(44), s.Radius(1), s.Background(rule))
			}
			ui.Column().Style(s.Grow(1), s.Width(0), s.Gap(3), s.PaddingLeft([]int{3, 12, 12}[i])).Children(func() {
				label(title, 15, body, s.Medium)
				ui.Row().Style(s.Gap(6)).Children(func() {
					ui.Text(func() string {
						m := d.data.Get().Meter
						if !m.Sampled {
							return "—"
						}
						switch i {
						case 0:
							return fmt.Sprint(m.FPS)
						case 1:
							if !m.RateKnown {
								return "—"
							}
							return fmt.Sprintf("%.1f", m.RateMbps)
						default:
							return fmt.Sprint(m.Skipped)
						}
					}).Style(s.Font(brand.WordmarkFont), s.FontWeight(s.Semibold), s.TextColor([]s.Color{teal, blue, ink}[i]), s.FontSize(32), s.LetterSpacing(-.8))
					ui.Text([]string{"fps", "Mbps", "帧"}[i]).Style(s.TextColor(muted), s.FontSize(15), s.MarginTop(13))
				})
			})
		}
	})
}

func (d *Desktop) resources() {
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Height(24), s.Gap(10)).Children(func() {
			label("性能占用", 17, ink, s.Semibold)
			ui.Spacer()
			ui.Text(func() string {
				v := d.data.Get()
				m := v.Meter
				if m.GPU != "" {
					return m.GPU + "  ·  D3D11VA"
				}
				if m.Decoder != "" {
					return m.Decoder
				}
				return "等待播放器启动"
			}).Style(s.TextColor(muted), s.FontSize(14), s.SingleLine(true), s.MaxWidth(394))
		})
		d.resourceRings()
		ui.Text(func() string {
			v := d.data.Get()
			m := v.Meter
			if v.Phase == session.Connecting {
				return v.Note
			}
			if m.Notice != "" {
				return m.Notice
			}
			if m.Source.Panel != 0 {
				if m.Source.Draw > 0 {
					return fmt.Sprintf("高帧自检   ·   手机绘制 %d   ·   编码 %d   ·   接收 %d fps", m.Source.Draw, m.Source.Encoder, m.Received)
				}
				return fmt.Sprintf("屏幕 %d Hz  ·  编码 %d fps  ·  接收 %d fps  ·  最长发送 %d ms", m.Source.Panel, m.Source.Encoder, m.Received, m.Source.BlockMs)
			}
			return "CPU 和内存统计投屏进程，GPU 只统计视频解码。"
		}).Style(s.FontSize(14), s.TextColor(body), s.SingleLine(true), s.Height(22))
	})
}
