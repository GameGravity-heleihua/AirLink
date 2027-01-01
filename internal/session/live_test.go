package session

import (
	"airlink/internal/cast"
	"airlink/internal/lan"
	"context"
	"net/netip"
	"testing"
	"time"
)

func waitView(t *testing.T, h *Hub, ready func(View) bool) View {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for time.Now().Before(until) {
		v := h.Snapshot()
		if ready(v) {
			return v
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("等待设置状态超时")
	return View{}
}

func TestLivePartialApplyAndRapidRevert(t *testing.T) {
	phone := netip.MustParseAddr("192.168.8.7")
	n := lan.Network{Address: netip.MustParsePrefix("192.168.8.6/24")}
	started := make(chan struct{})
	calls := make(chan cast.Update, 4)
	ack := make(chan cast.Fields, 4)
	h := New(n, netip.MustParseAddrPort("192.168.8.6:23576"), func(ctx context.Context, r Request, report Report) error {
		r.Bind(cast.WindowFields, func(ctx context.Context, u cast.Update) cast.Fields {
			calls <- u
			select {
			case yes := <-ack:
				return yes
			case <-ctx.Done():
				return 0
			}
		})
		report(phone, cast.Meter{Playing: true, Width: 1200, Height: 2670})
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})
	defer h.Close()
	h.Configure(Fast, cast.Native())
	if err := h.Manual("192.168.8.7:40401", ""); err != nil {
		t.Fatal(err)
	}
	<-started
	before := h.Snapshot()
	next := before.Profile
	next.FPS = 90
	next.Fit = "unscaled"
	next.OnTop = true
	h.SetProfile(next)
	receive := func() cast.Update {
		t.Helper()
		select {
		case u := <-calls:
			return u
		case <-time.After(time.Second):
			t.Fatal("没有发给播放器")
		}
		return cast.Update{}
	}
	u := receive()
	if u.Fields != cast.Fit|cast.Top || h.Snapshot().Profile != before.Profile {
		t.Fatal("未确认前不能改变已生效值")
	}
	ack <- cast.Fit
	v := waitView(t, h, func(v View) bool { return v.Applying == 0 })
	if v.Profile.Fit != "unscaled" || v.Profile.OnTop || v.Profile.FPS != 120 || v.Preferred() != next || v.Deferred() != cast.Top|cast.Frames || v.FailedFields != cast.Top {
		t.Fatal("未按实际确认区分即时与重连设置")
	}
	// 在重连前保存其他选项时，不应偷偷重试未确认的更改。
	next.Rate = 24
	h.SetProfile(next)
	if v := h.Snapshot(); v.Applying != 0 || v.FailedFields != cast.Top || v.Deferred() != cast.Top|cast.Frames|cast.Bitrate {
		t.Fatal("修改无关项时重试了未确认的设置")
	}
	// 用户主动取消并重新选择置顶后，允许再次尝试。
	next.Rate, next.OnTop = before.Profile.Rate, false
	h.SetProfile(next)
	if h.Snapshot().FailedFields != 0 {
		t.Fatal("取消置顶后未清除失败标记")
	}
	next.OnTop = true
	h.SetProfile(next)
	u = receive()
	if u.Fields != cast.Top {
		t.Fatal("不应该重复已确认的修改")
	}
	next.OnTop = false
	h.SetProfile(next)
	ack <- cast.Top
	u = receive()
	if u.Profile.OnTop || u.Fields != cast.Top {
		t.Fatal("丢失最后一次选择")
	}
	ack <- cast.Top
	v = waitView(t, h, func(v View) bool { return v.Applying == 0 })
	if v.Profile.OnTop || v.Deferred() != cast.Frames || v.Started != before.Started {
		t.Fatal("连续修改破坏会话")
	}
	h.Reset()
	if h.Snapshot().Profile != next || h.Snapshot().Available != 0 || h.Snapshot().Pending.Valid() {
		t.Fatal("重新连接参数不正确")
	}
}

func TestNoRestartForEquivalentOutput(t *testing.T) {
	p := cast.Native()
	q := p
	q.SetOutput(cast.Both)
	if p.Diff(q, false) != 0 || p.Diff(q, true) != cast.Sound {
		t.Fatal("未区分 ADB 和直投的默认声音行为")
	}
}

func TestVolumeOverrideIsLocalToThisCast(t *testing.T) {
	p := cast.Native()
	p.SetOutput(cast.Computer)
	v := View{Profile: p, Pending: p, Phase: Playing, Mode: Direct, LastApplied: cast.Sound | cast.Fit}
	v.Pending.Decoder = "nvidia"
	v.phoneVolumeChanged()
	if !v.ManualAudio || v.Profile.Output(false) != cast.Both || v.Preferred().Output(false) != cast.Both ||
		v.Deferred() != cast.Decoder || v.LastApplied != cast.Fit {
		t.Fatal("手动恢复媒体音量后，当前声音、其他待生效项或上次确认不正确")
	}
	other := v.Preferred()
	other.FPS = 90
	if v.ForNextCast(other).Output(false) != cast.Computer || v.Profile.Diff(other, false).Has(cast.Sound) {
		t.Fatal("仅修改画质时不应重设音量或改变下次投屏的播放位置")
	}
	if !v.Profile.Diff(p, false).Has(cast.Sound) {
		t.Fatal("无法再次选择仅电脑播放")
	}
	v.Pending.SetOutput(cast.Phone)
	if v.ForNextCast(v.Preferred()).Output(false) != cast.Phone {
		t.Fatal("明确选择仅手机播放时不应恢复仅电脑播放")
	}
}

func TestCancelDoesNotLeakResultsToAnotherSession(t *testing.T) {
	n := lan.Network{Address: netip.MustParsePrefix("192.168.8.6/24")}
	first := make(chan struct{})
	finished := make(chan struct{})
	h := New(n, netip.MustParseAddrPort("192.168.8.6:23576"), func(ctx context.Context, r Request, report Report) error {
		r.Bind(cast.WindowFields, func(ctx context.Context, u cast.Update) cast.Fields {
			close(first)
			<-ctx.Done()
			close(finished)
			return u.Fields
		})
		report(r.Peer, cast.Meter{Playing: true})
		<-ctx.Done()
		return ctx.Err()
	})
	defer h.Close()
	h.Configure(Fast, cast.Native())
	if err := h.Manual("192.168.8.7:40401", ""); err != nil {
		t.Fatal(err)
	}
	v := waitView(t, h, func(s View) bool { return s.Phase == Playing })
	q := v.Profile
	q.OnTop = true
	h.SetProfile(q)
	select {
	case <-first:
	case <-time.After(time.Second):
		t.Fatal("未派发设置")
	}
	h.Reset()
	h.Configure(Direct, cast.Smooth())
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("取消会话后旧请求仍未退出")
	}
	h.workers.Wait()
	if v := h.Snapshot(); v.Phase != Idle || v.Mode != Direct || v.Profile != cast.Smooth() || v.Applying != 0 || v.LastApplied != 0 || v.Pending.Valid() {
		t.Fatal("旧会话回执影响新会话")
	}
}

func TestNativeFollowsDifferentPhones(t *testing.T) {
	n := lan.Network{Address: netip.MustParsePrefix("192.168.8.6/24")}
	start := make(chan cast.Pixels, 2)
	h := New(n, netip.MustParseAddrPort("192.168.8.6:23576"), func(ctx context.Context, r Request, report Report) error {
		size := <-start
		if !r.Profile.IsNative() {
			t.Errorf("出现旧设备的固定尺寸 %+v", r.Profile)
		}
		report(r.Peer, cast.Meter{Playing: true, Width: size.Width, Height: size.Height, Display: cast.DisplayInfo{Panel: size, Capture: size}})
		<-ctx.Done()
		return ctx.Err()
	})
	defer h.Close()
	for _, size := range []cast.Pixels{{Width: 1080, Height: 2400}, {Width: 1440, Height: 3120}} {
		start <- size
		h.mu.Lock()
		h.launchLocked(netip.MustParseAddr("192.168.8.11"), false, netip.AddrPort{}, "")
		h.mu.Unlock()
		v := waitView(t, h, func(v View) bool { return v.Phase == Playing })
		if v.Meter.Display.Panel != size || !v.Profile.IsNative() {
			t.Fatal("原生分辨率没有跟随手机")
		}
		h.Reset()
		s := h.Snapshot()
		if !s.Profile.IsNative() || s.Meter.Display.Panel.Known() || s.Meter.Display.Capture.Known() {
			t.Fatal("断开后遗留设备尺寸")
		}
	}
}
