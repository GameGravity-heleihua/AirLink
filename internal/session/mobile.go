package session

import (
	"airlink/internal/diagnostic"
	"bytes"
	"crypto/subtle"
	"embed"
	"io"
	"net"
	"net/http"
	"net/netip"
	"time"
)

//go:embed app/*
var downloads embed.FS

//go:embed app.html
var appPage string

func servePackage(w http.ResponseWriter, r *http.Request) {
	file, e := downloads.Open("app/AirLink.apk")
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "application/vnd.android.package-archive")
	w.Header().Set("Content-Disposition", "attachment; filename=AirLink.apk")
	if r.Method == http.MethodGet {
		diagnostic.Occasionally("APP-INSTALL", 5*time.Second)
	}
	if data, ok := file.(io.ReadSeeker); ok {
		http.ServeContent(w, r, "AirLink.apk", time.Time{}, data)
		return
	}
	data, e := io.ReadAll(file)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, "AirLink.apk", time.Time{}, bytes.NewReader(data))
}

func (h *Hub) acceptPhone(c net.Conn) bool {
	peer := c.RemoteAddr().(*net.TCPAddr).AddrPort().Addr().Unmap()
	h.mu.Lock()
	identity := h.identity
	ok := !h.closed && identity != nil && h.view.Mode == Direct && h.view.Network.Contains(peer) && h.view.Phase == Idle
	h.mu.Unlock()
	if !ok {
		return false
	}
	stream, key, e := identity.ReadHello(c)
	if e != nil {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.view.Mode != Direct || h.view.Phase != Idle || !time.Now().Before(h.view.Deadline) || len(h.key) == 0 || subtle.ConstantTimeCompare([]byte(h.key), []byte(key)) != 1 {
		diagnostic.Occasionally("APP-DENIED", time.Second)
		return false
	}
	h.key = ""
	diagnostic.Event("APP-HELLO")
	h.launchLocked(peer, false, netip.AddrPort{}, "", stream)
	return true
}
