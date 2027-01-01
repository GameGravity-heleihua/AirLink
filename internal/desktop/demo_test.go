package desktop

import (
	"airlink/internal/lan"
	"airlink/internal/session"
	"fmt"
	"image/png"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 可选地把同一组真实控件操作逐帧导出。不绑定网卡，不读取用户手机或个人配置。
func TestSettingsMotionPreview(t *testing.T) {
	dir := os.Getenv("AIRLINK_MOTION_FRAMES")
	if dir == "" {
		t.Skip("未指定动效预览目录")
	}
	n := lan.Network{Name: "以太网", Address: netip.MustParsePrefix("192.168.10.8/24")}
	h := session.New(n, netip.MustParseAddrPort("192.168.10.8:53125"), nil)
	defer h.Close()
	d := New(h)
	tt := ui.NewTester(d.View, 940, 638)
	defer tt.Close()
	tt.Advance(500 * time.Millisecond)
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	steps := map[int]string{12: "设置", 32: "液态玻璃", 55: "90", 68: "120", 82: "64", 98: "电脑解码", 118: "NVIDIA 硬解", 132: "窗口置顶", 149: "声音与延迟", 171: "仅电脑播放", 194: "关于软件", 224: "保存设置"}
	steps[246] = "切换到夜间模式"
	steps[282] = "切换到日间模式"
	for i := 0; i < 315; i++ {
		if name, ok := steps[i]; ok {
			if e := tt.Click(name); e != nil {
				t.Fatal(name, e)
			}
		} else {
			tt.Advance(17 * time.Millisecond)
		}
		f, e := os.Create(filepath.Join(dir, fmt.Sprintf("%03d.png", i)))
		if e != nil {
			t.Fatal(e)
		}
		e = encoder.Encode(f, tt.Image())
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	if !d.liquid() || d.saved.Decoder != "nvidia" || !d.saved.OnTop || d.saved.Rate != 64 {
		t.Fatal("动效操作未生效")
	}
}
