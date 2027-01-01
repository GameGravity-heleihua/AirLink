package desktop

import (
	"airlink/internal/brand"
	"airlink/internal/cast"
	"airlink/internal/session"
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 选项先写入局部草稿。保存成功后由当前会话按实际能力应用。
func (d *Desktop) saveProfile(profile cast.Profile) bool {
	stored := profile
	if d.hub != nil {
		stored = d.hub.Snapshot().ForNextCast(profile)
	}
	if err := cast.SavePreferences(d.prefsFile, cast.Preferences{Profile: stored, LiquidGlass: d.appearance.Peek() == 1, NightMode: d.night.Peek()}); err != nil {
		d.saveIssue.Set("保存失败，请检查当前用户目录的写入权限。")
		return false
	}
	d.nightSaveIssue.Set(false)
	d.saved = stored
	d.savedAppearance = d.appearance.Peek()
	if d.hub != nil {
		d.hub.SetProfile(profile)
	}
	d.saveIssue.Set("")
	d.Update()
	return true
}

type draft struct {
	desktop *Desktop
	mode    *ui.Signal[session.Mode]
	value   *ui.Signal[cast.Profile]
	tab     *ui.Signal[int]
}

func (f draft) change(update func(*cast.Profile)) {
	p := f.value.Peek()
	update(&p)
	f.value.Set(p)
}
func subheading(title string, detail func() string) {
	ui.Row().Style(s.Height(22)).Children(func() {
		label(title, 16, ink, s.Semibold)
		ui.Spacer()
		ui.Text(detail).Style(s.FontSize(15), s.TextColor(muted), s.SingleLine(true))
	})
}
func (f draft) numbers(title string, list []int, suffix string, get func(cast.Profile) int, set func(*cast.Profile, int)) {
	labels := make([]string, len(list))
	for i, n := range list {
		labels[i] = fmt.Sprint(n) + suffix
	}
	f.options(title, labels, func(i int) bool { return get(f.value.Get()) == list[i] }, func(i int) { f.change(func(p *cast.Profile) { set(p, list[i]) }) })
}
func sizeHint(v session.View, p cast.Profile) string {
	if !p.IsNative() {
		return fmt.Sprintf("上限 %d × %d  ·  保留手机比例", p.Width, p.Height)
	}
	if !v.Busy() {
		return "连接后自动检测 · 保留手机比例"
	}
	d := v.Meter.Display
	switch {
	case d.Panel.Known() && d.Capture.Known() && d.Panel != d.Capture:
		return "屏幕 " + d.Panel.String() + "  ·  共享 " + d.Capture.String()
	case d.Panel.Known():
		return "手机屏幕 " + d.Panel.String()
	case d.Capture.Known():
		return "共享区域 " + d.Capture.String()
	case v.Phase != session.Playing:
		return "正在检测手机屏幕尺寸"
	case v.Mode == session.Direct:
		return "更新手机版至 1.4 可查看原生尺寸"
	default:
		return "屏幕尺寸未知 · 由设备自动适配"
	}
}
func (f draft) quality() {
	f.heading(cast.Size, "投屏分辨率", func() string { return sizeHint(f.desktop.data.Get(), f.value.Get()) })
	labels := make([]string, len(cast.Resolutions))
	for i, r := range cast.Resolutions {
		labels[i] = r.Label
	}
	f.options("投屏分辨率", labels, func(i int) bool {
		p, r := f.value.Get(), cast.Resolutions[i]
		return p.Width == r.Width && p.Height == r.Height
	},
		func(i int) {
			r := cast.Resolutions[i]
			f.change(func(p *cast.Profile) { p.Width = r.Width; p.Height = r.Height })
		})
	ui.Box().Style(s.Height(1))
	f.heading(cast.Frames, "帧率上限", func() string {
		v := f.desktop.data.Get()
		if v.Phase == session.Playing && v.Meter.Source.Panel > 0 {
			return fmt.Sprintf("手机当前刷新率 %d Hz", v.Meter.Source.Panel)
		}
		return "fps  ·  实际帧率取决于设备和画面"
	})
	f.numbers("帧率上限", cast.FrameLimits, "", func(p cast.Profile) int { return p.FPS }, func(p *cast.Profile, v int) { p.FPS = v })
	ui.Box().Style(s.Height(1))
	f.heading(cast.Bitrate, "目标码率", func() string { return "Mbps" })
	f.numbers("目标码率", cast.BitRates, "", func(p cast.Profile) int { return p.Rate }, func(p *cast.Profile, v int) { p.Rate = v })
	ui.Box().Style(s.Height(1))
	f.heading(cast.Codec, "手机视频编码", func() string {
		if f.value.Get().Codec == "h264" {
			return "兼容更多设备"
		}
		return "同码率下保留更多细节"
	})
	keys := []string{"h264", "h265"}
	f.options("手机视频编码", []string{"H.264", "H.265"}, func(i int) bool { return f.value.Get().Codec == keys[i] }, func(i int) { f.change(func(p *cast.Profile) { p.Codec = keys[i] }) })
}

func (f draft) decoding() {
	f.heading(cast.Decoder, "电脑视频解码", func() string { return "切换解码器需重新建立视频流" })
	decoders := []string{"auto", "nvidia", "d3d11va", "disabled"}
	f.options("电脑视频解码", []string{"自动选择", "NVIDIA 硬解", "D3D11VA 硬解", "CPU 软件解码"}, func(i int) bool { return f.value.Get().Decoder == decoders[i] }, func(i int) { f.change(func(p *cast.Profile) { p.Decoder = decoders[i] }) })
	ui.Text(func() string {
		switch f.value.Get().Decoder {
		case "nvidia":
			return "优先选择 NVIDIA 显卡，通过 D3D11VA 使用视频解码引擎。"
		case "d3d11va":
			return "使用 Windows 的 Direct3D 11 视频解码接口。"
		case "disabled":
			return "使用 CPU 解码。适合排查黑屏、花屏或显卡兼容问题。"
		}
		return "优先硬件解码。投屏时主窗口会显示实际使用的解码方式。"
	}).Style(s.FontSize(15), s.TextColor(muted), s.LineHeight(1.5))
	ui.Box().Style(s.Height(1))
	f.heading(cast.Fit, "画面缩放", func() string {
		return map[string]string{"letterbox": "保持原比例", "stretched": "可能改变画面比例", "unscaled": "大画面可能超出窗口"}[f.value.Get().Fit]
	})
	fits := []string{"letterbox", "unscaled", "stretched"}
	f.options("画面缩放", []string{"适应窗口", "原始像素", "拉伸填满"}, func(i int) bool { return f.value.Get().Fit == fits[i] }, func(i int) { f.change(func(p *cast.Profile) { p.Fit = fits[i] }) })
	ui.Box().Style(s.Height(1), s.Radius(1), s.Margin(6, 0), s.Background(rule))
	f.toggle(cast.Top, "窗口置顶", func() bool { return f.value.Get().OnTop }, func() { f.change(func(p *cast.Profile) { p.OnTop = !p.OnTop }) })
	f.toggle(cast.Full, "全屏显示", func() bool { return f.value.Get().Fullscreen }, func() { f.change(func(p *cast.Profile) { p.Fullscreen = !p.Fullscreen }) })
}
func (f draft) soundAndDelay() {
	output := func() cast.AudioOutput { return f.value.Get().Output(f.mode.Get() == session.Fast) }
	f.heading(cast.Sound, "声音播放位置", func() string { return "只传播放声音，不采集麦克风" })
	routes := []cast.AudioOutput{cast.Phone, cast.Both, cast.Computer}
	f.options("声音播放位置", []string{"仅手机播放", "两端播放", "仅电脑播放"}, func(i int) bool { return output() == routes[i] }, func(i int) { f.change(func(p *cast.Profile) { p.SetOutput(routes[i]) }) })
	ui.Text(func() string {
		switch output() {
		case cast.Phone:
			return "声音留在手机上，电脑只接收画面。"
		case cast.Computer:
			if f.mode.Get() == session.Fast {
				return "用 ADB 转发系统输出，手机停止播放对应声音。\n铃声、通知和闹钟可能仍在手机播放。"
			}
			return "手机版 1.2 支持仅电脑播放，1.3 可在已授权传声时实时切换。\n仅转发允许共享的媒体和游戏声音，铃声、闹钟等仍由手机播放。"
		default:
			if f.mode.Get() == session.Fast {
				return "手机和电脑同时播放，需 Android 13 或更新版本。部分应用可能禁止转发。"
			}
			if f.desktop.data.Get().ManualAudio {
				return "手机已恢复外放，本次使用两端播放。下次投屏仍仅电脑播放。\n要再次静音手机，请选择「仅电脑播放」并保存。"
			}
			return "手机和电脑同时播放。手机需允许录音权限，部分应用可能禁止转发。"
		}
	}).Style(s.FontSize(15), s.TextColor(body), s.LineHeight(1.5), s.Height(48))
	f.heading(cast.VideoBuffer, "视频缓冲", func() string { return "额外缓冲时间" })
	f.numbers("视频缓冲", cast.Buffers, " ms", func(p cast.Profile) int { return p.Buffer }, func(p *cast.Profile, v int) { p.Buffer = v })
	caption("低延迟选 0 ms。画面抖动时可试 16 或 32 ms。")
	f.heading(cast.AudioBuffer, "音频缓冲", func() string {
		if !f.value.Get().Audio {
			return "向电脑传声时生效"
		}
		return "默认 42 ms"
	})
	f.numbers("音频缓冲", cast.AudioBuffers, " ms", func(p cast.Profile) int { return p.AudioBuffer }, func(p *cast.Profile, v int) { p.AudioBuffer = v })
	caption("声音断续时适当增加缓冲。缓冲过大会让声音滞后。")
}

func (d *Desktop) settingsPanel() {
	ui.DialogBase(d.tune, func(back, panel ui.Element) {
		back.Style(s.Background(dialogDim), s.When(d.liquid, s.Background(glassDim)))
		panel.Style(s.BorderWidth(1), s.BorderColor(rule), s.Shadow(s.BoxShadow{Y: 14, Blur: 42, Color: s.RGBA(3, 25, 74, .21)}))
		p := d.saved
		if d.hub != nil {
			p = d.hub.Snapshot().Preferred()
		}
		mode := d.data.Peek().Mode
		if mode == "" {
			mode = session.Direct
		}
		f := draft{d, ui.NewSignal(mode), ui.NewSignal(p), ui.NewSignal(d.startTab)}
		// 弹窗打开后手机也可能恢复外放。不要因用户只改了画质就再次静音。
		ui.Watch(func() bool { return d.data.Get().ManualAudio }, func(manual, prev bool) {
			if manual && !prev && f.value.Peek().Output(false) == cast.Computer {
				f.change(func(q *cast.Profile) { q.SetOutput(cast.Both) })
			}
		})
		panel.Label("投屏设置").Style(s.Width(684), s.Height(554), s.Gap(12), s.Padding(21, 24), s.Radius(panelRadius), s.Background(dialogPanel), s.Font(brand.TextFont), s.TextColor(ink))
		d.dialogSurface(panel)
		ui.Row().Style(s.Gap(10), s.Height(38)).Children(func() {
			ui.Box().Style(centered, s.Width(34), s.Height(34), s.Background(ice), s.Radius(11), s.TextColor(blue)).Children(func() { icon(gear, 20) })
			label("投屏设置", 23, ink, s.Bold)
			ui.Spacer()
			d.themePicker()
			action("恢复默认", refresh, s.Of(flat, s.FontSize(15), s.TextColor(muted)), func() { f.value.Set(cast.Native()); d.appearance.Set(0) })
		})
		f.tabs()
		last := f.tab.Peek()
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip)).Children(func() {
			ui.DynamicOn(f.tab.Get, func(section int) {
				offset := float32(28)
				if section < last {
					offset = -offset
				}
				last = section
				ui.Column().Role(ui.RoleTabPanel).Style(fill, s.Gap(7), s.Padding(3, 1),
					ui.Animate(&ui.Transition{Animation: glide, Pose: true, Opacity: true}), s.Enter(s.X(offset), s.Opacity(.30))).Children(func() {
					switch section {
					case 0:
						f.quality()
					case 1:
						f.decoding()
					case 2:
						f.soundAndDelay()
					case 3:
						d.connections(f)
					case 4:
						about()
					}
				})
			})
		})
		ui.Box().Style(s.Height(1), s.Radius(1), s.Background(rule))
		ui.Row().Style(s.Height(43), s.Gap(9)).Children(func() {
			ui.Text(func() string {
				if e := d.saveIssue.Get(); e != "" {
					return e
				}
				if f.changes() != 0 || d.data.Get().Applying != 0 {
					return timingSummary(d.data.Get(), f.value.Get())
				}
				if d.appearance.Get() == 1 && !d.liquid() {
					return "已按系统设置降低透明度"
				}
				if f.tab.Get() == 4 {
					return "许可文本可离线查看"
				}
				return timingSummary(d.data.Get(), f.value.Get())
			}).Style(s.Grow(1), s.FontSize(15), s.TextColor(body), s.LineHeight(1.4),
				s.When(func() bool { return f.changes()&^eligibleFields(d.data.Get(), f.value.Get()) != 0 }, s.TextColor(amber), s.FontWeight(s.Semibold)))
			action("取消", nil, flat, func() { d.tune.Set(false) })
			commit := func() {
				if d.saveProfile(f.value.Peek()) {
					if d.hub != nil && !d.hub.Snapshot().Busy() {
						d.hub.Configure(f.mode.Peek(), f.value.Peek())
						d.Update()
					}
					d.tune.Set(false)
				}
			}
			ui.Shortcut(ui.Cmd, ui.KeyS, commit)
			d.material(action("保存设置", tick, s.Of(accentBtn, feedback, s.Pressed(s.Scale(.97))), commit), primaryGlass).Tooltip("保存设置  " + ui.ShortcutText(ui.Cmd, ui.KeyS))
		})
	})
}

func (d *Desktop) connections(f draft) {
	subheading("连接方式", func() string {
		if d.data.Get().Busy() {
			return "本次投屏结束后可切换"
		}
		return "默认手机直投，更换后重新扫码"
	})
	for _, it := range []struct {
		mode       session.Mode
		name, note string
		symbol     *ui.SVG
	}{
		{session.Direct, "手机直投", "使用手机端扫码，无需调试，局域网加密传输", phoneIcon},
		{session.Fast, "ADB 免安装", "需要安卓无线调试授权，可用系统相机扫码", bolt},
	} {
		current := func() bool { return f.mode.Get() == it.mode }
		ui.ButtonBase().Label(it.name).Style(flat, s.Height(65), feedback, s.Pressed(s.Scale(.988)), s.Radius(cardRadius), s.Padding(7, 13), s.Gap(12), s.Background(quiet),
			s.When(current, s.Background(ice), s.TextColor(blue), s.BorderWidth(1), s.BorderColor(blue))).
			Disabled(func() bool { return d.data.Get().Busy() || d.hub == nil }).
			OnClick(func() { f.mode.Set(it.mode) }).Children(func() {
			icon(it.symbol, 20)
			ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
				ui.Text(it.name).Style(s.FontSize(16), s.FontWeight(s.Semibold))
				label(it.note, 15, muted, s.Regular)
			})
			ui.Show(current, func() { icon(tick, 18) })
		})
	}
	ui.Box().Style(s.Height(3))
	subheading("画质预设", func() string {
		p := f.value.Get()
		if p.IsNative() {
			codec := "H.265"
			if p.Codec == "h264" {
				codec = "H.264"
			}
			return fmt.Sprintf("跟随手机 · %d fps · %d Mbps · %s", p.FPS, p.Rate, codec)
		}
		return "仅更新画面质量"
	})
	profiles := []cast.Profile{cast.Smooth(), cast.Native(), cast.Ultra()}
	f.options("画质预设", []string{"流畅", "手机原生分辨率", "2K 高刷"}, func(i int) bool { return f.value.Get().SameQuality(profiles[i]) }, func(i int) { f.value.Set(f.value.Peek().WithQuality(profiles[i])) })
}
