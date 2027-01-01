package desktop

import (
	"airlink/internal/monitor"
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type gaugeValue struct {
	percent      float64
	text, amount string
}

func loadValue(percent float64, available bool) gaugeValue {
	if !available || math.IsNaN(percent) || math.IsInf(percent, 0) {
		return gaugeValue{percent: -1, text: "—"}
	}
	percent = min(100, max(0, percent))
	text := fmt.Sprintf("%.1f%%", percent)
	if percent >= 99.95 {
		text = "100%"
	}
	if percent > 0 && percent < .05 {
		text = "<0.1%"
	}
	return gaugeValue{percent: percent, text: text}
}

func memoryValue(m monitor.Usage) gaugeValue {
	if !m.MemoryOK {
		return loadValue(0, false)
	}
	v := loadValue(0, false)
	if m.TotalMiB > 0 {
		v = loadValue(m.MiB*100/m.TotalMiB, true)
	}
	v.amount = fmt.Sprintf("%.0f MiB", m.MiB)
	return v
}

func (d *Desktop) resourceRings() {
	ui.Row().Style(s.Align(s.Center)).Children(func() {
		gauge("CPU", "CPU 占用", cpuIcon, blue, tones("#DFE9FF", "#2A436B"), "主程序和播放器占用的 CPU 比例", func() gaugeValue {
			m := d.perf.Get()
			return loadValue(m.CPU, m.CPUOK)
		})
		gauge("内存", "内存占用", ramIcon, tones("#7750DB", "#BA9AFF"), tones("#EBE5FC", "#44375F"), "主程序和播放器的工作集占整机物理内存的比例", func() gaugeValue {
			return memoryValue(d.perf.Get())
		})
		gauge("GPU 解码", "GPU 解码占用", gpuIcon, teal, tones("#D8F2EC", "#1D4950"), "播放器的视频解码引擎占用率", func() gaugeValue {
			if d.data.Get().Meter.Decoder == "软件解码" {
				return gaugeValue{percent: -1, text: "未启用"}
			}
			m := d.perf.Get()
			return loadValue(m.GPU, m.GPUOK)
		})
	})
}

func gauge(name, title string, symbol *ui.SVG, accent, track s.Color, hint string, read func() gaugeValue) {
	v := ui.NewMemo(read)
	ui.Column().Style(s.Width(0), s.Grow(1), s.Align(s.Center), s.Gap(5)).Tooltip(hint).Children(func() {
		ring := ui.Box().Style(s.Width(90), s.Height(90), centered).Role(ui.RoleProgress).Label(title).
			Value(func() string { return v.Get().text + " " + v.Get().amount }).
			Range(0, 100, func() float64 { return v.Get().percent })
		ring.Draw(func(p *ui.Painter, r ui.Rect) {
			drawGauge(p, r, v.Peek().percent, accent, track)
		})
		ui.Effect(func() { v.Get(); ring.Repaint() })
		ring.Children(func() {
			ui.Text(func() string { return v.Get().text }).Style(s.FontSize(19), s.FontWeight(s.Semibold), s.TextColor(ink), s.NoWrap(true))
		})
		ui.Row().Style(s.Gap(5), s.TextColor(accent), centered).Children(func() {
			icon(symbol, 17)
			label(name, 15, body, s.Semibold)
			ui.Text(func() string { return v.Get().amount }).Style(s.FontSize(15), s.TextColor(body), s.FontWeight(s.Medium), s.NoWrap(true))
		})
	})
}

func drawGauge(p *ui.Painter, r ui.Rect, percent float64, accent, track s.Color) {
	const width = 7.5
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	radius := (min(r.W, r.H)-width)/2 - 1
	if radius <= 0 {
		return
	}
	var circle ui.Path
	circle.Circle(cx, cy, radius)
	if percent < 0 {
		track = rule
	}
	p.StrokePath(&circle, width, track)
	if percent <= 0 {
		return
	}
	// 从正上方开始顺时针显示。低占用时仍把端点标在实际位置。
	p.Transform(ui.Rotation(-90).Around(cx, cy), func() {
		f := float32(percent / 100)
		p.StrokePath(circle.Trim(0, f), width, accent)
		if f*2*math.Pi*radius < width {
			sn, cs := math.Sincos(float64(f) * 2 * math.Pi)
			var cap ui.Path
			cap.Circle(cx+radius*float32(cs), cy+radius*float32(sn), width/2)
			p.FillPath(&cap, accent)
		}
	})
}
