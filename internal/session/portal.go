package session

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"airlink/internal/diagnostic"
	"airlink/internal/lan"
)

type Portal struct {
	*Hub
	server *http.Server
}

func Listen(network lan.Network, run Runner) (*Portal, error) {
	// 优先固定局域网端口，被占用时改用系统分配的端口。
	l, e := net.ListenTCP("tcp4", net.TCPAddrFromAddrPort(netip.AddrPortFrom(network.Local(), 19771)))
	if e != nil {
		l, e = net.ListenTCP("tcp4", net.TCPAddrFromAddrPort(netip.AddrPortFrom(network.Local(), 0)))
	}
	if e != nil {
		return nil, e
	}
	h := New(network, l.Addr().(*net.TCPAddr).AddrPort(), run)
	if h.identity == nil {
		l.Close()
		return nil, errors.New("无法准备局域网证书")
	}
	h.gate = newGateway(l, h.acceptPhone)
	s := &http.Server{Handler: h, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 4 * time.Second,
		WriteTimeout: 4 * time.Second, IdleTimeout: 10 * time.Second, MaxHeaderBytes: 8192}
	p := &Portal{h, s}
	diagnostic.Event("READY")
	go func() { _ = s.Serve(h.gate) }()
	return p, nil
}

func (p *Portal) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = p.server.Shutdown(ctx)
	p.Hub.Close()
}

type phoneView struct {
	Name    string `json:"name"`
	Phase   Phase  `json:"phase"`
	Mode    Mode   `json:"mode"`
	Note    string `json:"note"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	FPS     int    `json:"fps"`
	Sampled bool   `json:"sampled"`
}

func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	remote, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil || r.Host != h.addr.String() {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	peer := remote.Addr().Unmap()
	h.mu.Lock()
	allowed := h.view.Network.Contains(peer)
	h.mu.Unlock()
	if !allowed {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/app" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(appPage))
		return
	}
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && r.URL.Path == "/AirLink.apk" {
		servePackage(w, r)
		return
	}
	if r.Method == http.MethodGet && r.URL.Path == "/" {
		diagnostic.Occasionally("PAGE", time.Second)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(phonePage))
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+h.addr.String() || r.ContentLength != 0 ||
		r.URL.RawQuery != "" || strings.EqualFold(r.Header.Get("Sec-Fetch-Site"), "cross-site") {
		diagnostic.Occasionally("BAD-ORIGIN", 10*time.Second)
		w.WriteHeader(403)
		return
	}
	var result phoneView
	h.mu.Lock()
	v := &h.view
	if h.closed || v.Mode == Direct || len(h.key) == 0 || subtle.ConstantTimeCompare([]byte(h.key), []byte(r.Header.Get("X-AirLink"))) != 1 ||
		(!v.Deadline.IsZero() && !time.Now().Before(v.Deadline)) || v.Peer.IsValid() && v.Peer != peer {
		h.mu.Unlock()
		diagnostic.Occasionally("EXPIRED", 20*time.Second)
		w.WriteHeader(http.StatusGone)
		return
	}
	switch r.URL.Path {
	case "/join":
		if v.Phase == Idle {
			diagnostic.Event("JOIN")
			h.launchLocked(peer, false, netip.AddrPort{}, "")
		}
	case "/status":
		if v.Peer != peer {
			h.mu.Unlock()
			w.WriteHeader(410)
			return
		}
		if v.Phase == Connecting {
			diagnostic.Occasionally("POLL", 20*time.Second)
		}
	case "/stop":
		if v.Peer != peer {
			h.mu.Unlock()
			w.WriteHeader(410)
			return
		}
		diagnostic.Event("STOP")
		h.resetLocked("手机已停止投屏")
	default:
		h.mu.Unlock()
		w.WriteHeader(404)
		return
	}
	m := v.Meter
	result = phoneView{v.Name, v.Phase, v.Mode, v.Note, m.Width, m.Height, m.FPS, m.Sampled && time.Since(m.Updated) < 3*time.Second}
	h.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}
