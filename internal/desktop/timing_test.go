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
	"strings"
	"testing"
	"time"
)

func TestTimingExplainsBeforeAndAfterSave(t *testing.T) {
	current := cast.Native()
	current.SetOutput(cast.Computer)
	v := session.View{Mode: session.Direct, Phase: session.Playing, Profile: current, Available: cast.WindowFields}
	q := current
	q.SetOutput(cast.Both)
	if s := timingSummary(v, q); !strings.Contains(s, "声音") || !strings.Contains(s, "重连") {
		t.Fatal(s)
	}
	v.Pending = q
	if s := savedMessage(v); !strings.Contains(s, "声音") || !strings.Contains(s, "重连") {
		t.Fatal(s)
	}
	if s := timingSummary(v, q); !strings.Contains(s, "已保存") || !strings.Contains(s, "重连") {
		t.Fatal("重新打开已保存的设置时不应提示重复保存", s)
	}
	v.Available |= cast.MobileFields
	q.Decoder = "nvidia"
	if s := timingSummary(v, q); !strings.Contains(s, "声音") || !strings.Contains(s, "解码") || !strings.Contains(s, "重连") || !strings.Contains(s, "立即") {
		t.Fatal(s)
	}
	v.Available &^= cast.Sound
	if s := timingSummary(v, q); !strings.Contains(s, "重连") || strings.Contains(s, "立即") {
		t.Fatal("未开启传声不能即时切换播放位置", s)
	}
	v.Available |= cast.Sound
	v.Pending = q
	v.Applying = cast.Sound
	if s := savedMessage(v); !strings.Contains(s, "正在应用") {
		t.Fatal(s)
	}
	v.Applying = 0
	v.FailedFields = cast.Sound
	if s := savedMessage(v); !strings.Contains(s, "重连") {
		t.Fatal(s)
	}
	v.FailedFields = 0
	v.Pending = cast.Profile{}
	v.LastApplied = cast.Top
	v.AppliedAt = time.Now()
	if s := savedMessage(v); !strings.Contains(s, "已生效") || !strings.Contains(s, "置顶") {
		t.Fatal(s)
	}
	if s := timingSummary(v, current); strings.Contains(s, "需重连") {
		t.Fatal("未改动不应误报", s)
	}
}

func TestLiveSettingsDialog(t *testing.T) {
	n := lan.Network{Name: "以太网", Address: netip.MustParsePrefix("192.168.10.8/24")}
	h := session.New(n, netip.MustParseAddrPort("192.168.10.8:53125"), nil)
	defer h.Close()
	d := New(h)
	d.appearance.Set(1)
	d.savedAppearance = 1
	v := d.data.Peek()
	v.Phase = session.Playing
	v.Available = cast.WindowFields | cast.MobileFields
	v.Meter = cast.Meter{Playing: true, Sound: cast.Both, Width: 1080, Height: 2400,
		Display: cast.DisplayInfo{Panel: cast.Pixels{Width: 1440, Height: 3200}, Capture: cast.Pixels{Width: 1080, Height: 2400}},
		Source:  cast.Source{Panel: 120}}
	d.data.Set(v)
	tt := ui.NewTester(d.View, 864, 592)
	defer tt.Close()
	click := func(s string) {
		t.Helper()
		if e := tt.Click(s); e != nil {
			t.Fatal(s, e)
		}
	}
	save := func(name string) {
		tt.Advance(400 * time.Millisecond)
		if dir := os.Getenv("AIRLINK_SCREENSHOTS"); dir != "" {
			file, e := os.Create(filepath.Join(dir, name+".png"))
			if e != nil {
				t.Fatal(e)
			}
			defer file.Close()
			if e = png.Encode(file, tt.Image()); e != nil {
				t.Fatal(e)
			}
		}
	}
	click("设置")
	if !tt.HasText("屏幕 1440 × 3200") || !tt.HasText("共享 1080 × 2400") || !tt.HasText("手机当前刷新率 120 Hz") {
		t.Fatal("未显示检测到的手机尺寸和刷新率", tt.Texts())
	}
	save("native-quality")
	click("1080p")
	if !tt.HasText("当前 手机原生") || tt.HasText("0 × 0") {
		t.Fatal("原生配置显示成了零尺寸", tt.Texts())
	}
	click("手机原生分辨率")
	click("90")
	click("24")
	click("H.264")
	save("live-quality")
	if !tt.HasText("立即应用") || !tt.HasText("重连生效") {
		t.Fatal(tt.Texts())
	}
	click("电脑解码")
	click("NVIDIA 硬解")
	click("原始像素")
	save("live-window")
	click("声音与延迟")
	click("仅电脑播放")
	click("16 ms")
	click("60 ms")
	save("live-sound")
	if !tt.HasText("当前 两端") || !tt.HasText("保存即用") {
		t.Fatal(tt.Texts())
	}
	click("取消")
	v.Profile.SetOutput(cast.Computer)
	h.SetProfile(v.Profile)
	v.Meter.Sound = cast.Computer
	d.data.Set(v)
	click("设置")
	click("声音与延迟")
	v.Profile.SetOutput(cast.Both)
	v.ManualAudio = true
	v.Meter.Sound = cast.Both
	d.data.Set(v)
	tt.Advance(350 * time.Millisecond)
	if !tt.HasText("手机已恢复外放") || tt.HasText("声音位置将在保存后立即应用") {
		t.Fatal("手动恢复外放时设置草稿未更新", tt.Texts())
	}
	click("仅电脑播放")
	if !tt.HasText("声音位置将在保存后立即应用") {
		t.Fatal("无法再切回仅电脑播放", tt.Texts())
	}
	click("取消")
}

func TestSelectNativeWithoutChangingOtherOptions(t *testing.T) {
	n := lan.Network{Name: "以太网", Address: netip.MustParsePrefix("192.168.10.8/24")}
	h := session.New(n, netip.MustParseAddrPort("192.168.10.8:53125"), nil)
	defer h.Close()
	p := cast.Ultra()
	p.FPS, p.Rate, p.Decoder, p.AudioBuffer = 90, 64, "nvidia", 20
	p.SetOutput(cast.Computer)
	h.SetProfile(p)
	d := New(h)
	d.prefsFile = filepath.Join(t.TempDir(), "settings.json")
	tt := ui.NewTester(d.View, 864, 592)
	defer tt.Close()
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	click("设置")
	click("手机原生分辨率")
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("连接后自动检测") || tt.HasText("0 × 0") {
		t.Fatal("空闲时不应声称检测到手机", tt.Texts())
	}
	click("保存设置")
	native := p
	native.Width, native.Height = 0, 0
	if h.Snapshot().Profile != native || cast.Load(d.prefsFile) != native {
		t.Fatal("选择原生分辨率改变了其他选项")
	}
	click("设置")
	click("连接方式")
	click("流畅")
	click("手机原生分辨率")
	click("保存设置")
	expected := p.WithQuality(cast.Native())
	if cast.Load(d.prefsFile) != expected {
		t.Fatal("画质预设应保留声音和解码")
	}
	for _, m := range []session.Mode{session.Direct, session.Fast} {
		v := session.View{Phase: session.Playing, Mode: m, Profile: native, Meter: cast.Meter{Playing: true, Width: 1080, Height: 2412}}
		if hint := sizeHint(v, native); strings.Contains(hint, "2412") || strings.Contains(hint, "0 × 0") {
			t.Fatal("旧设备的编码值不能冒充原生", hint)
		}
	}
}
