package desktop

import (
	"airlink/internal/cast"
	"airlink/internal/lan"
	"airlink/internal/session"
	"image/png"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func saveModeFrame(t *testing.T, tt *ui.Tester, key string) {
	t.Helper()
	tt.Advance(420 * time.Millisecond)
	if dir := os.Getenv("AIRLINK_SCREENSHOTS"); dir != "" {
		f, err := os.Create(filepath.Join(dir, key+".png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err = png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDayNightAppearance(t *testing.T) {
	n := lan.Network{Name: "以太网", Address: netip.MustParsePrefix("192.168.10.8/24")}
	h := session.New(n, netip.MustParseAddrPort("192.168.10.8:53125"), nil)
	defer h.Close()
	d := New(h)
	path := filepath.Join(t.TempDir(), "settings.json")
	p := cast.Native()
	p.Rate = 64
	p.Decoder = "nvidia"
	if err := cast.Save(path, p); err != nil {
		t.Fatal(err)
	}
	d.loadPreferences(path)
	h.SetProfile(p)
	d.Update()
	original := h.Snapshot()
	tt := ui.NewTester(d.View, 940, 638)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(label, err, tt.Texts())
		}
	}
	check := func(night, glass bool) {
		t.Helper()
		prefs := cast.LoadPreferences(path)
		if prefs.NightMode != night || d.night.Peek() != night || prefs.LiquidGlass != glass || d.liquid() != glass || prefs.Profile != p {
			t.Fatal("日夜外观与保存的配置不一致", prefs)
		}
		if snapshot := h.Snapshot(); snapshot.QR != original.QR || snapshot.Profile != p || snapshot.Mode != original.Mode || snapshot.Deadline != original.Deadline {
			t.Fatal("切换外观导致投屏邀请或配置改变")
		}
		fresh := New(nil)
		fresh.loadPreferences(path)
		if fresh.night.Peek() != night || (fresh.savedAppearance == 1) != glass || fresh.saved != p {
			t.Fatal("重启后外观或画质丢失")
		}
	}
	assertLight := func(want bool) {
		t.Helper()
		tt.Advance(320 * time.Millisecond)
		r, g, b, a := tt.Image().At(16, 160).RGBA()
		if (r+g+b > 3*32768) != want || a != 65535 {
			t.Fatalf("画布配色异常 %d/%d/%d/%d, 日间=%t", r, g, b, a, want)
		}
	}
	check(false, false)
	assertLight(true)
	click("切换到夜间模式")
	check(true, false)
	assertLight(false)
	saveModeFrame(t, tt, "night-classic")
	click("设置")
	saveModeFrame(t, tt, "night-settings")
	click("液态玻璃")
	click("取消")
	check(true, false)
	click("设置")
	click("液态玻璃")
	click("保存设置")
	check(true, true)
	assertLight(false)
	saveModeFrame(t, tt, "night-glass")
	click("设置")
	saveModeFrame(t, tt, "night-glass-settings")
	for _, item := range []struct{ title, key string }{
		{"电脑解码", "decode"}, {"声音与延迟", "sound"}, {"连接方式", "connect"}, {"关于软件", "about"}, {"MyGo 许可", "license"},
	} {
		click(item.title)
		saveModeFrame(t, tt, "night-"+item.key)
	}
	click("取消")
	click("使用帮助")
	saveModeFrame(t, tt, "night-help")
	click("知道了")
	tt.Resize(864, 592)
	saveModeFrame(t, tt, "night-small")
	tt.SetScale(1.5)
	saveModeFrame(t, tt, "night-dpi")
	tt.SetScale(1)
	if err := tt.Focus("切换到日间模式"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	check(false, true)
	assertLight(true)
	tt.Key(0, ui.KeySpace)
	check(true, true)
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true, ReduceMotion: true})
	if d.liquid() || !d.night.Peek() {
		t.Fatal("系统降低透明度不应关闭夜间配色")
	}
	assertLight(false)
	tt.SetPreferences(ui.Preferences{})
	for i := 0; i < 4; i++ {
		click("切换到日间模式")
		click("切换到夜间模式")
	}
	check(true, true)
	assertLight(false)
	click("切换到日间模式")
	check(false, true)
}

func TestNightModeSaveError(t *testing.T) {
	d := New(nil)
	d.prefsFile = t.TempDir()
	d.toggleNight()
	if !d.night.Peek() || !d.nightSaveIssue.Peek() {
		t.Fatal("保存失败应在本次生效并提示")
	}
	d.prefsFile = filepath.Join(t.TempDir(), "settings.json")
	if !d.saveProfile(cast.Smooth()) || !cast.LoadPreferences(d.prefsFile).NightMode || d.nightSaveIssue.Peek() {
		t.Fatal("重新保存设置时应保留日夜选择并移除提示")
	}
}
