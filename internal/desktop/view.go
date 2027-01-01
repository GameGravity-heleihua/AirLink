// Package desktop 用 MyGo 原生组件绘制投屏主窗口与设置。
package desktop

import (
	"airlink/internal/brand"
	"airlink/internal/cast"
	"airlink/internal/diagnostic"
	"airlink/internal/lan"
	"airlink/internal/monitor"
	"airlink/internal/session"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Desktop struct {
	missingComponents            bool
	window                       windowActions
	maximized                    *ui.Signal[bool]
	nativeFrame                  bool
	appearance                   *ui.Signal[int]
	night, nightSaveIssue        *ui.Signal[bool]
	savedAppearance              int
	allowGlass                   *ui.Memo[bool]
	perf                         *ui.Signal[monitor.Usage]
	samples                      chan session.View
	sampleTime, start            time.Time
	span                         *ui.Signal[int]
	prefsFile                    string
	saved                        cast.Profile
	saveIssue                    *ui.Signal[string]
	hub                          *session.Hub
	portal                       *session.Portal
	data                         *ui.Signal[session.View]
	countdown                    *ui.Signal[string]
	info, manual, adapters, tune *ui.Signal[bool]
	issue                        *ui.Signal[string]
	logs                         *ui.Signal[bool]
	recent                       *ui.Signal[string]
	engine                       session.Engine
	running                      bool
	startTab                     int
}

func (d *Desktop) openSettings(tab int) { d.startTab = tab; d.tune.Set(true) }

func New(h *session.Hub) *Desktop {
	d := &Desktop{hub: h, maximized: ui.NewSignal(false), saved: cast.Native(), saveIssue: ui.NewSignal(""), data: ui.NewSignal(session.View{}), countdown: ui.NewSignal(""),
		info: ui.NewSignal(false), manual: ui.NewSignal(false), adapters: ui.NewSignal(false), tune: ui.NewSignal(false), issue: ui.NewSignal(""), logs: ui.NewSignal(false), recent: ui.NewSignal("")}
	d.perf = ui.NewSignal(monitor.Usage{})
	d.appearance = ui.NewSignal(0)
	d.night = ui.NewSignal(false)
	d.nightSaveIssue = ui.NewSignal(false)
	d.span = ui.NewSignal(60)
	d.samples = make(chan session.View, 2)
	d.Update()
	return d
}

// 播放模块缺失时也走主窗口的圆角和系统按钮逻辑，不创建网络监听。
func Unavailable() *Desktop {
	d := New(nil)
	d.missingComponents = true
	return d
}

func Launch(root string) *Desktop {
	d := New(nil)
	d.running = true
	if base, e := os.UserCacheDir(); e == nil {
		d.loadPreferences(filepath.Join(base, "AirLink", "settings.json"))
	}
	d.engine.Dir = root
	d.attach(lan.Network{})
	return d
}

func (d *Desktop) attach(netw lan.Network) {
	if !netw.Address.IsValid() {
		list := lan.Available()
		if len(list) == 0 {
			diagnostic.Event("NO-NET")
			d.issue.Set("未找到可用局域网，请接入网线后重试")
			return
		}
		netw = list[0]
	}
	p, e := session.Listen(netw, d.engine.Run)
	if e != nil {
		diagnostic.Event("NO-NET")
		d.issue.Set("无法使用这块网卡，请检查网络后重试")
		return
	}
	if old := d.portal; old != nil {
		cfg := old.Snapshot()
		p.Configure(cfg.Mode, cfg.Preferred())
		go old.Close()
	} else {
		p.SetProfile(d.saved)
	}
	d.hub = p.Hub
	d.portal = p
	d.issue.Set("")
	d.Update()
}

func (d *Desktop) Close() {
	if d.portal != nil {
		d.portal.Close()
	}
}
func (d *Desktop) Update() {
	if d.logs.Peek() {
		d.recent.Set(diagnostic.Tail(60))
	}
	if d.hub == nil {
		return
	}
	v := d.hub.Snapshot()
	if d.running {
		d.queueSample(v)
	}
	d.countdown.Set(v.Clock())
	d.data.Set(v)
}
func (d *Desktop) reset() { d.hub.Reset(); d.Update() }
func (d *Desktop) pair() {
	if d.hub.Grant() {
		d.Update()
	}
}

func (d *Desktop) View() {
	c := ui.Current()
	d.allowGlass = ui.NewMemo(func() bool { p := c.Preferences(); return !p.ReduceTransparency && !p.HighContrast })
	ui.Watch(d.tune.Get, func(open, prev bool) {
		if prev && !open {
			d.appearance.Set(d.savedAppearance)
		}
	})
	ui.Watch(d.night.Get, func(night, _ bool) {
		c.SetTheme(desktopTheme(night))
	})
	if d.running {
		ctx, cancel := context.WithCancel(context.Background())
		ui.OnCleanup(cancel)
		go d.measure(ctx, c)
		go func() {
			timer := time.NewTicker(300 * time.Millisecond)
			defer timer.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-timer.C:
					c.Post(func() {
						if ctx.Err() == nil {
							d.Update()
						}
					})
				}
			}
		}()
	}
	root := ui.Column().Style(fill, s.Background(canvas), s.TextColor(ink), s.Font(brand.TextFont), s.FontSize(15))
	// 无系统窗口的渲染预览使用相同的外轮廓。原生窗口在合成时统一裁剪全部弹层。
	if !d.nativeFrame {
		root.Style(s.Radius(windowRadius), s.Overflow(s.Clip), s.When(d.maximized, s.Radius(0)))
	}
	root.Children(func() {
		ui.Show(d.liquid, func() {
			d.skyBackdrop()
		})
		d.top()
		if d.missingComponents {
			ui.Column().Style(s.Grow(1), centered).Children(func() {
				ui.Column().Style(s.Background(quiet), s.Radius(panelRadius), s.Padding(30), s.Gap(16), centered).Children(func() {
					label("无法准备播放组件", 22, ink, s.Semibold)
					caption("请检查用户目录的写入权限和可用空间，然后重新打开 AirLink。")
					action("关闭", nil, accentBtn, func() {
						if d.window != nil {
							d.window.Close()
						}
					})
				})
			})
			return
		}
		ui.Show(func() bool { return d.issue.Get() != "" }, func() {
			ui.Column().Style(s.Grow(1), s.Gap(20), centered).Children(func() {
				ui.Icon(networkIcon).Style(s.Width(44), s.Height(44), s.TextColor(blue))
				ui.Text(d.issue).Style(s.FontSize(18))
				action("重新检测", refresh, accentBtn, func() { d.attach(lan.Network{}) })
			})
		}, func() {
			ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Padding(10, 32, 8, 32)).Children(func() {
				ui.Show(func() bool { return d.data.Get().Phase == session.Playing || d.data.Get().Phase == session.Connecting }, d.dashboard, func() {
					ui.Row().Style(fill, s.MaxWidth(1020), s.MaxHeight(566), s.Align(s.Stretch), s.Gap(24)).Children(func() {
						d.stage()
						ui.Column().Style(s.Grow(1), s.Width(0), s.MinWidth(0), s.Radius(panelRadius), s.Background(sidePanel), s.When(d.liquid, readingPanel), s.Justify(s.Center)).Children(d.side)
					})
				})
			})
			d.foot()
		})
	})
	if !d.missingComponents {
		d.dialogs()
	}
}

func (d *Desktop) top() {
	if !d.missingComponents {
		ui.Shortcut(ui.Cmd, ui.KeyComma, func() { d.openSettings(0) })
	}
	ui.Row().Style(s.Height(66), s.Padding(0, 20, 0, 32), s.Gap(10)).Children(func() {
		ui.Row().DragWindow().Style(s.Grow(1), s.Height(s.Fill), s.Gap(11)).Children(func() {
			ui.Image(logo).Style(s.Width(brand.MarkSize), s.Height(brand.MarkSize))
			ui.Text(brand.Name).Style(s.Font(brand.WordmarkFont), s.FontWeight(s.Bold), s.FontSize(brand.WordmarkSize), s.LetterSpacing(-.8))
			ui.Box().Style(s.Width(1), s.Height(17), s.Radius(1), s.Background(rule), s.Margin(0, 3))
			label(brand.Subtitle, 16, body, s.Medium)
		})
		if d.missingComponents {
			d.windowButtons()
			return
		}
		ui.Row().Style(s.Gap(8)).Children(func() {
			d.modeButton()
			d.material(ui.ButtonBase().Label("设置").Tooltip("投屏设置  "+ui.ShortcutText(ui.Cmd, ui.KeyComma)), primaryGlass).Style(accentBtn, feedback, s.Pressed(s.Scale(.97)), s.Width(108), s.Height(42), s.Gap(9), s.FontSize(17), s.FontWeight(s.Semibold), s.Shadow(s.BoxShadow{Y: 3, Blur: 8, Color: s.RGBA(37, 93, 244, .18)})).OnClick(func() { d.openSettings(0) }).Children(func() {
				icon(gear, 22)
				ui.Text("设置")
			})
			d.material(ui.Row(), toolGlass).Style(s.Height(42), s.Radius(pillRadius), s.Padding(0, 3), s.Background(quiet), s.When(d.liquid, glassControl)).Children(func() {
				action("连接日志", pulse, s.Of(flat, feedback, s.When(d.liquid, s.Radius(pillRadius), s.Hover(s.Background(toolbarHover))), s.Pressed(s.Scale(.97))), func() { d.recent.Set(diagnostic.Tail(60)); d.logs.Set(true) })
				ui.Show(d.liquid, func() { ui.Box().Style(s.Width(1), s.Height(18), s.Radius(1), s.Background(toolbarDivider)) })
				ui.ButtonBase().Label("使用帮助").Style(flat, feedback, s.When(d.liquid, s.Radius(21), s.Hover(s.Background(toolbarHover))), s.Pressed(s.Scale(.94)), s.TextColor(body)).Tooltip("使用帮助").OnClick(func() { d.info.Set(true) }).Children(func() { icon(help, 21) })
			})
			d.windowButtons()
		})
	})
}

func (d *Desktop) foot() {
	ui.Row().Style(s.Height(57), s.Padding(0, 27), s.Gap(5)).Children(func() {
		network := func() {
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(green))
			ui.Text(func() string {
				n := d.data.Get().Network
				return fmt.Sprintf("%s    %s", n.Name, n.Local())
			}).Style(s.FontSize(15), s.SingleLine(true), s.MaxWidth(330))
		}
		ui.Show(func() bool { return d.data.Get().Busy() }, func() {
			ui.Row().Style(s.Gap(8), s.Padding(8, 11), s.TextColor(body)).Children(network)
		}, func() {
			d.material(ui.ButtonBase().Label("切换网卡"), lightGlass).Style(flat, feedback, s.When(d.liquid, glassControl, s.Padding(8, 15)), s.Pressed(s.Scale(.98)), s.Gap(8)).OnClick(func() { d.adapters.Set(true) }).Children(func() {
				network()
				icon(chevron, 16)
			})
		})
		ui.Spacer()
		ui.Show(d.nightSaveIssue.Get, func() {
			label("外观仅本次生效，未能写入设置", 15, amber, s.Medium)
		}, d.settingsNotice)
	})
}

func (d *Desktop) transportNotice() {
	ui.Row().Style(s.TextColor(muted), s.Gap(7), s.PaddingRight(10)).Children(func() {
		icon(shield, 18)
		ui.Text(func() string {
			if d.data.Get().Mode == session.Direct {
				return "局域网加密传输"
			}
			return "画面仅在本地网络传输"
		}).Style(s.FontSize(15), s.TextColor(muted))
	})
}

func (d *Desktop) stage() {
	ui.Column().Style(s.Width(0), s.Grow(1), s.MinWidth(0), s.Background(primary), s.Radius(panelRadius), s.When(d.liquid, s.Radius(31), paneShadow), s.Overflow(s.Clip), centered).Children(func() {
		d.blueBackdrop()
		ui.Row().Style(s.Position(s.Absolute), s.Top(23), s.Left(25), s.Right(25), s.TextColor(white), s.Gap(9)).Children(func() {
			ui.Box().Style(s.Width(8), s.Height(8), s.Radius(5), s.Background(s.Hex("#76F4CB")))
			ui.Text(func() string {
				switch d.data.Get().Phase {
				case session.Pairing:
					return "扫码授权"
				case session.Failed:
					return "连接已结束"
				default:
					return "等待扫码"
				}
			}).Style(s.FontSize(16), s.FontWeight(s.Semibold))
			ui.Spacer()
			ui.Show(func() bool {
				return !d.data.Get().Deadline.IsZero()
			}, func() {
				ui.Text(d.countdown).Style(s.Font("Consolas"), s.FontSize(17), s.TextColor(white))
			})
		})
		ui.DynamicOn(func() string { return d.data.Get().QR }, func(code string) {
			if code != "" {
				ui.Column().Label("投屏二维码").Style(centered, s.Width(280), s.Height(280), s.Radius(32), s.Overflow(s.Clip), s.Background(white), s.Shadow(s.BoxShadow{Y: 12, Blur: 30, Color: s.RGBA(4, 28, 129, .19)})).Children(func() {
					ui.Image(qr(code)).Style(s.Width(265), s.Height(265))
				})
			} else {
				ui.Column().Style(centered, s.Gap(21), s.TextColor(white)).Children(func() {
					ui.Icon(screen).Style(s.Width(80), s.Height(80))
					ui.Text(func() string { return d.data.Get().Name }).Style(s.FontSize(24), s.Font(brand.WordmarkFont), s.FontWeight(s.Semibold))
					ui.Text(func() string {
						m := d.data.Get().Meter
						if m.Width > 0 {
							return fmt.Sprintf("%d × %d", m.Width, m.Height)
						}
						return "AirLink"
					}).Style(s.FontSize(16), s.TextColor(s.Hex("#C7D9FF")))
				})
			}
		})
		ui.Column().Style(s.Position(s.Absolute), s.Bottom(24), s.Left(0), s.Right(0), centered).Children(func() {
			ui.DynamicOn(func() session.Phase { return d.data.Get().Phase }, func(phase session.Phase) {
				title := "刷新二维码"
				if phase == session.Pairing {
					title = "取消授权"
				} else if phase == session.Failed {
					title = "重新扫码"
				}
				d.material(action(title, refresh, s.Of(flat, feedback, s.Pressed(s.Scale(.965)), s.FontSize(16), s.TextColor(white), s.FontWeight(s.Semibold), s.Radius(pillRadius), s.When(d.liquid, glassControl), s.Padding(10, 19),
					s.Background(s.RGBA(255, 255, 255, .13)), s.Hover(s.Background(s.RGBA(255, 255, 255, .23)), s.TextColor(white)), s.Pressed(s.Background(s.RGBA(255, 255, 255, .3)))), d.reset), clearControl)
			})
		})
	})
}
