package session_test

import (
	"airlink/internal/cast"
	"airlink/internal/lan"
	"airlink/internal/session"
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"
)

var desk = netip.MustParseAddrPort("192.168.3.40:47000")
var network = lan.Network{Name: "Ethernet", Address: netip.MustParsePrefix("192.168.3.40/24")}

func TestADBRequiresExplicitChoice(t *testing.T) {
	h := session.New(network, desk, func(ctx context.Context, r session.Request, _ session.Report) error {
		<-ctx.Done()
		return ctx.Err()
	})
	defer h.Close()
	first := h.Snapshot()
	if first.Mode != session.Direct || !strings.Contains(first.QR, "/app#AL1.") {
		t.Fatal("首次启动应只显示手机直投")
	}
	if h.Grant() || h.Manual("192.168.3.45:43212", "") == nil || h.Snapshot().QR != first.QR {
		t.Fatal("直投模式不能直接发起 ADB")
	}
	if !h.Configure(session.Fast, cast.Native()) || !h.Grant() || h.Snapshot().Phase != session.Pairing {
		t.Fatal("明确切换后应可用 ADB 授权")
	}
	h.Reset()
	if !h.Configure(session.Direct, cast.Native()) || h.Snapshot().QR == first.QR {
		t.Fatal("切回直投要重新生成二维码")
	}
}

func TestPackageAndAppLandingPage(t *testing.T) {
	h := session.New(network, desk, nil)
	defer h.Close()
	first := h.Snapshot()
	base, _, _ := strings.Cut(first.QR, "#")
	get := func(url, peer string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, url, nil)
		req.RemoteAddr = peer + ":41120"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	page := get(base, "192.168.3.42")
	if page.Code != 200 || !strings.Contains(page.Body.String(), "airlink://") || !strings.Contains(page.Body.String(), "/AirLink.apk") || strings.Contains(page.Body.String(), first.QR) {
		t.Fatal("安装页面不能启动手机应用或获取安装包")
	}
	apk := "http://" + desk.String() + "/AirLink.apk"
	if get(apk, "192.168.4.42").Code != http.StatusForbidden {
		t.Fatal("不应向其他子网提供下载")
	}
	if os.Getenv("AIRLINK_CHECK_KIT") == "1" {
		a := get(apk, "192.168.3.42")
		if a.Code != 200 || a.Header().Get("Content-Type") != "application/vnd.android.package-archive" || a.Body.Len() < 100000 || !strings.HasPrefix(a.Body.String(), "PK") {
			t.Fatal("嵌入的安装包不可用")
		}
	}
	if first.QR != h.Snapshot().QR {
		t.Fatal("下载不应消耗本次投屏邀请")
	}
}

func call(h http.Handler, action, token, ip, origin string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://"+desk.String()+action, nil)
	r.RemoteAddr = ip + ":42222"
	r.Header.Set("X-AirLink", token)
	r.Header.Set("Origin", origin)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestCameraJoinIsPrivateBoundAndSingleUse(t *testing.T) {
	requests := make(chan session.Request, 3)
	stopped := make(chan struct{})
	fn := func(c context.Context, req session.Request, report session.Report) error {
		requests <- req
		<-c.Done()
		close(stopped)
		return c.Err()
	}
	h := session.New(network, desk, fn)
	defer h.Close()
	h.Configure(session.Fast, cast.Native())
	snap := h.Snapshot()
	base, key, ok := strings.Cut(snap.QR, "#")
	if !ok || !strings.HasPrefix(base, "http://"+desk.String()+"/") {
		t.Fatal("缺少可扫码入口")
	}
	origin := strings.TrimSuffix(base, "/")
	phone := "192.168.3.42"
	for _, tc := range []struct{ k, ip, origin string }{{key, phone, "https://invalid.test"}, {key, "192.168.6.1", origin}, {"", phone, origin}, {key + "U", phone, origin}, {key, "127.0.0.1", origin}} {
		if w := call(h, "/join", tc.k, tc.ip, tc.origin); w.Code == 200 {
			t.Errorf("应拒绝非法请求 %s", tc.ip)
		}
	}
	w := call(h, "/join", key, phone, origin)
	if w.Code != 200 || strings.Contains(w.Body.String(), key) {
		t.Fatal(w.Code)
	}
	select {
	case r := <-requests:
		if r.Peer.String() != phone || r.Profile != cast.Native() || r.Mode != session.Fast {
			t.Fatal("启动的手机或画质不正确")
		}
	case <-time.After(time.Second):
		t.Fatal("未启动接收")
	}
	if call(h, "/join", key, phone, origin).Code != 200 {
		t.Fatal("同一手机刷新应幂等")
	}
	if call(h, "/stop", key, "192.168.3.39", origin).Code == 200 {
		t.Fatal("其他手机不应能停止或接手")
	}
	if call(h, "/stop", key, phone, origin).Code != 200 {
		t.Fatal("手机不能停止")
	}
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("接收未停止")
	}
	if w = call(h, "/join", key, phone, origin); w.Code == 200 {
		t.Error("投屏结束后旧码应该失效")
	}
	if len(requests) > 0 {
		t.Fatal("重复启动")
	}
}

func TestFastScanOnlyAsksForSystemGrantWhenMissing(t *testing.T) {
	events := make(chan session.Request, 4)
	run := func(c context.Context, r session.Request, update session.Report) error {
		events <- r
		if r.Grant.Service == "" {
			return session.NeedGrant
		}
		<-c.Done()
		update(r.Peer, cast.Meter{Playing: true, FPS: 60})
		return c.Err()
	}
	h := session.New(network, desk, run)
	defer h.Close()
	if !h.Configure(session.Fast, cast.Ultra()) {
		t.Fatal("不能配置画质")
	}
	_, k, _ := strings.Cut(h.Snapshot().QR, "#")
	origin := "http://" + desk.String()
	if w := call(h, "/join", k, "192.168.3.45", origin); w.Code != 200 {
		t.Fatal(w.Code)
	}
	for i := 0; i < 2; i++ {
		select {
		case r := <-events:
			if r.Peer.String() != "192.168.3.45" || r.Profile.FPS != 144 || (i == 1) != (r.Grant.Secret != "") {
				t.Fatal("与首次扫码手机不一致")
			}
		case <-time.After(time.Second):
			t.Fatal("未进入系统授权流程")
		}
	}
	snap := h.Snapshot()
	if snap.Phase != session.Pairing || !strings.HasPrefix(snap.QR, "WIFI:T:ADB;") {
		t.Fatal("没有展示系统授权码")
	}
	w := call(h, "/status", k, "192.168.3.45", origin)
	if w.Code != 200 || strings.Contains(w.Body.String(), "studio-") || strings.Contains(w.Body.String(), "ADB;") {
		t.Fatal("不能向 HTTP 网页透露口令")
	}
	h.Reset()
	if h.Snapshot().Phase != session.Idle {
		t.Fatal("旧会话覆盖了新二维码")
	}
}

func TestPhonePageCanJoinAndStopWithoutExternalURL(t *testing.T) {
	h := session.New(network, desk, nil)
	defer h.Close()
	r := httptest.NewRequest("GET", "http://"+desk.String()+"/", nil)
	r.RemoteAddr = "192.168.3.90:47001"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	page := w.Body.String()
	if w.Code != 200 || !strings.Contains(page, "/join") || !strings.Contains(page, "/stop") || strings.Contains(page, "https://") || strings.Contains(page, h.Snapshot().QR) {
		t.Error("手机页面必须独立可用，不加载外部资源")
	}
}

func TestCameraReconnectNeverReissuesGrantToAuthorizedPhone(t *testing.T) {
	reqs := make(chan session.Request, 4)
	h := session.New(network, desk, func(ctx context.Context, r session.Request, notify session.Report) error {
		reqs <- r
		notify(r.Peer, cast.Meter{Playing: true, Width: 1200, Height: 2670})
		<-ctx.Done()
		return ctx.Err()
	})
	defer h.Close()
	h.Configure(session.Fast, cast.Native())
	phone := "192.168.3.55"
	for i := 0; i < 2; i++ {
		_, key, _ := strings.Cut(h.Snapshot().QR, "#")
		if w := call(h, "/join", key, phone, "http://"+desk.String()); w.Code != 200 {
			t.Fatal(w.Code)
		}
		req := <-reqs
		if req.Mode != session.Fast || req.Grant.Service != "" || req.Peer.String() != phone {
			t.Fatal("授权后相机扫码不应重新配对")
		}
		until := time.Now().Add(time.Second)
		for h.Snapshot().Phase != session.Playing && time.Now().Before(until) {
			time.Sleep(time.Millisecond)
		}
		if h.Snapshot().Phase != session.Playing {
			t.Fatal("没有开始镜像")
		}
		h.Reset()
	}
}

func TestAppRejectsWebUseOfPrivateTicket(t *testing.T) {
	h := session.New(network, desk, func(ctx context.Context, r session.Request, report session.Report) error {
		report(r.Peer, cast.Meter{Playing: true})
		return context.Canceled
	})
	defer h.Close()
	if !h.Configure(session.Direct, cast.Native()) {
		t.Fatal("直投不可用")
	}
	first := h.Snapshot()
	_, k, _ := strings.Cut(first.QR, "#AL1.")
	k, _, _ = strings.Cut(k, ".")
	if result := call(h, "/join", k, "192.168.3.45", "http://"+desk.String()); result.Code == 200 {
		t.Fatal("禁止从普通网页直接进入应用加密通道")
	}
	if h.Snapshot().QR != first.QR {
		t.Fatal("未认证请求不应改变二维码")
	}
}

func TestSettingsDuringPlaybackApplyOnlyOnNewConnection(t *testing.T) {
	first := make(chan session.Request, 2)
	h := session.New(network, desk, func(ctx context.Context, r session.Request, _ session.Report) error {
		first <- r
		<-ctx.Done()
		return ctx.Err()
	})
	defer h.Close()
	h.Configure(session.Fast, cast.Native())
	start := func() session.Request {
		_, k, _ := strings.Cut(h.Snapshot().QR, "#")
		if call(h, "/join", k, "192.168.3.45", "http://"+desk.String()).Code != 200 {
			t.Fatal("启动失败")
		}
		return <-first
	}
	before := start()
	next := cast.Ultra()
	next.Decoder = "disabled"
	if !h.SetProfile(next) || h.Snapshot().Profile != before.Profile || h.Snapshot().Preferred() != next || !h.Snapshot().Busy() {
		t.Fatal("不应在连接中途重置播放器")
	}
	h.Reset()
	if start().Profile != next {
		t.Fatal("下次投屏没有应用设置")
	}
}
