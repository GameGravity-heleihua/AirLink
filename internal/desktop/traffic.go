package desktop

import (
	"airlink/internal/brand"
	"airlink/internal/cast"
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"math"
)

func bounds(points []cast.Point) (float64, float64) {
	speed, frames := 10.0, 60.0
	for _, p := range points {
		if !p.Valid {
			continue
		}
		if p.RateKnown {
			speed = max(speed, p.Rate)
		}
		frames = max(frames, float64(p.FPS))
	}
	return math.Ceil(speed/10) * 10, math.Ceil(frames/30) * 30
}

func (d *Desktop) traffic() {
	ui.Column().Style(s.Grow(1), s.MinHeight(157), s.Gap(8), s.BorderWidth(1), s.BorderColor(rule), s.Radius(cardRadius), s.Padding(13, 16, 10, 16), s.When(d.liquid, s.Background(tones("#FFFFFF9E", "#0C172BBD")), s.BorderColor(tones("#7D9BCE40", "#8EACE04A")))).Children(func() {
		ui.Row().Style(s.Gap(12), s.Height(34)).Children(func() {
			label("传输曲线", 17, ink, s.Semibold)
			for i, title := range []string{"Mbps", "fps"} {
				ui.Row().Style(s.Gap(5)).Children(func() {
					ui.Box().Style(s.Height(3), s.Width(14), s.Radius(2), s.Background([]s.Color{blue, teal}[i]))
					label(title, 14, muted, s.Medium)
				})
			}
			ui.Spacer()
			ui.Column().Style(s.Width(134)).Children(func() {
				selected := ui.NewSignal(d.span.Peek()/30 - 1)
				d.selectionRail("曲线范围", selected, []string{"30 秒", "60 秒"}, nil, false, func() { d.span.Set(30 * (1 + selected.Peek())) })
			})
		})
		ui.Row().Style(s.Grow(1), s.Align(s.Stretch), s.Gap(6)).Children(func() {
			axis := func(second bool) {
				ui.Column().Style(s.Width(32), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
					for _, frac := range []float64{1, .5, 0} {
						ui.Text(func() string {
							v := d.data.Get()
							limit, f := bounds(v.History.Window(d.span.Get()))
							if second {
								limit = f
							}
							return fmt.Sprintf("%.0f", limit*frac)
						}).Style(s.FontSize(14), s.Font(brand.WordmarkFont), s.TextColor(muted))
					}
				})
			}
			axis(false)
			var plot ui.Element
			ui.Box().Ref(&plot).Style(s.Grow(1), s.Margin(9, 0)).Draw(func(p *ui.Painter, r ui.Rect) {
				v := d.data.Peek()
				drawSignal(p, r, v.History.Window(d.span.Peek()))
			})
			ui.Effect(func() { d.data.Get(); d.span.Get(); plot.Repaint() })
			axis(true)
		})
		ui.Row().Style(s.Justify(s.SpaceBetween), s.Padding(0, 21), s.Height(20)).Children(func() {
			for i := 0; i <= 4; i++ {
				ui.Text(func() string {
					if i == 4 {
						return "现在"
					}
					return fmt.Sprintf("−%g s", float64((4-i)*d.span.Get())/4)
				}).Style(s.FontSize(14), s.TextColor(muted))
			}
		})
	})
}

// 按真实样本折线连接。没有收到的时间段不插值，不绘制模拟流量。
func drawSignal(p *ui.Painter, r ui.Rect, points []cast.Point) {
	if r.W < 2 || r.H < 2 || len(points) < 2 {
		return
	}
	for i := 0; i <= 4; i++ {
		y := r.Y + r.H*float32(i)/4
		p.Line(r.X, y, r.X+r.W, y, 1, rule)
	}
	speed, fps := bounds(points)
	draw := func(isRate bool, color s.Color, ceiling float64) {
		var line, area ui.Path
		var x, y float32
		active := false
		finish := func() {
			if !active {
				return
			}
			if isRate {
				area.LineTo(x, r.Y+r.H).Close()
				p.FillPathGradient(&area, ui.LinearGradient{From: s.RGBA(44, 106, 255, .19), To: s.RGBA(44, 106, 255, .018), Angle: 180})
			}
			p.StrokePath(&line, 2, color)
			var dot ui.Path
			dot.Circle(x, y, 3)
			p.FillPath(&dot, color)
			active = false
		}
		for i, pt := range points {
			if !pt.Valid || isRate && !pt.RateKnown {
				finish()
				continue
			}
			value := float64(pt.FPS)
			if isRate {
				value = pt.Rate
			}
			x = r.X + float32(i)*r.W/float32(len(points)-1)
			y = r.Y + r.H*(1-float32(min(1, max(0, value/ceiling))))
			if !active {
				active = true
				line = ui.Path{}
				area = ui.Path{}
				line.MoveTo(x, y)
				area.MoveTo(x, r.Y+r.H).LineTo(x, y)
			} else {
				line.LineTo(x, y)
				area.LineTo(x, y)
			}
		}
		finish()
	}
	draw(true, blue, speed)
	draw(false, teal, fps)
}
