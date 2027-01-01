package desktop

import (
	"airlink/internal/lan"
	"airlink/internal/session"
	"net/netip"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

type frameSpy struct {
	d              *Desktop
	closed, hidden bool
}

func (w *frameSpy) Minimize()       { w.hidden = true }
func (w *frameSpy) ToggleMaximize() { w.d.maximized.Set(!w.d.maximized.Peek()) }
func (w *frameSpy) Close()          { w.closed = true }

func TestRoundedFrameAndWindowActions(t *testing.T) {
	n := lan.Network{Name: "测试网络", Address: netip.MustParsePrefix("192.168.10.8/24")}
	h := session.New(n, netip.MustParseAddrPort("192.168.10.8:53125"), nil)
	defer h.Close()
	d := New(h)
	w := &frameSpy{d: d}
	d.window = w
	tt := ui.NewTester(d.View, 864, 592)
	defer tt.Close()
	check := func(rounded bool) {
		t.Helper()
		tt.Advance(400 * time.Millisecond)
		img := tt.Image()
		r := img.Bounds()
		for _, x := range []int{0, r.Dx() - 1} {
			for _, y := range []int{0, r.Dy() - 1} {
				_, _, _, a := img.At(x, y).RGBA()
				if rounded != (a == 0) {
					t.Fatalf("四角透明度错误 (%d,%d)=%d，圆角 %t", x, y, a, rounded)
				}
			}
		}
		_, _, _, a := img.At(r.Dx()/2, r.Dy()/2).RGBA()
		if a != 65535 {
			t.Fatal("中央区域出现透明像素")
		}
	}
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatal(label, err)
		}
	}
	qr := h.Snapshot().QR
	for _, theme := range []int{0, 1} {
		d.appearance.Set(theme)
		check(true)
		prev := float32(0)
		for _, label := range []string{"切换到夜间模式", "设置", "连接日志", "使用帮助", "最小化窗口", "最大化窗口", "关闭窗口"} {
			r, ok := tt.Find(label)
			if !ok || r.X < prev || r.W < 32 || r.H < 32 || r.X+r.W > 864 {
				t.Fatalf("按钮区域异常 %s %#v", label, r)
			}
			prev = r.X + r.W
		}
		click("最大化窗口")
		check(false)
		click("还原窗口")
		check(true)
	}
	click("最小化窗口")
	if !w.hidden || w.closed {
		t.Fatal("最小化不应触发退出")
	}
	click("关闭窗口")
	if !w.closed || h.Snapshot().QR != qr {
		t.Fatal("窗口操作异常或刷新了连接邀请")
	}
}

func TestFailureWindowIsRoundedAndOffline(t *testing.T) {
	d := Unavailable()
	w := &frameSpy{d: d}
	d.window = w
	tt := ui.NewTester(d.View, 864, 592)
	defer tt.Close()
	if !tt.HasText("无法准备播放组件") || d.hub != nil || d.portal != nil {
		t.Fatal("缺少组件时显示错误或启动了网络")
	}
	if _, _, _, alpha := tt.Image().At(1, 1).RGBA(); alpha != 0 {
		t.Fatal("错误窗口未使用圆角")
	}
	if err := tt.Click("关闭"); err != nil || !w.closed {
		t.Fatal("不能关闭错误提示", err)
	}
}
