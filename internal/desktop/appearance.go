package desktop

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	glassBorder   = tones("#FFFFFFCC", "#B0D2FF38")
	toolGlass     = glass.Glass{Tint: tones("#F2F9FF2E", "#14264285")}
	clearControl  = glass.Glass{Style: glass.Clear, Tint: tones("#011B747D", "#05173594"), Interactive: true}
	readingPanel  = s.Of(s.Background(tones("#FFFFFFA3", "#111E35BD")), s.BorderWidth(1), s.BorderColor(glassBorder), s.Radius(31), paneShadow)
	glide         = ui.Animation{Duration: 220 * time.Millisecond, Ease: ui.CubicBezier(.2, .76, .22, 1)}
	moveSelection = ui.Animate(&ui.Transition{Animation: glide, Pose: true, Opacity: true})
	feedback      = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 115 * time.Millisecond}, Colors: true, Pose: true, Shadow: true})
	paneShadow    = s.Shadow(s.BoxShadow{Y: 7, Blur: 22, Color: s.RGBA(24, 65, 135, .11)})
	primaryGlass  = glass.Glass{Interactive: true, Tint: tones("#0764E9", "#175EE8")}
	lightGlass    = glass.Glass{Interactive: true, Tint: tones("#FFFFFF3B", "#1C315485")}
	glassControl  = s.Of(s.Radius(24), s.Shadow(s.BoxShadow{Y: 3, Blur: 9, Color: s.RGBA(31, 63, 118, .12)}))
	sunIcon       = glyph(`<circle cx="12" cy="12" r="4"/><path d="M12 2v2m0 16v2M2 12h2m16 0h2M5 5l1.4 1.4M17.6 17.6 19 19M5 19l1.4-1.4M17.6 6.4 19 5"/>`)
	dropIcon      = glyph(`<path d="M12 2C9 6 4.7 10.3 4.7 14.4a7.3 7.3 0 0 0 14.6 0C19.3 10.3 15 6 12 2Z"/><path d="M8 14.6a4.3 4.3 0 0 0 3.8 4"/>`)
)

func (d *Desktop) liquid() bool {
	return d.appearance.Get() == 1 && d.allowGlass != nil && d.allowGlass.Get()
}

// 使用窗口自身的背景作折射源。低透明度或高对比度设置下保留不透明的经典外观。
func (d *Desktop) material(el ui.Element, m glass.Glass) ui.Element {
	return el.MaterialFunc(func() ui.Material {
		if d.liquid() {
			return m
		}
		return nil
	})
}

func (d *Desktop) dialogSurface(el ui.Element) {
	d.material(el, glass.Glass{Tint: tones("#FBFDFF91", "#0F1D36BB")}).Style(
		s.When(d.liquid, s.Radius(30), s.BorderColor(glassBorder)),
		ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 170 * time.Millisecond}, Opacity: true, Pose: true}),
		s.Enter(s.Y(9), s.Opacity(.4), s.Scale(.987)))
}

func (d *Desktop) blueBackdrop() {
	ui.Show(d.liquid, func() {
		ui.Image(glassBlue).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), fill).AccessHidden(true)
	}, func() {
		ui.Image(wave).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), fill).AccessHidden(true)
	})
	// 遮罩仅覆盖装饰背景，始终保留二维码原色及其白色静区。
	ui.Show(d.night.Get, func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), fill, s.Background(s.RGBA(5, 18, 51, .38))).AccessHidden(true)
	})
}

func (d *Desktop) skyBackdrop() {
	draw := func(sky *ui.SVG) {
		ui.Image(sky).Fit(ui.Cover).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), fill).AccessHidden(true)
	}
	ui.Show(d.night.Get, func() { draw(nightSky) }, func() { draw(glassSky) })
}

// 夜间使用相同的波形，在玻璃背后保留一层蓝紫反光。
var nightSky = vector(`<svg width="1120" height="760" viewBox="0 0 1120 760" fill="none">
<defs>
 <linearGradient id="sky" x1="0" y1="0" x2=".9" y2="1"><stop stop-color="#0A1224"/><stop offset=".47" stop-color="#173768"/><stop offset="1" stop-color="#17182C"/></linearGradient>
 <linearGradient id="aqua" x1=".09" y1=".2" x2=".91" y2=".84"><stop stop-color="#0D1E37"/><stop offset=".42" stop-color="#10496A"/><stop offset=".8" stop-color="#254E96"/><stop offset="1" stop-color="#212E64"/></linearGradient>
 <linearGradient id="violet" x1=".94" y1=".06" x2=".14" y2=".9"><stop stop-color="#211D40"/><stop offset=".47" stop-color="#47387C"/><stop offset="1" stop-color="#19438D"/></linearGradient>
 <linearGradient id="bottom" x1=".04" y1=".85" x2=".98" y2=".26"><stop stop-color="#0D213D"/><stop offset=".56" stop-color="#26376D"/><stop offset="1" stop-color="#182645"/></linearGradient>
</defs>
<rect width="1120" height="760" fill="url(#sky)"/>
<path d="M-80 -10H910C765 33 718 51 628 203S470 438 260 515Q71 594 -55 825Z" fill="url(#aqua)"/>
<path d="M1152 -40C959 -19 796 74 764 227S716 425 612 492Q387 645 310 795H1172Z" fill="url(#violet)"/>
<path d="M1129 20C941 200 1101 404 861 513Q546 628 602 790H1200Z" fill="#94A8FF" opacity=".09"/>
<path d="M-100 308Q439 -51 739 -31H-100Z" fill="#071023" opacity=".44"/>
<path d="M-100 675C275 419 453 747 717 587S1068 220 1217 301V842H-100Z" fill="url(#bottom)" opacity=".96"/>
<path d="M-100 675C275 419 453 747 717 587S1068 220 1217 301" stroke="#90C4FF" stroke-opacity=".17" stroke-width="2"/>
</svg>`)

var glassSky = vector(`<svg width="1120" height="760" viewBox="0 0 1120 760" fill="none">
<defs>
 <linearGradient id="sky" x1=".05" y1=".1" x2=".9" y2="1"><stop stop-color="#EAF7FF"/><stop offset=".42" stop-color="#BBDDFF"/><stop offset=".68" stop-color="#DBDEFF"/><stop offset="1" stop-color="#F0ECFF"/></linearGradient>
 <linearGradient id="aqua" x1=".12" y1=".26" x2=".74" y2=".85"><stop stop-color="#F8FDFF"/><stop offset=".34" stop-color="#B1F0FA"/><stop offset=".8" stop-color="#74B5FC"/><stop offset="1" stop-color="#BAC9FF"/></linearGradient>
 <linearGradient id="violet" x1=".75" y1=".87" x2=".24" y2=".04"><stop stop-color="#FFFFFF"/><stop offset=".3" stop-color="#E7DEFF"/><stop offset=".65" stop-color="#ADAFFB"/><stop offset="1" stop-color="#C8E4FF"/></linearGradient>
 <linearGradient id="lilac" x1=".9" y1=".14" x2=".52" y2="1"><stop stop-color="#FBE8FC"/><stop offset=".49" stop-color="#E6EAFF"/><stop offset="1" stop-color="#7FC9FF"/></linearGradient>
</defs>
<rect width="1120" height="760" fill="url(#sky)"/>
<path d="M-80 -10H910C765 33 718 51 628 203S470 438 260 515Q71 594 -55 825Z" fill="url(#aqua)"/>
<path d="M1152 -40C959 -19 796 74 764 227S716 425 612 492Q387 645 310 795H1172Z" fill="url(#violet)"/>
<path d="M1129 20C941 200 1101 404 861 513Q546 628 602 790H1200Z" fill="url(#lilac)"/>
<path d="M-100 308Q439 -51 739 -31H-100Z" fill="#FFFFFF" opacity=".41"/>
<path d="M-100 675C275 419 453 747 717 587S1068 220 1217 301V842H-100Z" fill="url(#sky)" opacity=".72"/>
<path d="M-100 675C275 419 453 747 717 587S1068 220 1217 301" stroke="#FFFFFF" stroke-opacity=".47" stroke-width="2"/>
</svg>`)

var glassBlue = vector(`<svg width="500" height="570" viewBox="0 0 500 570" fill="none">
<defs>
 <linearGradient id="azure" x1=".11" y1=".05" x2=".8" y2="1"><stop stop-color="#173FAB"/><stop offset=".38" stop-color="#0A7EF0"/><stop offset=".7" stop-color="#427AFF"/><stop offset="1" stop-color="#29309E"/></linearGradient>
 <linearGradient id="sea" x1="0" y1=".3" x2=".87" y2=".4"><stop stop-color="#85E7FF"/><stop offset=".42" stop-color="#10BAFE"/><stop offset=".85" stop-color="#0260FF"/><stop offset="1" stop-color="#0833C8"/></linearGradient>
 <linearGradient id="v" x1=".08" y1=".3" x2="1" y2=".8"><stop stop-color="#1441CA"/><stop offset=".47" stop-color="#4F4EE6"/><stop offset=".88" stop-color="#A08AFA"/><stop offset="1" stop-color="#CEC2FF"/></linearGradient>
 <linearGradient id="silk" x1="0" y1=".04" x2=".78" y2=".79"><stop stop-color="#13A8FF"/><stop offset=".2" stop-color="#7CCFFE"/><stop offset=".48" stop-color="#3A80FF"/><stop offset=".73" stop-color="#1945CD"/><stop offset="1" stop-color="#101C8A"/></linearGradient>
 <linearGradient id="shade" x1="0" y1="0" x2="0" y2="1"><stop stop-color="#08277A" stop-opacity=".55"/><stop offset=".23" stop-color="#0833AA" stop-opacity="0"/><stop offset=".64" stop-color="#1135A8" stop-opacity="0"/><stop offset="1" stop-color="#102676" stop-opacity=".61"/></linearGradient>
</defs>
<rect width="500" height="570" fill="url(#azure)"/>
<path d="M-90 510Q-5 447 87 129C150 -72 244 104 403 -16H-90Z" fill="url(#sea)"/>
<path d="M-65 543Q20 504 112 200C196 -70 284 238 544 -30V584H-65Z" fill="url(#silk)"/>
<path d="M-40 570Q20 558 101 425C325 62 423 351 538 9V635H-40Z" fill="url(#v)"/>
<path d="M-40 570Q20 558 101 425C325 62 423 351 538 9" stroke="#CBECFF" stroke-opacity=".62" stroke-width="2"/>
<path d="M-62 610C154 416 431 570 519 235V605Z" fill="url(#sea)" opacity=".85"/>
<path d="M-62 610C154 416 431 570 519 235" stroke="#CDF8FF" stroke-opacity=".73" stroke-width="2"/>
<path d="M-53 222Q62 26 324 -18H-60Z" fill="#152AAA" opacity=".38"/>
<rect width="500" height="570" fill="url(#shade)"/>
</svg>`)
