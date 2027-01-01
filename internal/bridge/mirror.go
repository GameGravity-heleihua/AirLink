package bridge

import (
	"airlink/internal/cast"
	"airlink/internal/player"
	"context"
	"errors"
	"net/netip"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var postMessage = windows.NewLazySystemDLL("user32.dll").NewProc("PostMessageW")
var closeWindow = windows.NewCallback(func(hwnd windows.HWND, target *uint32) uintptr {
	var pid uint32
	_, _ = windows.GetWindowThreadProcessId(hwnd, &pid)
	if pid == *target {
		postMessage.Call(uintptr(hwnd), 0x10, 0, 0)
	}
	return 1
})

// Mirror 固定只读模式。先请求窗口正常关闭，只有子进程不响应时才由超时机制终止它。
func (s *Server) Mirror(ctx context.Context, serial string, p cast.Profile, report func(cast.Meter)) error {
	return s.MirrorLive(ctx, serial, p, report, nil)
}

func (s *Server) MirrorLive(ctx context.Context, serial string, p cast.Profile, report func(cast.Meter), bind cast.Bind) error {
	hp, e := netip.ParseAddrPort(serial)
	if e != nil || !s.network.Contains(hp.Addr()) || hp.Port() < 1024 {
		return ErrOffline
	}
	for attempt := 0; attempt < 2; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		run, stop := context.WithCancel(ctx)
		cmd := s.command(run, "scrcpy.exe", p.Scrcpy(serial)...)
		cmd.Env = p.DecoderEnv(cmd.Env)
		windowSettings := player.WindowSettings(run, cmd, bind)
		cmd.Cancel = func() error {
			pid := uint32(cmd.Process.Pid)
			return windows.EnumWindows(closeWindow, unsafe.Pointer(&pid))
		}
		timer := time.AfterFunc(20*time.Second, stop)
		var stats player.Reporter
		var seen, unsupported, lost, noAudio bool
		log := &player.Lines{OnLine: func(line string) {
			windowSettings(line)
			lower := strings.ToLower(line)
			if strings.Contains(lower, "encoder") || strings.Contains(lower, "mediacodec") || strings.Contains(lower, "video codec") || strings.Contains(lower, "decoder error") {
				unsupported = true
			}
			if strings.Contains(lower, "device disconnected") || strings.Contains(lower, "device offline") {
				lost = true
			}
			if strings.Contains(lower, "audio disabled") || strings.Contains(lower, "audio capture failed") {
				noAudio = true
			}
			if m, changed := stats.Parse(line, time.Now()); changed && m.Playing {
				m.ProcessID = uint32(cmd.Process.Pid)
				if !seen {
					timer.Stop()
					seen = true
				}
				m.Codec = p.Codec
				m.Sound = p.Output(true)
				if p.Decoder == "nvidia" && !strings.HasPrefix(m.Decoder, "NVIDIA") {
					m.Notice = "NVIDIA 硬解不可用，当前已回退到 " + m.Decoder
				}
				if attempt > 0 {
					m.Notice = "已切换为兼容画质"
				}
				if noAudio && p.Audio {
					m.Sound = cast.Phone
					m.Notice = "手机不支持当前音频转发"
				}
				if report != nil {
					report(m)
				}
			}
		}}
		cmd.Stdout = log
		cmd.Stderr = log
		err := cmd.Run()
		timeout := run.Err() != nil
		timer.Stop()
		stop()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if lost || cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 2 {
			return errors.New("手机已断开，请检查局域网后重新扫码")
		}
		if err == nil {
			return nil
		}
		if noAudio && p.Output(true) == cast.Computer {
			return errors.New("系统输出转发不可用，请解锁手机后重试或更改声音播放位置")
		}
		if !seen && attempt == 0 && (unsupported || timeout) && (p.Codec != "h264" || p.FPS > 60) {
			p = p.WithQuality(cast.Smooth())
			if report != nil {
				report(cast.Meter{Notice: "高画质启动失败，正在尝试 H.264 流畅档"})
			}
			continue
		}
		if timeout {
			return errors.New("未收到手机首帧，请解锁手机后重试")
		}
		if seen {
			return errors.New("视频连接中断，请重新扫码")
		}
		return errors.New("投屏无法启动，请解锁手机，检查系统授权或切换流畅档")
	}
	return ErrOffline
}
