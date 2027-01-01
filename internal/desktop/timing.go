package desktop

import (
	"airlink/internal/cast"
	"airlink/internal/session"
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var names = []struct {
	key   cast.Fields
	label string
	tab   int
}{
	{cast.Size, "分辨率", 0}, {cast.Frames, "帧率", 0}, {cast.Bitrate, "码率", 0}, {cast.Codec, "编码", 0},
	{cast.Decoder, "解码器", 1}, {cast.Fit, "缩放", 1}, {cast.Top, "置顶", 1}, {cast.Full, "全屏", 1},
	{cast.Sound, "声音位置", 2}, {cast.VideoBuffer, "视频缓冲", 2}, {cast.AudioBuffer, "音频缓冲", 2},
}

func fieldNames(m cast.Fields) string {
	var parts []string
	for _, x := range names {
		if m.Has(x.key) {
			parts = append(parts, x.label)
		}
	}
	if len(parts) > 2 {
		return fmt.Sprintf("%s、%s等 %d 项", parts[0], parts[1], len(parts))
	}
	return strings.Join(parts, "、")
}

func (f draft) changes() cast.Fields {
	v := f.desktop.data.Get()
	if !v.Busy() {
		return 0
	}
	return v.Profile.Diff(f.value.Get(), v.Mode == session.Fast)
}

func eligibleFields(v session.View, q cast.Profile) cast.Fields {
	if v.Phase != session.Playing {
		return 0
	}
	return v.Available &^ (v.FailedFields &^ v.Preferred().Diff(q, v.Mode == session.Fast))
}

func timingSummary(v session.View, q cast.Profile) string {
	if !v.Busy() {
		return fmt.Sprintf("下次投屏使用  ·  %d fps  ·  %d Mbps", q.FPS, q.Rate)
	}
	diff := v.Profile.Diff(q, v.Mode == session.Fast)
	if v.Phase != session.Playing {
		return "正在连接，尚未生效的更改将在重连后应用"
	}
	if v.Pending.Valid() && v.Pending.Diff(q, v.Mode == session.Fast) == 0 {
		if v.Applying != 0 {
			return "正在应用 · " + fieldNames(v.Applying)
		}
		if diff != 0 {
			return "已保存 · " + fieldNames(diff) + "重连后生效"
		}
	}
	if diff == 0 {
		if v.Pending.Valid() {
			return "保存后取消待生效的更改"
		}
		if v.Mode == session.Direct && v.Available.Has(cast.MobileFields) && !v.Available.Has(cast.Sound) {
			return "本次未开启传声，改为电脑播放需重新扫码"
		}
		if v.Mode == session.Direct && !v.Available.Has(cast.MobileFields) {
			return "更新手机版可实时调整画质和声音"
		}
		return "生效时间见各项标记，保存不会中断投屏"
	}
	eligible := eligibleFields(v, q)
	now, later := diff&eligible, diff&^eligible
	if now != 0 && later != 0 {
		return "立即应用 · " + fieldNames(now) + "\n重连生效 · " + fieldNames(later)
	}
	if later != 0 {
		return fieldNames(later) + "已修改，保存后需重连投屏"
	}
	return fieldNames(now) + "将在保存后立即应用"
}

func savedMessage(v session.View) string {
	if !v.Busy() {
		return ""
	}
	switch {
	case v.Applying != 0:
		return "正在应用 · " + fieldNames(v.Applying)
	case v.Deferred() != 0:
		label := fieldNames(v.Deferred())
		if v.FailedFields != 0 {
			return "暂未应用 · " + label + "需重连"
		}
		if v.LastApplied != 0 && time.Since(v.AppliedAt) < 5*time.Second {
			return fieldNames(v.LastApplied) + "已生效 · " + label + "需重连"
		}
		return "已保存 · " + label + "重连后生效"
	case v.LastApplied != 0 && time.Since(v.AppliedAt) < 5*time.Second:
		return fieldNames(v.LastApplied) + "已生效"
	}
	return ""
}

func currentValue(v session.View, key cast.Fields) string {
	p := v.Profile
	switch key {
	case cast.Size:
		if p.IsNative() {
			return "手机原生"
		}
		return fmt.Sprintf("%d × %d", p.Width, p.Height)
	case cast.Frames:
		return fmt.Sprintf("%d fps", p.FPS)
	case cast.Bitrate:
		return fmt.Sprintf("%d Mbps", p.Rate)
	case cast.Codec:
		if p.Codec == "h265" {
			return "H.265"
		}
		return "H.264"
	case cast.Decoder:
		return map[string]string{"auto": "自动", "nvidia": "NVIDIA", "d3d11va": "D3D11VA", "disabled": "CPU"}[p.Decoder]
	case cast.VideoBuffer:
		return fmt.Sprintf("%d ms", p.Buffer)
	case cast.AudioBuffer:
		return fmt.Sprintf("%d ms", p.AudioBuffer)
	case cast.Sound:
		output := v.Meter.Sound
		if output == "" {
			output = p.Output(v.Mode == session.Fast)
		}
		return map[cast.AudioOutput]string{cast.Phone: "仅手机", cast.Both: "两端", cast.Computer: "仅电脑"}[output]
	case cast.Fit:
		return map[string]string{"letterbox": "适应窗口", "unscaled": "原始像素", "stretched": "拉伸填满"}[p.Fit]
	}
	return ""
}

func (f draft) badge(key cast.Fields) {
	d := f.desktop
	ui.Show(func() bool { return d.data.Get().Busy() }, func() {
		active := func() bool {
			v := d.data.Get()
			return eligibleFields(v, f.value.Get()).Has(key)
		}
		ui.Row().Style(centered, s.Height(22), s.Padding(0, 9), s.Radius(11), s.Background(honey), s.TextColor(amber),
			s.When(active, s.TextColor(successText), s.Background(successFill))).Children(func() {
			ui.Text(func() string {
				v := d.data.Get()
				if v.Applying.Has(key) {
					return "应用中"
				}
				text := "重连生效"
				if active() {
					text = "保存即用"
				}
				if f.changes().Has(key) {
					if value := currentValue(v, key); value != "" {
						return "当前 " + value + "  ·  " + text
					}
				}
				return text
			}).Style(s.FontSize(14), s.FontWeight(s.Medium), s.NoWrap(true))
		})
	})
}

func (f draft) heading(key cast.Fields, title string, detail func() string) {
	ui.Row().Style(s.Height(22), s.Gap(9)).Children(func() {
		label(title, 16, ink, s.Semibold)
		f.badge(key)
		ui.Spacer()
		ui.Text(detail).Style(s.FontSize(15), s.TextColor(muted), s.SingleLine(true), s.MaxWidth(300))
	})
}

func (d *Desktop) settingsNotice() {
	message := func() string { d.countdown.Get(); return savedMessage(d.data.Get()) }
	ui.Show(func() bool { return message() != "" }, func() {
		later := func() bool { return d.data.Get().Deferred() != 0 && d.data.Get().Applying == 0 }
		ui.ButtonBase().Label("查看设置生效状态").Style(flat, feedback, s.Radius(18), s.Padding(7, 14),
			s.TextColor(successText), s.Background(successFill),
			s.When(later, s.Background(honey), s.TextColor(amber))).OnClick(func() {
			v := d.data.Peek()
			fields := v.Applying | v.Deferred()
			if fields == 0 {
				fields = v.LastApplied
			}
			for _, x := range names {
				if fields.Has(x.key) {
					d.openSettings(x.tab)
					return
				}
			}
		}).Children(func() {
			ui.Show(later, func() { icon(refresh, 17) }, func() { icon(pulse, 17) })
			ui.Text(message).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.SingleLine(true))
			icon(arrow, 16)
		})
	}, d.transportNotice)
}
