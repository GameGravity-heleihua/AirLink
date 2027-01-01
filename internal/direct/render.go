package direct

import (
	"airlink/internal/brand"
	"airlink/internal/cast"
	"airlink/internal/player"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

type renderer struct {
	display      atomic.Pointer[cast.DisplayInfo]
	source       atomic.Pointer[cast.Source]
	traffic      traffic
	video, audio net.Conn
	abort        context.CancelFunc
	done         chan struct{}
	online       atomic.Bool
	localAudio   atomic.Bool
	liveSound    atomic.Pointer[cast.AudioOutput]
	normal       atomic.Bool
}

func (r *renderer) close() {
	if r.video != nil {
		r.video.Close()
	}
	if r.audio != nil {
		r.audio.Close()
	}
	select {
	case <-r.done:
	case <-time.After(240 * time.Millisecond):
		r.abort()
		<-r.done
	}
	r.abort()
}

// 仅在本机回环接口等待自带播放器。每次启动使用新凭据，窗口关闭立即终止手机会话。
func openRenderer(ctx context.Context, dir string, p cast.Profile, report func(cast.Meter), onExit func(), bind cast.Bind) (*renderer, error) {
	l, e := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if e != nil {
		return nil, ErrPlay
	}
	defer l.Close()
	sub, cancel := context.WithCancel(ctx)
	r := &renderer{abort: cancel, done: make(chan struct{})}
	args := append(p.RenderArgs(), "--window-title="+brand.WindowTitle)
	if p.Audio {
		args = append(args, "--audio-codec=raw")
	}
	cmd := player.Command(sub, filepath.Join(dir, "scrcpy.exe"), args...)
	var session [16]byte
	rand.Read(session[:])
	ticket := hex.EncodeToString(session[:])
	for _, s := range p.DecoderEnv(os.Environ()) {
		k, _, _ := strings.Cut(s, "=")
		if !strings.HasPrefix(strings.ToUpper(k), "AIRLINK_RENDER_") && !strings.EqualFold(k, "ADB") {
			cmd.Env = append(cmd.Env, s)
		}
	}
	cmd.Env = append(cmd.Env, fmt.Sprintf("AIRLINK_RENDER_PORT=%d", l.Addr().(*net.TCPAddr).Port), "AIRLINK_RENDER_TICKET="+ticket, "ADB="+filepath.Join(dir, "no-debug-service"))
	var stats player.Reporter
	windowSettings := player.WindowSettings(sub, cmd, bind)
	lines := &player.Lines{OnLine: func(line string) {
		windowSettings(line)
		now := time.Now()
		m, ok := stats.Parse(line, now)
		if !ok || !m.Playing || m.Width == 0 {
			return
		}
		if !r.online.Swap(true) {
			r.traffic.sample(now)
		}
		m.ProcessID = uint32(cmd.Process.Pid)
		if m.Sampled {
			m.RateMbps, m.Received, m.RateKnown = r.traffic.sample(now)
		}
		if d := r.display.Load(); d != nil {
			m.Display = *d
		}
		m.Codec = p.Codec
		m.Sound = p.Output(false)
		if current := r.liveSound.Load(); current != nil {
			m.Sound = *current
		}
		if r.localAudio.Load() {
			m.PhoneAdjusted = true
			m.Sound = cast.Both
			m.Notice = "手机媒体音量已手动调整"
		}
		if p.Decoder == "nvidia" && !strings.HasPrefix(m.Decoder, "NVIDIA") {
			m.Notice = "NVIDIA 硬解不可用，当前已回退到 " + m.Decoder
		}
		if status := r.source.Load(); status != nil {
			m.Source = *status
		}
		if report != nil {
			report(m)
		}
	}}
	cmd.Stdout = lines
	cmd.Stderr = lines
	if e = cmd.Start(); e != nil {
		cancel()
		return nil, ErrPlay
	}
	go func() {
		err := cmd.Wait()
		r.normal.Store(err == nil)
		l.Close()
		close(r.done)
		onExit()
	}()
	deadline := time.Now().Add(7 * time.Second)
	l.SetDeadline(deadline)
	for r.video == nil || p.Audio && r.audio == nil {
		c, err := l.AcceptTCP()
		if err != nil {
			cancel()
			r.close()
			return nil, ErrPlay
		}
		var h [33]byte
		c.SetReadDeadline(minDeadline(deadline, time.Now().Add(time.Second)))
		if _, e = io.ReadFull(c, h[:]); e != nil || subtle.ConstantTimeCompare(h[1:], []byte(ticket)) != 1 {
			c.Close()
			continue
		}
		c.SetReadDeadline(time.Time{})
		switch {
		case h[0] == 1 && r.video == nil:
			r.video = c
		case h[0] == 2 && p.Audio && r.audio == nil:
			r.audio = c
		default:
			c.Close()
		}
	}
	if r.audio != nil {
		if _, e = io.WriteString(r.audio, "\x00raw"); e != nil {
			r.close()
			return nil, ErrPlay
		}
	}
	return r, nil
}
func minDeadline(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
func controlError(ctx context.Context, r *renderer, e error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if r != nil {
		select {
		case <-r.done:
			if r.normal.Load() && r.online.Load() {
				return nil
			}
			return ErrPlay
		default:
		}
	}
	if errors.Is(e, ErrWire) {
		return e
	}
	return ErrInterrupted
}
