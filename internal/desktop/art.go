package desktop

import (
	"bytes"
	"fmt"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/skip2/go-qrcode"
	"image/color"
	"image/png"
	"strings"
)

var (
	gear      = glyph(`<circle cx="12" cy="12" r="3.25"/><path d="m9 4 .8-2h4.4l.8 2 1.7 1 2.15-.3 2.2 3.8-1.3 1.8v3.4l1.3 1.8-2.2 3.8-2.15-.3-1.7 1-.8 2H9.8L9 20l-1.7-1-2.15.3-2.2-3.8 1.3-1.8v-3.4L2.95 8.5l2.2-3.8L7.3 5Z"/>`)
	white     = s.Hex("#FFFFFF")
	centered  = s.Of(s.Align(s.Center), s.Justify(s.Center))
	fill      = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	flat      = s.Of(s.Direction(s.Horizontal), s.Gap(7), centered, s.Cursor(s.CursorPointer), s.Radius(pillRadius), s.Padding(8, 11), s.FontSize(15), s.FontWeight(s.Medium), s.TextColor(body), s.Pressed(s.Scale(.973)), feedback, s.Hover(s.Background(hover), s.TextColor(ink)), s.Pressed(s.Background(rule)))
	accentBtn = s.Of(flat, s.Background(primary), s.TextColor(white), s.Height(43), s.Radius(pillRadius), s.Padding(0, 18), s.Hover(s.Background(s.Hex("#164DE0")), s.TextColor(white)), s.Pressed(s.Background(s.Hex("#0A3CBD"))))
)

func vector(src string) *ui.SVG { return ui.MustParseSVG([]byte(src)) }
func glyph(paths string) *ui.SVG {
	return vector(`<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.85" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`)
}

var (
	logo        = vector(`<svg width="40" height="40" viewBox="0 0 40 40" fill="none"><defs><linearGradient id="bg" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#4C8BFF"/><stop offset="1" stop-color="#194BEF"/></linearGradient></defs><rect width="40" height="40" rx="12" fill="url(#bg)"/><path d="M8 16V12Q8 9 11 9H29Q32 9 32 12V25Q32 28 29 28H23M8 22A9 9 0 0 1 17 31M8 28A3 3 0 0 1 11 31" stroke="white" stroke-width="3.1" stroke-linecap="round"/><path d="M15 16A16 16 0 0 1 23 23" stroke="#83E4FF" stroke-width="3.1" stroke-linecap="round"/></svg>`)
	refresh     = glyph(`<path d="M20 6v5h-5M4 18v-5h5M5 8a8 8 0 0 1 14.6 1.5M19 16A8 8 0 0 1 4.4 14"/>`)
	help        = glyph(`<circle cx="12" cy="12" r="9.25"/><path d="M9.4 9a2.7 2.7 0 1 1 4.2 2.1c-1 .6-1.6 1.1-1.6 2.2M12 16.7h.01"/>`)
	screen      = glyph(`<rect x="2.5" y="4" width="19" height="13" rx="2.4"/><path d="M12 17v3M7.5 20h9"/>`)
	networkIcon = glyph(`<rect x="7.5" y="3" width="9" height="6.5" rx="1.6"/><rect x="2" y="15" width="7" height="5.5" rx="1.4"/><rect x="15" y="15" width="7" height="5.5" rx="1.4"/><path d="M12 9.5v3m-6.5 2.4v-2.4h13v2.4"/>`)
	arrow       = glyph(`<path d="M5 12h14m-6-6 6 6-6 6"/>`)
	chevron     = glyph(`<path d="M6 9l6 6 6-6"/>`)
	sound       = glyph(`<path d="M11 4 6 8.5H3v7h3l5 4.5zM15.5 8a5.5 5.5 0 0 1 0 8M18 5a9.2 9.2 0 0 1 0 14"/>`)
	settings    = glyph(`<path d="M3 7h5m6 0h7M3 17h10m6 0h2"/><circle cx="11" cy="7" r="3"/><circle cx="16" cy="17" r="3"/>`)
	shield      = glyph(`<path d="M12 2 4 5v6c0 6 4.6 9.5 8 11 3.4-1.5 8-5 8-11V5z"/><path d="m8.5 12 2.5 2.4 4.6-5"/>`)
	tick        = glyph(`<path d="m5 12 4 4 10-10" stroke-width="2.6"/>`)
	bolt        = glyph(`<path d="M13 2 4 13h7l-1 9 10-12h-8z"/>`)
	phoneIcon   = glyph(`<rect x="6" y="2.5" width="12" height="19" rx="2.8"/><path d="M10 5h4m-3 13.5h2"/>`)
	lens        = glyph(`<path d="M3 8V5Q3 3 5 3H8 M16 3h3q2 0 2 2v3M3 16v3q0 2 2 2h3M16 21h3q2 0 2-2v-3M2 12h20"/>`)
	wave        = waveArt()
	pulse       = glyph(`<path d="M2 12h4l4-9 4 18 4-9h4"/>`)
)

func waveArt() *ui.SVG {
	var b strings.Builder
	b.WriteString(`<svg width="400" height="520" viewBox="0 0 400 520" fill="none"><defs>
    <linearGradient id="g" x1="0" y1="0" x2="0.83" y2="1"><stop stop-color="#143FCE"/><stop offset="0.53" stop-color="#2D63F4"/><stop offset="1" stop-color="#1935D2"/></linearGradient>
    <linearGradient id="b" x1="0" y1="0" x2="1" y2=".8"><stop stop-color="#6DEBFF"/><stop offset="1" stop-color="#789CFF" stop-opacity="0"/></linearGradient>
    <linearGradient id="c" x1=".83" y1=".1" x2="0" y2=".9"><stop stop-color="#B9A6FF"/><stop offset="1" stop-color="#7683FE" stop-opacity="0"/></linearGradient>
    </defs>
    <rect width="400" height="520" fill="url(#g)"/>
    <path d="M-120 283C38 354 80 460 266 467C353 470 425 405 493 370L493 580H-120Z" fill="url(#b)" opacity=".84"/>
    <path d="M-120 339C28 391 87 529 312 423Q403 372 496 286V535H-120Z" fill="url(#c)" opacity=".72"/>
    <path d="M77 -45C155 43 245 -18 330 42S437 157 471 218V-45Z" fill="url(#b)" opacity=".72"/>`)
	for i := 0; i < 17; i++ {
		fmt.Fprintf(&b, `<path d="M-20 %d C120 %d 178 %d 433 %d" stroke="#BCF0FF" stroke-opacity=".19" stroke-width=".8"/>`, 314+9*i, 330+11*i, 580-6*i, 408-7*i)
		fmt.Fprintf(&b, `<path d="M%d -20 Q315 %d 434 %d" stroke="#B7C5FF" stroke-opacity=".15" stroke-width=".8"/>`, 100+10*i, 30-i*5, 238-i*8)
	}
	b.WriteString("</svg>")
	return vector(b.String())
}

func icon(svg *ui.SVG, size int) { ui.Icon(svg).Style(s.Width(size), s.Height(size)) }
func label(text string, size int, c s.Color, w s.Weight) {
	ui.Text(text).Style(s.FontSize(size), s.TextColor(c), s.FontWeight(w), s.NoWrap(true))
}
func action(text string, svg *ui.SVG, style s.Attr, fn func()) ui.Element {
	return ui.ButtonBase().Style(style).Label(text).OnClick(fn).Children(func() {
		if svg != nil {
			icon(svg, 17)
		}
		ui.Text(text).Style(s.NoWrap(true))
	})
}

func LogoPNG() []byte {
	return LogoSize(128)
}

func LogoSize(size int) []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, logo.Image(size, size, color.White))
	return buf.Bytes()
}

func qr(text string) *ui.Bitmap {
	code, e := qrcode.New(text, qrcode.Medium)
	if e != nil {
		return nil
	}
	return ui.NewBitmap(roundedQR(code.Bitmap()))
}

const invitationSource = `<svg width="230" height="140" viewBox="0 0 230 140" fill="none">
<defs><linearGradient id="display" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#B4D7FF"/><stop offset="1" stop-color="#4566F5"/></linearGradient>
<linearGradient id="sheet" x1="0" y1="0" x2="1" y2="1"><stop stop-color="#396DFF"/><stop offset="1" stop-color="#183CC9"/></linearGradient></defs>
<ellipse cx="113" cy="126" rx="107" ry="8" fill="#E6EFFF"/>
<circle cx="142" cy="69" r="66" fill="#F2F6FF"/>
<path d="M106 102L102 118H151L147 102" fill="#C6D9F9"/><path d="M91 119H161" stroke="#89A5E8" stroke-width="5" stroke-linecap="round"/>
<rect x="42" y="12" width="166" height="96" rx="11" fill="#163A95"/>
<rect x="47" y="17" width="156" height="85" rx="7" fill="url(#display)"/>
<path d="M47 81Q101 128 165 64Q186 43 203 49V96Q203 102 196 102H54Q47 102 47 95Z" fill="#4D72F9" opacity=".8"/>
<path d="M58 95Q109 105 155 81Q177 68 203 73V95Q203 102 196 102H60Z" fill="#2F58F1"/>
<rect x="15" y="38" width="52" height="91" rx="11" fill="#fff" stroke="#F3F6FE" stroke-width="5"/>
<rect x="15" y="38" width="52" height="91" rx="11" fill="#102C74"/>
<rect x="19" y="42" width="44" height="83" rx="8" fill="url(#sheet)"/>
<circle cx="41" cy="47" r="2" fill="#112660"/>
<path d="M19 79Q32 99 63 83V110Q35 113 19 99Z" fill="#94C1FF" opacity=".6"/>
<path d="M35 120H47" stroke="white" stroke-width="2" stroke-linecap="round"/>
<path d="M29 75V71Q29 67 33 67H37M45 67H49Q53 67 53 71V75M53 84V88Q53 92 49 92H45M37 92H33Q29 92 29 88V84M29 79H53" stroke="white" stroke-width="2.5" stroke-linecap="round"/>
<path d="M103 57V44Q103 40 107 40H144Q148 40 148 44V69Q148 73 144 73H130M103 65A16 16 0 0 1 119 81M103 74A7 7 0 0 1 110 81" stroke="white" stroke-width="4" stroke-linecap="round"/>
<circle cx="196" cy="24" r="15" fill="#08BC99" stroke="white" stroke-width="3"/><path d="M190 24L194 28L202 20" stroke="white" stroke-width="3" stroke-linejoin="round" stroke-linecap="round"/>
</svg>`

var invitationArt = vector(invitationSource)
var invitationNight = vector(strings.NewReplacer(
	"#E6EFFF", "#152544", "#F2F6FF", "#293D63", "#C6D9F9", "#90ACDE",
	"#163A95", "#496EB8", "#F3F6FE", "#1C2E51", "#B4D7FF", "#8EB9FA",
	"#fff", "#212F4C", `stroke="white" stroke-width="3"/><path d="M190`, `stroke="#24385B" stroke-width="3"/><path d="M190`,
).Replace(invitationSource))

var cpuIcon = glyph(`<rect x="5" y="5" width="14" height="14" rx="3"/><rect x="9" y="9" width="6" height="6" rx="1.5"/><path d="M9 2v3M15 2v3M9 19v3M15 19v3M2 9h3M2 15h3M19 9h3M19 15h3"/>`)
var ramIcon = glyph(`<rect x="2" y="5" width="20" height="12" rx="2"/><path d="M3 14h18M7 9v2M12 9v2M17 9v2M6 17v2M10 17v2M14 17v2M18 17v2"/>`)
var gpuIcon = glyph(`<rect x="3" y="5" width="18" height="13" rx="2"/><circle cx="10" cy="11.5" r="3.5"/><path d="M17 9v5M6 18v2h8v-2M1 3h2v17"/>`)
