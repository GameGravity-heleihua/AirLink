package desktop

import (
	"airlink/internal/cast"
	"airlink/internal/lan"
	"airlink/internal/monitor"
	"airlink/internal/session"
	"context"
	"github.com/egoist/mygo/ui"
	"image/png"
	"math"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDashboardHistoryAndStop(t *testing.T) {
	for _, dim := range [][2]int{{940, 638}, {864, 592}, {1200, 750}} {
		testDashboard(t, dim)
	}
}
func testDashboard(t *testing.T, dim [2]int) {
	n := lan.Network{Name: "以太网", Address: netip.MustParsePrefix("192.168.10.8/24")}
	stopped := make(chan struct{})
	playing := make(chan struct{})
	h := session.New(n, netip.MustParseAddrPort("192.168.10.8:53125"), func(ctx context.Context, r session.Request, report session.Report) error {
		defer close(stopped)
		start := time.Now().Add(-59 * time.Second)
		for i := 0; i < 60; i++ {
			fps := int(111 + 7*math.Sin(float64(i)*.4) + 1.8*math.Sin(float64(i)*5))
			speed := 21 + 9*math.Sin(float64(i)*.21) + 3*math.Sin(float64(i)*.8)
			if i >= 25 && i <= 27 {
				fps = 36
				speed = 5.5
			}
			report(r.Peer, cast.Meter{Playing: true, Updated: start.Add(time.Duration(i) * time.Second), Decoder: "NVIDIA D3D11VA", GPU: "NVIDIA GeForce RTX 5070 Ti", RateKnown: true, RateMbps: speed, Sampled: true, FPS: fps, Codec: "h265", Width: 2670, Height: 1200, Source: cast.Source{Panel: 120, Encoder: 119, BlockMs: 3}, Received: 118})
		}
		close(playing)
		<-ctx.Done()
		return ctx.Err()
	})
	defer h.Close()
	if !h.Configure(session.Fast, cast.Native()) {
		t.Fatal("测试连接方式不可用")
	}
	d := New(h)
	tt := ui.NewTester(d.View, float32(dim[0]), float32(dim[1]))
	defer tt.Close()
	if e := h.Manual("192.168.10.22:42312", ""); e != nil {
		t.Fatal(e)
	}
	select {
	case <-playing:
	case <-time.After(time.Second):
		t.Fatal("未切换到投屏页")
	}
	d.Update()
	v := d.data.Peek()
	v.Mode = session.Direct
	v.Meter.Sound = cast.Computer
	v.Meter.Display = cast.DisplayInfo{Panel: cast.Pixels{Width: 3200, Height: 1440}, Capture: cast.Pixels{Width: 2670, Height: 1200}}
	d.data.Set(v)
	d.countdown.Set("02:36")
	d.perf.Set(monitor.Usage{CPU: 2.7, MiB: 161, TotalMiB: 32768, GPU: 11.2, CPUOK: true, MemoryOK: true, GPUOK: true})
	save := func(name string) {
		tt.Advance(300 * time.Millisecond)
		if dir := os.Getenv("AIRLINK_SCREENSHOTS"); dir != "" {
			f, e := os.Create(filepath.Join(dir, name+".png"))
			if e != nil {
				t.Fatal(e)
			}
			if e = png.Encode(f, tt.Image()); e != nil {
				t.Fatal(e)
			}
			f.Close()
		}
	}
	switch dim[0] {
	case 940:
		save("monitor")
	case 864:
		save("compact")
	case 1200:
		save("wide")
	}
	if dim[0] != 1200 {
		d.appearance.Set(1)
		save("glass-" + map[int]string{940: "monitor", 864: "compact"}[dim[0]])
	}
	if !tt.HasText("手机原生 3200 × 1440") || !tt.HasText("投屏 2670 × 1200") {
		t.Fatal("未区分屏幕和传输尺寸", tt.Texts())
	}
	if e := tt.Click("30 秒"); e != nil || d.span.Peek() != 30 {
		t.Fatal("不能切换历史曲线范围", e)
	}
	if err := tt.Click("切换到夜间模式"); err != nil {
		t.Fatal(err)
	}
	if dim[0] == 940 {
		save("night-monitor")
	} else if dim[0] == 1200 {
		save("night-monitor-classic")
	}
	if d.span.Peek() != 30 || !tt.HasText("手机原生 3200 × 1440") || h.Snapshot().Phase != session.Playing || h.Snapshot().Pending.Valid() || h.Snapshot().History != v.History {
		t.Fatal("夜间模式影响了正在投屏的会话或监控历史")
	}
	if err := tt.Click("切换到日间模式"); err != nil {
		t.Fatal(err)
	}
	if dim[0] == 940 {
		save("monitor30")
	}
	if e := tt.Click("设置"); e != nil {
		t.Fatal(e)
	}
	if e := tt.Click("90"); e != nil {
		t.Fatal(e)
	}
	if dim[0] == 940 {
		save("settings-reconnect")
	}
	if e := tt.Click("保存设置"); e != nil {
		t.Fatal(e)
	}
	if !h.Snapshot().Pending.Valid() {
		t.Fatal("使用中的偏好未放到下次会话")
	}
	if dim[0] == 940 {
		save("pending")
		if err := tt.Click("切换到夜间模式"); err != nil {
			t.Fatal(err)
		}
		save("night-pending")
		if h.Snapshot().Pending.FPS != 90 || h.Snapshot().Profile.FPS != 120 || d.span.Peek() != 30 {
			t.Fatal("日夜切换改动了当前或下次投屏的帧率")
		}
		if !tt.HasText("帧率重连后生效") {
			t.Fatal("未提示重连项", tt.Texts())
		}
		if e := tt.Click("查看设置生效状态"); e != nil {
			t.Fatal(e)
		}
		if !tt.HasText("当前 120 fps") {
			t.Fatal("遗漏当前帧率", tt.Texts())
		}
		save("night-pending-settings")
		if e := tt.Click("取消"); e != nil {
			t.Fatal(e)
		}
	}
	if e := tt.Click("结束投屏"); e != nil {
		t.Fatal(e, tt.Texts())
	}
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("未中断连接")
	}
	v = h.Snapshot()
	if v.Phase != session.Idle || v.Profile.FPS != 90 || v.History.Samples[59].Valid || v.QR == "" {
		t.Fatal("会话未复位")
	}
}
