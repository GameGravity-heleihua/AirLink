package desktop

import (
	"airlink/internal/cast"
	"airlink/internal/lan"
	"airlink/internal/session"
	"github.com/egoist/mygo/ui"
	"image/png"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAppearanceAndSlide(t *testing.T) {
	n := lan.Network{Name: "以太网", Address: netip.MustParsePrefix("192.168.10.8/24")}
	h := session.New(n, netip.MustParseAddrPort("192.168.10.8:53125"), nil)
	defer h.Close()
	d := New(h)
	d.prefsFile = filepath.Join(t.TempDir(), "settings.json")
	tt := ui.NewTester(d.View, 940, 638)
	defer tt.Close()
	click := func(s string) {
		t.Helper()
		if e := tt.Click(s); e != nil {
			t.Fatal(s, e)
		}
	}
	rect := func(s string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(s)
		if !ok {
			t.Fatal("找不到", s)
		}
		return r
	}
	wait := func() { tt.Advance(460 * time.Millisecond) }
	save := func(name string) {
		if dir := os.Getenv("AIRLINK_SCREENSHOTS"); dir != "" {
			f, e := os.Create(filepath.Join(dir, name+".png"))
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			if e = png.Encode(f, tt.Image()); e != nil {
				t.Fatal(e)
			}
		}
	}
	first := h.Snapshot().QR
	tt.Key(ui.Cmd, ui.KeyComma)
	wait()
	click("液态玻璃")
	wait()
	if !d.liquid() {
		t.Fatal("切换后没有预览液态玻璃")
	}
	save("glass-settings")
	fpsStart := rect("帧率上限指示器").X
	click("30")
	tt.Advance(35 * time.Millisecond)
	fpsMid := rect("帧率上限指示器").X
	click("144")
	wait()
	if fpsMid >= fpsStart || rect("帧率上限指示器").X <= fpsStart {
		t.Fatal("连续改选帧率时动画没有跟随最新目标")
	}
	x0 := rect("设置页指示器").X
	click("声音与延迟")
	tt.Advance(55 * time.Millisecond)
	x1 := rect("设置页指示器").X
	wait()
	x2 := rect("设置页指示器").X
	if !(x0 < x1 && x1 < x2) {
		t.Fatal("标签没有滑动", x0, x1, x2)
	}
	click("仅电脑播放")
	wait()
	save("glass-sound")
	click("取消")
	wait()
	if d.liquid() || h.Snapshot().Profile.Output(false) == cast.Computer {
		t.Fatal("取消后未恢复原设置")
	}
	click("设置")
	wait()
	click("液态玻璃")
	wait()
	tt.Key(ui.Cmd, ui.KeyS)
	wait()
	if !cast.LoadPreferences(d.prefsFile).LiquidGlass || !d.liquid() || h.Snapshot().QR != first {
		t.Fatal("外观没有独立保存或导致重连")
	}
	save("glass-home")
	tt.Resize(864, 592)
	wait()
	save("glass-small")
	click("设置")
	wait()
	if err := tt.Focus("画面质量"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyRight)
	wait()
	if !tt.HasExactText("NVIDIA 硬解") {
		t.Fatal("方向键不能切换标签")
	}
	save("glass-decode")
	click("窗口置顶")
	wait()
	save("glass-switch")
	click("关于软件")
	wait()
	save("glass-about")
	click("经典")
	wait()
	tt.Key(0, ui.KeyEscape)
	wait()
	if !d.liquid() {
		t.Fatal("Esc 没有撤销临时主题")
	}
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true, ReduceMotion: true})
	wait()
	if d.liquid() {
		t.Fatal("未遵循系统减少透明度")
	}
	click("设置")
	wait()
	click("关于软件")
	if r, c := rect("设置页指示器"), rect("关于软件"); r.X < c.X-3 || r.X > c.X+3 {
		t.Fatal("减少动态效果时应立即选中", r, c)
	}
	click("取消")
}
