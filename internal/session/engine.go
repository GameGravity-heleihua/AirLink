package session

import (
	"airlink/internal/bridge"
	"airlink/internal/cast"
	"airlink/internal/diagnostic"
	"airlink/internal/direct"
	"airlink/internal/player"
	"context"
	"errors"
	"net/netip"
	"time"
)

type Engine struct {
	Dir   string
	Theme player.WindowTheme
}

// Run 只有选择 ADB 模式才会启动调试服务。
func (e *Engine) Run(ctx context.Context, r Request, report Report) error {
	ctx = player.WithWindowTheme(ctx, &e.Theme)
	if r.Mode == Direct {
		return direct.ReceiveLive(ctx, r.Stream, e.Dir, r.Profile, func(m cast.Meter) { report(r.Peer, m) }, r.Bind)
	}
	if r.Mode != Fast {
		return errors.New("请选择有效的连接方式")
	}
	diagnostic.Event("FAST")
	adb, err := bridge.Open(ctx, e.Dir, r.Network)
	if err != nil {
		diagnostic.Event("ADB-ERROR")
		return err
	}
	defer adb.Close()
	peer := r.Peer
	var serial string
	switch {
	case r.Manual.IsValid():
		if r.PIN != "" {
			serial, err = adb.PairCode(ctx, r.Manual, r.PIN)
		} else {
			serial, err = adb.Connect(ctx, r.Manual)
		}
	case r.Grant.Service != "":
		diagnostic.Event("GRANT")
		serial, err = adb.Pair(ctx, r.Grant, r.Peer, func(ip netip.Addr) {
			diagnostic.Event("PAIR")
			peer = ip
			report(ip, cast.Meter{Notice: "正在完成安卓授权"})
		})
	default:
		diagnostic.Event("SEARCH")
		serial, err = adb.Reconnect(ctx, r.Peer, "", 4*time.Second)
		if errors.Is(err, bridge.ErrAuth) || errors.Is(err, bridge.ErrOffline) {
			return NeedGrant
		}
	}
	if err != nil {
		if ctx.Err() == nil {
			diagnostic.Event("ADB-ERROR")
		}
		return err
	}
	diagnostic.Event("GRANTED")
	display := adb.Screen(ctx, serial)
	if display.Panel.Known() {
		diagnostic.Event("DISPLAY", display.Panel.Width, display.Panel.Height, display.Capture.Width, display.Capture.Height)
	}
	report(peer, cast.Meter{Notice: "已授权，正在接收第一帧", Display: display})
	seen := false
	return adb.MirrorLive(ctx, serial, r.Profile, func(m cast.Meter) {
		m.Display = display
		m.Display.Panel = display.Panel.OrientedLike(m.Width, m.Height)
		m.Display.Capture = display.Capture.OrientedLike(m.Width, m.Height)
		if !seen && m.Playing {
			diagnostic.Event("MIRROR")
			seen = true
		}
		report(peer, m)
	}, r.Bind)
}
