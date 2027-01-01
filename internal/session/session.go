// Package session 管理一次性二维码、手机来源校验与投屏会话。状态只保留在内存中。
package session

import (
	"airlink/internal/cast"
	"airlink/internal/diagnostic"
	"airlink/internal/direct"
	"airlink/internal/lan"
	"airlink/internal/link"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"
)

type Mode string

const (
	Direct Mode = "direct"
	Fast   Mode = "fast"
)

type Phase string

const (
	Idle       Phase = "idle"
	Pairing    Phase = "pairing"
	Connecting Phase = "connecting"
	Playing    Phase = "playing"
	Failed     Phase = "failed"
)

type View struct {
	ManualAudio                                    bool
	History                                        cast.History
	Available, Applying, FailedFields, LastApplied cast.Fields
	AppliedAt                                      time.Time

	Mode     Mode
	Phase    Phase
	Network  lan.Network
	QR       string
	Deadline time.Time
	Name     string
	Peer     netip.Addr
	Profile  cast.Profile
	Pending  cast.Profile
	Meter    cast.Meter
	Note     string
	Started  time.Time
}

func (v View) Busy() bool {
	return v.Phase == Playing || v.Phase == Connecting || v.Phase == Pairing
}

func (v View) Preferred() cast.Profile {
	if v.Pending.Valid() {
		return v.Pending
	}
	return v.Profile
}

func (h *Hub) SetProfile(p cast.Profile) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || !p.Valid() {
		return false
	}
	if h.view.Busy() {
		if p.Output(false) != cast.Both {
			h.view.ManualAudio = false
		}
		h.view.FailedFields &^= h.view.Preferred().Diff(p, h.view.Mode == Fast)
		h.view.LastApplied = 0
		h.view.AppliedAt = time.Time{}
		h.view.Pending = p
		h.applyLocked()
	} else {
		h.view.Profile = p
		h.view.Pending = cast.Profile{}
	}
	return true
}

type Request struct {
	Stream net.Conn
	Bind   cast.Bind

	Network lan.Network
	Mode    Mode
	Name    string
	Peer    netip.Addr
	Profile cast.Profile
	Grant   link.Grant
	Manual  netip.AddrPort
	PIN     string
}

type Report func(peer netip.Addr, meter cast.Meter)
type Runner func(context.Context, Request, Report) error

var NeedGrant = errors.New("需要首次授权")

type Hub struct {
	identity     *direct.Identity
	destinations []destination
	sequence     uint32

	gate       *gateway
	mu         sync.Mutex
	view       View
	addr       netip.AddrPort
	key        string
	generation uint64
	run        Runner
	stop       context.CancelFunc
	closed     bool
	workers    sync.WaitGroup
}

func New(network lan.Network, addr netip.AddrPort, run Runner) *Hub {
	h := &Hub{addr: addr, run: run}
	h.view = View{Network: network, Mode: Direct, Profile: cast.Native()}
	h.identity, _ = direct.NewIdentity(network.Local())
	h.resetLocked("")
	return h
}

func (h *Hub) Snapshot() View {
	h.mu.Lock()
	defer h.mu.Unlock()
	v := &h.view
	now := time.Now()
	if !h.closed && !v.Deadline.IsZero() && !now.Before(v.Deadline) {
		info := ""
		if v.Phase == Pairing {
			info = "授权码已过期，请重新生成"
		}
		h.resetLocked(info)
	}
	result := *v
	if result.Meter.Sampled && now.Sub(result.Meter.Updated) > 3*time.Second {
		result.Meter.Sampled = false
	}
	return result
}

func (h *Hub) resetLocked(note string) {
	h.generation++
	h.destinations = nil
	if h.stop != nil {
		h.stop()
		h.stop = nil
	}
	v := &h.view
	qr := link.Invite(h.addr)
	_, h.key, _ = strings.Cut(qr, "#")
	if v.Mode == Direct && h.identity != nil {
		qr = "http://" + h.addr.String() + "/app#AL1." + h.key + "." + h.identity.Pin
	}
	suffix := rand.Text()[:4]
	*v = View{Network: v.Network, Mode: v.Mode, Profile: v.ForNextCast(v.Preferred()), Phase: Idle, QR: qr,
		Name: "AirLink-" + suffix, Deadline: time.Now().Add(3 * time.Minute), Note: note}
}

func (h *Hub) Reset() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.closed {
		if h.view.Busy() {
			diagnostic.Event("CANCEL")
		}
		h.resetLocked("")
	}
}

func (h *Hub) Configure(mode Mode, p cast.Profile) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.view.Busy() || !p.Valid() || mode != Fast && mode != Direct {
		return false
	}
	if mode == Direct && h.identity == nil {
		id, e := direct.NewIdentity(h.view.Network.Local())
		if e != nil {
			return false
		}
		h.identity = id
	}
	change := h.view.Mode != mode
	h.view.Mode = mode
	h.view.Profile = p
	if change {
		h.resetLocked("")
	}
	return true
}

func (h *Hub) Close() {
	h.mu.Lock()
	h.closed = true
	h.generation++
	h.key = ""
	if h.stop != nil {
		h.stop()
	}
	h.mu.Unlock()
	h.workers.Wait()
}

func (h *Hub) Grant() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed || h.view.Mode != Fast || h.view.Busy() {
		return false
	}
	h.resetLocked("")
	h.key = ""
	h.launchLocked(netip.Addr{}, true, netip.AddrPort{}, "")
	return true
}

func (h *Hub) Manual(address, code string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.view.Mode != Fast {
		return errors.New("请先在设置中选择 ADB 免安装")
	}
	ep, err := netip.ParseAddrPort(strings.TrimSpace(address))
	if err != nil || ep.Port() < 1024 || !h.view.Network.Contains(ep.Addr()) {
		return errors.New("请输入同网段手机的 IP 和端口")
	}
	if code != "" && (len(code) != 6 || strings.Trim(code, "0123456789") != "") {
		return errors.New("配对码应为 6 位数字")
	}
	if h.closed || h.view.Busy() {
		return errors.New("请先停止当前连接")
	}
	h.resetLocked("")
	h.key = ""
	h.launchLocked(ep.Addr(), false, ep, code)
	return nil
}

// launchLocked 用代次隔离后台回调，避免结束旧会话时覆盖新手机的二维码。
func (h *Hub) launchLocked(peer netip.Addr, pair bool, address netip.AddrPort, pin string, stream ...net.Conn) {
	h.generation++
	current := h.generation
	if h.stop != nil {
		h.stop()
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.stop = cancel
	v := &h.view
	h.destinations = nil
	v.Available, v.Applying, v.FailedFields, v.LastApplied = 0, 0, 0, 0
	v.AppliedAt = time.Time{}
	v.ManualAudio = false
	v.Peer = peer
	v.Meter = cast.Meter{}
	v.History = cast.History{}
	v.Started = time.Time{}
	v.Note = "正在连接手机"
	v.QR = ""
	v.Deadline = time.Time{}
	v.Phase = Connecting
	req := Request{Network: v.Network, Mode: v.Mode, Name: v.Name, Peer: peer, Profile: v.Profile, Manual: address, PIN: pin}
	req.Bind = h.binder(ctx, current)
	if req.Mode == Direct && len(stream) > 0 {
		req.Stream = stream[0]
		v.Note = "已建立加密连接，请在手机上确认屏幕共享"
	}
	if pair {
		req.Grant = link.Authorization()
		v.QR = req.Grant.Payload()
		v.Phase = Pairing
		v.Note = "请用手机的无线调试扫码授权"
		v.Deadline = time.Now().Add(150 * time.Second)
	}
	report := func(ip netip.Addr, m cast.Meter) {
		h.mu.Lock()
		defer h.mu.Unlock()
		if current != h.generation || h.closed {
			return
		}
		if ip.IsValid() {
			v.Peer = ip
		}
		v.Deadline = time.Time{}
		v.QR = ""
		v.Meter = m
		v.History.Push(m)
		v.Note = m.Notice
		if m.Playing {
			if v.Phase != Playing {
				v.Started = time.Now()
			}
			v.Phase = Playing
			if m.PhoneAdjusted {
				v.phoneVolumeChanged()
			}
			if v.Pending.Valid() {
				h.applyLocked()
			}
			if m.Sampled {
				if req.Mode == Direct && m.Source.Draw > 0 {
					diagnostic.Event("MOTION", m.Source.Draw, m.Source.Encoder, m.Received, m.FPS)
				} else if req.Mode == Direct && m.Source.Panel > 0 {
					diagnostic.Occasionally("PIPELINE", 5*time.Second, m.Source.Panel, m.Source.Encoder, m.Received, m.FPS, m.Skipped)
				} else {
					diagnostic.Occasionally("APP-STATS", 10*time.Second, m.Width, m.Height, m.FPS, m.Skipped)
				}
			}
		} else {
			v.Phase = Connecting
		}
	}
	h.workers.Add(1)
	go func() {
		defer h.workers.Done()
		defer cancel()
		if req.Stream != nil {
			defer req.Stream.Close()
		}
		err := h.run(ctx, req, report)
		h.mu.Lock()
		defer h.mu.Unlock()
		if current != h.generation || h.closed {
			return
		}
		if req.Mode == Fast && errors.Is(err, NeedGrant) && !pair && !address.IsValid() {
			h.launchLocked(peer, true, netip.AddrPort{}, "")
			return
		}
		if err != nil && !errors.Is(err, context.Canceled) {
			if req.Mode == Direct && v.Phase == Playing && errors.Is(err, direct.ErrInterrupted) {
				diagnostic.Event("APP-DISCONNECTED")
				h.resetLocked("手机已断开，如需继续请重新扫码。")
				return
			}
			diagnostic.Event("FAIL")
			v.QR = ""
			v.Phase = Failed
			h.destinations = nil
			v.Available, v.Applying, v.FailedFields, v.LastApplied = 0, 0, 0, 0
			v.Profile = v.ForNextCast(v.Preferred())
			v.ManualAudio = false
			v.Pending = cast.Profile{}
			v.Note = err.Error()
			v.Deadline = time.Time{}
			return
		}
		diagnostic.Event("END")
		h.resetLocked("投屏已结束")
	}()
}

func (v View) Clock() string {
	d := time.Until(v.Deadline).Round(time.Second)
	if v.Phase == Playing {
		d = time.Since(v.Started)
	}
	n := max(0, int(d.Seconds()))
	return fmt.Sprintf("%02d:%02d", n/60, n%60)
}
