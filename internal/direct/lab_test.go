package direct

import (
	"airlink/internal/cast"
	"airlink/internal/monitor"
	"airlink/internal/player"
	"bytes"
	"context"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"
)

func TestAPKStreamWithJavaAndRenderer(t *testing.T) {
	java, bin, dir, hevc := os.Getenv("AIRLINK_JAVA"), os.Getenv("AIRLINK_CLASSES"), os.Getenv("AIRLINK_DIRECT_BIN"), os.Getenv("AIRLINK_LAB_HEVC")
	if java == "" || bin == "" || dir == "" || hevc == "" || os.Getenv("AIRLINK_TEST_WINDOW") != "1" {
		t.Skip("需要显式启用本机视频窗口")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 26*time.Second)
	defer cancel()
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	identity, e := NewIdentity(netip.MustParseAddr("127.0.0.1"))
	if e != nil {
		t.Fatal(e)
	}
	_, port, _ := net.SplitHostPort(l.Addr().String())
	cmd := player.Command(ctx, java, "-cp", bin, "io.airlink.lan.Loopback", port, identity.Pin, hevc)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	complete := make(chan error, 1)
	go func() { complete <- cmd.Wait(); l.Close() }()
	l.SetDeadline(time.Now().Add(8 * time.Second))
	bad, e := l.Accept()
	if e != nil {
		cancel()
		<-complete
		t.Fatal(e, output.String())
	}
	_, _, e = identity.ReadHello(bad)
	bad.Close()
	if e == nil {
		t.Fatal("证书不匹配时不应进入会话")
	}
	raw, e := l.Accept()
	if e != nil {
		cancel()
		<-complete
		t.Fatal(e, output.String())
	}
	defer raw.Close()
	c, k, e := identity.ReadHello(raw)
	if e != nil || k != "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
		t.Fatal("握手没有通过", e)
	}
	p := cast.Ultra()
	rotating := os.Getenv("AIRLINK_TEST_ROTATE") == "1"
	var theme player.WindowTheme
	theme.SetNight(rotating)
	ctx = player.WithWindowTheme(ctx, &theme)
	if rotating {
		p = cast.Native()
	}
	if v := os.Getenv("AIRLINK_TEST_DECODER"); v != "" {
		p.Decoder = v
	}
	if !p.Valid() {
		t.Fatal("未知解码模式")
	}
	if os.Getenv("AIRLINK_TEST_SILENT") == "1" {
		p.Audio = false
	}
	var samples []int
	var skipped int
	start := time.Now()
	var first time.Duration
	var last cast.Meter
	probe := monitor.New()
	defer probe.Close()
	var readGPU bool
	var peakGPU float64
	var dimensions [][2]int
	var bind cast.Bind
	liveDone := make(chan cast.Fields, 1)
	const liveFields = cast.Bitrate | cast.Sound
	if !rotating && p.Audio {
		bind = func(fields cast.Fields, apply cast.Apply) {
			if fields&liveFields == liveFields {
				q := p
				q.SetOutput(cast.Computer)
				q.Rate = 32
				go func() {
					liveDone <- apply(ctx, cast.Update{ID: 1, Fields: liveFields, Profile: q})
				}()
			}
		}
	}
	err := ReceiveLive(ctx, c, dir, p, func(m cast.Meter) {
		if !m.Playing {
			return
		}
		if first == 0 {
			first = time.Since(start)
		}
		if last.Width != m.Width || last.Height != m.Height {
			dimensions = append(dimensions, [2]int{m.Width, m.Height})
		}
		last = m
		if m.Sampled {
			if m.ProcessID != 0 {
				util := probe.Sample(m.ProcessID)
				readGPU = readGPU || util.GPUOK
				peakGPU = max(peakGPU, util.GPU)
			}
			samples = append(samples, m.FPS)
			// 同一播放进程内双向切换标题栏，转屏测试从夜间模式启动。
			switch len(samples) {
			case 1:
				theme.SetNight(!rotating)
			case 3:
				theme.SetNight(rotating)
			}
			skipped += m.Skipped
		}
	}, bind)
	appErr := <-complete
	if bind != nil {
		select {
		case applied := <-liveDone:
			if applied != liveFields || last.Sound != cast.Computer {
				t.Errorf("设置回执或监控状态不匹配，回执 %v，声音 %v", applied, last.Sound)
			} else {
				t.Log("持续播放时验证了码率和声音位置的双向指令与设置回执")
			}
		default:
			t.Errorf("缺少播放期间的设置回执 %v %v %s", err, appErr, output.String())
		}
	}
	t.Logf("测试开始至双方退出耗时 %v", time.Since(start))
	t.Logf("进程视频解码采样可用 %t，最高 %.1f%%", readGPU, peakGPU)
	t.Logf("实际解码 %s，显卡 %s，接收帧率 %d", last.Decoder, last.GPU, last.Received)
	if p.Decoder == "nvidia" && (last.Decoder != "NVIDIA D3D11VA" || last.GPU == "") {
		t.Error("未能使用 NVIDIA 硬件解码")
	}
	if p.Decoder == "disabled" && (last.Decoder != "软件解码" || last.GPU != "") {
		t.Error("未能完全切换到软件解码")
	}
	t.Logf("Java → TLS → AirLink → 本机播放 %d×%d，%s，%v fps，首帧 %s，合计跳帧 %d，%.1f Mbps，声音 %t", last.Width, last.Height, last.Decoder, samples, first, skipped, last.RateMbps, p.Audio)
	if rotating {
		if !p.IsNative() || last.Display.Panel.Width != 1200 || last.Display.Panel.Height != 2670 || last.Display.Panel != last.Display.Capture {
			t.Fatalf("转屏后原生尺寸错误 %+v", last.Display)
		}
		t.Logf("解码尺寸序列 %v", dimensions)
		if err != nil || appErr != nil || len(dimensions) != 5 || len(samples) < 13 || last.FPS < 85 || time.Since(start) > 16*time.Second {
			t.Fatal(err, appErr, output.String())
		}
		for i, v := range dimensions {
			if i%2 == 0 && v != [2]int{1200, 2670} || i%2 == 1 && v != [2]int{2670, 1200} {
				t.Fatal("旋转未生效")
			}
		}
		return
	}
	if last.Display.Panel.Width != 3840 || last.Display.Capture.Height != 2160 || last.Width != 2560 {
		t.Fatal("固定档未区分手机与视频分辨率", last.Display, last.Width, last.Height)
	}
	t.Logf("已检测屏幕 %s，共享区域 %s，实际视频 %d × %d", last.Display.Panel, last.Display.Capture, last.Width, last.Height)
	if err != nil || appErr != nil || len(samples) < 3 || last.Width != 2560 || last.Height != 1440 || last.FPS < 90 || last.Received < 100 || last.Source.Encoder != 144 || time.Since(start) > 6*time.Second {
		t.Fatal(err, appErr, output.String())
	}
}
