package direct

import (
	"airlink/internal/cast"
	"airlink/internal/player"
	"bytes"
	"context"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"
)

// 从手机真实协议代码发出三种声音请求，检查加密连接、PCM 内容和播放状态。
func TestJavaAudioNegotiation(t *testing.T) {
	java, bin := os.Getenv("AIRLINK_JAVA"), os.Getenv("AIRLINK_CLASSES")
	if java == "" || bin == "" {
		t.Skip("需用 verify.ps1 编译手机 Java 测试端")
	}
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	id, e := NewIdentity(netip.MustParseAddr("127.0.0.1"))
	if e != nil {
		t.Fatal(e)
	}
	_, port, _ := net.SplitHostPort(l.Addr().String())
	ctx, cancel := context.WithTimeout(t.Context(), 18*time.Second)
	defer cancel()
	cmd := player.Command(ctx, java, "-cp", bin, "io.airlink.lan.AudioLoopback", port, id.Pin)
	var log bytes.Buffer
	cmd.Stdout = &log
	cmd.Stderr = &log
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait(); l.Close() }()
	defer func() {
		if t.Failed() {
			cancel()
		}
		if err := <-done; err != nil {
			t.Error(err, log.String())
		}
	}()
	l.SetDeadline(time.Now().Add(15 * time.Second))
	for _, route := range []cast.AudioOutput{cast.Phone, cast.Both, cast.Computer} {
		c, e := l.Accept()
		if e != nil {
			t.Fatal(e)
		}
		defer c.Close()
		conn, k, e := id.ReadHello(c)
		if e != nil || k != "ABCDEFGHIJKLMNOPQRSTUVWXYZ" {
			t.Fatal(e)
		}
		p := cast.Native()
		if route == cast.Both {
			p.Width, p.Height = 1920, 1080
		}
		p.SetOutput(route)
		var offer bytes.Buffer
		if e := sendOffer(&offer, p, route != cast.Phone); e != nil {
			t.Fatal(e)
		}
		if route == cast.Phone {
			// 模拟只认识八字节格式的老电脑。
			offer.Bytes()[14] &^= 0x30
		}
		if _, e := conn.Write(offer.Bytes()); e != nil {
			t.Fatal(e)
		}
		next := func(kind byte) frame {
			t.Helper()
			f, e := readFrame(conn)
			if e != nil || f.kind != kind {
				t.Fatalf("%s 预期 %d 收到 %d，错误 %v", route, kind, f.kind, e)
			}
			return f
		}
		fmtFrame := next(Format)
		d, err := fmtFrame.display()
		if err != nil || (route == cast.Phone && len(fmtFrame.data) != 8) || (route != cast.Phone && (d.Panel.Width != 1440 || d.Panel.Height != 3200 || d.Capture.Width != 1080 || d.Capture.Height != 2400)) {
			t.Fatal("桌面和手机未正确区分兼容格式与原始尺寸", d, err)
		}
		profile, e := fmtFrame.profile(p)
		if e != nil || profile.Output(false) != route {
			t.Fatal(route, e)
		}
		if _, e := conn.Write([]byte{1}); e != nil {
			t.Fatal(e)
		}
		if p.Audio {
			pcm := next(PCM)
			if len(pcm.data) != 1920 || pcm.pts != 12345 {
				t.Fatal("音频时间戳或长度错误")
			}
			for i, v := range pcm.data {
				if v != byte(i%127) {
					t.Fatal("PCM 传输不一致")
				}
			}
		}
		if route == cast.Both {
			if profile.Width != 864 || profile.Height != 1920 {
				t.Fatal("固定档错误", profile)
			}
			ctl := mobileControl{stream: conn, extended: true}
			var update cast.Apply
			if e := ctl.announce(next(Capabilities), func(_ cast.Fields, send cast.Apply) { update = send }, true); e != nil || update == nil {
				t.Fatal("未收到实时设置能力", e)
			}
			q := p
			q.Width, q.Height = 0, 0
			done := make(chan cast.Fields, 1)
			go func() { done <- update(ctx, cast.Update{ID: 57, Fields: cast.Size, Profile: q}) }()
			if e := ctl.confirm(next(Applied), &p, &renderer{}); e != nil || <-done != cast.Size || !p.IsNative() {
				t.Fatal("切换原生模式回执失败", e)
			}
			changed := next(Format)
			video, e := changed.profile(p)
			if e != nil || video.Width != 1080 || video.Height != 2400 {
				t.Fatal("切回原生尺寸失败", video, e)
			}
		}
		if route == cast.Computer {
			if cap := next(Capabilities); cast.Fields(cap.data[0]) != cast.MobileFields {
				t.Fatal("实时调整能力协商失败")
			}
			next(Metrics)
			q := p
			q.SetOutput(cast.Both)
			q.Rate = 48
			q.FPS = 90
			cmd := mobilePacket(cast.Update{ID: 123, Fields: cast.Sound | cast.Bitrate | cast.Frames, Profile: q})
			if _, e := conn.Write(append(append([]byte{2, 2}, cmd...), 0)); e != nil {
				t.Fatal(e)
			}
			response := next(Applied)
			if !bytes.Equal(response.data, []byte{0, 0, 0, 123, byte(cast.Sound | cast.Bitrate)}) {
				t.Fatal("无法区分已生效与待重连选项")
			}
			next(LocalAudio)
		}
		next(Stop)
		c.Close()
	}
}
