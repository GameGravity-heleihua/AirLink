package desktop_test

import (
	"airlink/internal/cast"
	"airlink/internal/desktop"
	"airlink/internal/lan"
	"airlink/internal/session"
	"context"
	"github.com/egoist/mygo/ui"
	"image/png"
	"math"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMainWindowControls(t *testing.T) {
	netw := lan.Network{Name: "以太网", Address: netip.MustParsePrefix("192.168.1.10/24")}
	h := session.New(netw, netip.MustParseAddrPort("192.168.1.10:46321"), func(c context.Context, r session.Request, p session.Report) error { <-c.Done(); return c.Err() })
	defer h.Close()
	d := desktop.New(h)
	tt := ui.NewTester(d.View, 928, 614)
	defer tt.Close()
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatalf("无法点击 %s %v %v", label, e, tt.Texts())
		}
	}
	before := h.Snapshot().QR
	click("安装说明")
	click("知道了")
	if before != h.Snapshot().QR {
		t.Fatal("查看安装说明不应更换投屏邀请")
	}
	click("刷新二维码")
	if before == h.Snapshot().QR {
		t.Error("刷新未替换二维码")
	}
	for _, v := range tt.Texts() {
		if v == "手机声音" || v == "2K 高刷" || v == "画质上限" {
			t.Fatal("主界面未精简")
		}
	}
	click("设置")
	click("连接方式")
	click("2K 高刷")
	click("保存设置")
	if h.Snapshot().Profile != cast.Ultra() {
		t.Error("目标画质未应用")
	}
	click("设置")
	click("声音与延迟")
	click("仅手机播放")
	click("保存设置")
	if h.Snapshot().Profile.Audio {
		t.Error("仅手机播放未生效")
	}
	click("设置")
	click("声音与延迟")
	click("仅电脑播放")
	click("保存设置")
	if h.Snapshot().Profile.Output(false) != cast.Computer {
		t.Fatal("仅电脑播放未保存")
	}
	click("设置")
	click("声音与延迟")
	click("两端播放")
	click("取消")
	if h.Snapshot().Profile.Output(false) != cast.Computer {
		t.Fatal("取消设置不应更改输出")
	}
	choose := func(name string) { click("设置"); click("连接方式"); click(name); click("保存设置") }
	choose("ADB 免安装")
	click("首次授权")
	if h.Snapshot().Phase != session.Pairing {
		t.Error("没有启动授权")
	}
	click("取消授权")

	choose("手机直投")
	if h.Snapshot().Mode != session.Direct || !strings.Contains(h.Snapshot().QR, "/app#AL1.") {
		t.Fatal("手机直投入口错误")
	}
	click("连接日志")
	click("关闭日志")
	click("设置")
	click("关于软件")
	if !tt.HasText(desktop.Version) || !tt.HasText(desktop.MobileVersion) || !tt.HasText("Genymobile") {
		t.Fatal("关于软件缺少版本或开源署名", tt.Texts())
	}
	click("MyGo 许可")
	if !tt.HasText("MIT License") {
		t.Fatal("未显示离线许可证")
	}
	click("返回署名")
	click("取消")
	click("设置")
	click("90")
	click("24")
	click("电脑解码")
	click("NVIDIA 硬解")
	click("CPU 软件解码")
	click("窗口置顶")
	click("声音与延迟")
	click("32 ms")
	click("60 ms")
	click("保存设置")
	p := h.Snapshot().Profile
	if p.FPS != 90 || p.Rate != 24 || p.Decoder != "disabled" || p.Buffer != 32 || p.AudioBuffer != 60 || !p.OnTop {
		t.Fatal("设置未应用", p)
	}
	click("设置")
	click("恢复默认")
	click("取消")
	if h.Snapshot().Profile != p {
		t.Fatal("取消不应覆盖配置")
	}
	click("设置")
	click("恢复默认")
	click("保存设置")
	if h.Snapshot().Profile != cast.Native() {
		t.Fatal("默认值未生效")
	}
	click("使用帮助")
	click("知道了")
}

func TestInviteGeometry(t *testing.T) {
	n := lan.Network{Name: "以太网", Address: netip.MustParsePrefix("192.168.10.8/24")}
	h := session.New(n, netip.MustParseAddrPort("192.168.10.8:53125"), nil)
	defer h.Close()
	d := desktop.New(h)
	tt := ui.NewTester(d.View, 940, 638)
	defer tt.Close()
	for _, size := range [][2]float32{{940, 638}, {864, 592}, {1200, 750}, {1440, 850}} {
		tt.Resize(size[0], size[1])
		tt.Advance(300 * time.Millisecond)
		left, a := tt.Find("刷新二维码")
		right, b := tt.Find("扫码投屏")
		if !a || !b {
			t.Fatal("未找到首页主要操作")
		}
		settings, ok := tt.Find("设置")
		if !ok || settings.W < 100 || settings.H < 40 || settings.X+settings.W > size[0] {
			t.Fatal("设置按钮过小或已超出窗口", settings)
		}
		offset := float64(left.X + left.W/2 + right.X + right.W/2 - size[0])
		if math.Abs(offset) > 4 {
			t.Errorf("窗口 %.0f，二维码和标题未对称排列，偏差 %.1f", size[0], offset)
		}
	}
}

func TestRenderedFrames(t *testing.T) {
	dir := os.Getenv("AIRLINK_SCREENSHOTS")
	if dir == "" {
		t.Skip("设置截图目录后运行")
	}
	n := lan.Network{Name: "以太网", Address: netip.MustParsePrefix("192.168.10.8/24")}
	h := session.New(n, netip.MustParseAddrPort("192.168.10.8:53125"), func(c context.Context, r session.Request, p session.Report) error { <-c.Done(); return c.Err() })
	defer h.Close()
	d := desktop.New(h)
	tt := ui.NewTester(d.View, 940, 638)
	defer tt.Close()
	save := func(name string) {
		tt.Advance(400 * time.Millisecond)
		f, e := os.Create(filepath.Join(dir, name+".png"))
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		if e = png.Encode(f, tt.Image()); e != nil {
			t.Fatal(e)
		}
	}

	choose := func(name string) {
		for _, key := range []string{"设置", "连接方式", name, "保存设置"} {
			if err := tt.Click(key); err != nil {
				t.Fatal(err)
			}
		}
	}
	choose("手机直投")
	save("direct")
	tt.Resize(864, 592)
	save("direct-compact")
	tt.Resize(1200, 750)
	save("direct-wide")
	tt.Resize(940, 638)
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	tt.Resize(864, 592)
	click("安装说明")
	save("help")
	click("知道了")
	click("连接日志")
	save("logs")
	click("关闭日志")
	tt.SetScale(1.5)
	save("direct-dpi")
	click("设置")
	save("quality-dpi")
	click("取消")
	tt.SetScale(1)
	tt.Resize(940, 638)
	for _, item := range []string{"设置", "电脑解码", "声音与延迟", "连接方式", "取消"} {
		if e := tt.Click(item); e != nil {
			t.Fatal(e)
		}
		if item != "取消" {
			save(map[string]string{"设置": "quality", "电脑解码": "decode", "声音与延迟": "sound", "连接方式": "modes"}[item])
		}
	}
	click("设置")
	click("声音与延迟")
	click("仅电脑播放")
	save("pc-audio")
	click("关于软件")
	save("about")
	click("scrcpy 许可")
	save("license")
	click("返回署名")
	click("取消")
	choose("ADB 免安装")
	save("fast")
	click("手动连接")
	save("manual")
	click("取消")
	if e := tt.Click("首次授权"); e != nil {
		t.Fatal(e)
	}
	save("pair")
}
