package direct

import (
	"airlink/internal/cast"
	"airlink/internal/diagnostic"
	"context"
	"net"
	"time"
)

func Receive(ctx context.Context, c net.Conn, dir string, target cast.Profile, report func(cast.Meter)) error {
	return ReceiveLive(ctx, c, dir, target, report, nil)
}

func ReceiveLive(ctx context.Context, c net.Conn, dir string, target cast.Profile, report func(cast.Meter), bind cast.Bind) error {
	if c == nil {
		return ErrInterrupted
	}
	defer c.Close()
	done := context.AfterFunc(ctx, func() { c.Close() })
	defer done()
	c.SetWriteDeadline(time.Now().Add(4 * time.Second))
	if err := sendOffer(c, target, bind != nil); err != nil {
		return ErrInterrupted
	}
	mobile := mobileControl{stream: c}
	videoLimits := target
	c.SetReadDeadline(time.Now().Add(110 * time.Second))
	diagnostic.Event("APP-READY")
	var out *renderer
	var running cast.Profile
	var first bool
	var start time.Time
	for {
		f, e := readFrame(c)
		if e != nil {
			return controlError(ctx, out, e)
		}
		now := time.Now()
		if out != nil {
			c.SetReadDeadline(now.Add(14 * time.Second))
		}
		switch f.kind {
		case Stop:
			diagnostic.Event("APP-STOP")
			return nil
		case Failure:
			diagnostic.Event("APP-ERROR", int(f.data[0]))
			switch f.data[0] {
			case 5:
				return ErrAudioGrant
			case 6:
				return ErrSpeaker
			case 7:
				return ErrAudioLost
			}
			return ErrEncoder
		case Ping:
			continue
		case Capabilities:
			if out == nil || mobile.announce(f, bind, running.Audio) != nil {
				return ErrWire
			}
			continue
		case Applied:
			if out == nil || mobile.confirm(f, &videoLimits, out) != nil {
				return ErrWire
			}
			continue
		case LocalAudio:
			if out == nil || (!mobile.ready && running.Output(false) != cast.Computer) {
				return ErrWire
			}
			out.localAudio.Store(true)
			diagnostic.Event("APP-LOCAL-AUDIO")
			continue
		case Metrics:
			if out == nil {
				return ErrWire
			}
			stat, err := f.stats()
			if err != nil {
				return err
			}
			out.source.Store(&stat)
			if running.Output(false) == cast.Computer || mobile.ready {
				if err = mobile.write([]byte{2}); err != nil {
					return ErrInterrupted
				}
			}
			continue
		case Format:
			profile, err := f.profile(videoLimits)
			if err != nil {
				return err
			}
			display, _ := f.display() // profile 已验证完整报文。
			creating := out == nil
			if creating {
				mobile.extended = display.Capture.Known()
				running = profile
				diagnostic.Event("APP-FORMAT", profile.Width, profile.Height, profile.FPS)
				if profile.Output(false) == cast.Computer {
					diagnostic.Event("APP-PC-AUDIO")
				} else if profile.Audio {
					diagnostic.Event("APP-AUDIO")
				} else if target.Audio {
					diagnostic.Event("APP-MUTE")
				}
				if report != nil {
					report(cast.Meter{Notice: "手机已确认共享，正在接收第一帧"})
				}
				out, err = openRenderer(ctx, dir, profile, func(m cast.Meter) {
					if !first {
						first = true
						diagnostic.Event("VIDEO")
					}
					if profile.Codec != target.Codec {
						m.Notice = "手机编码器已切换到兼容格式"
					}
					if target.Audio && !profile.Audio {
						m.Notice = "仅共享画面，系统音频未开启"
					}
					if report != nil {
						report(m)
					}
				}, func() { c.Close() }, bind)
				if err != nil {
					return err
				}
				defer out.close()
				start = time.Now()
				c.SetReadDeadline(start.Add(14 * time.Second))
			} else {
				if profile.Audio != running.Audio || profile.Codec != running.Codec {
					return ErrWire
				}
				diagnostic.Event("APP-RESIZE", profile.Width, profile.Height)
			}
			if mobile.extended != display.Capture.Known() {
				return ErrWire
			}
			out.display.Store(&display)
			if display.Panel.Known() {
				diagnostic.Event("DISPLAY", display.Panel.Width, display.Panel.Height, display.Capture.Width, display.Capture.Height)
			}
			out.video.SetWriteDeadline(time.Now().Add(4 * time.Second))
			if err = writeSession(out.video, profile, creating); err != nil {
				return controlError(ctx, out, err)
			}
			if creating {
				c.SetWriteDeadline(time.Now().Add(3 * time.Second))
				if _, err = c.Write([]byte{1}); err != nil {
					return ErrInterrupted
				}
			}
			continue
		}
		if out == nil {
			return ErrWire
		}
		if !out.online.Load() && now.Sub(start) > 12*time.Second {
			return ErrPlay
		}
		dest := out.video
		if f.kind == PCM {
			dest = out.audio
			if dest == nil {
				continue
			}
		}
		out.traffic.record(f.kind, len(f.data))
		dest.SetWriteDeadline(now.Add(3 * time.Second))
		if e = writeUnit(dest, f); e != nil {
			return controlError(ctx, out, e)
		}
	}
}
