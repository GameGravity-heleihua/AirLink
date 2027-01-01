package bridge

import (
	"airlink/internal/cast"
	"context"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var displayLine = regexp.MustCompile("^(Physical|Override) size:[[:space:]]*([0-9]{1,5})[xX]([0-9]{1,5})$")

func readDisplaySize(output string) cast.DisplayInfo {
	var result cast.DisplayInfo
	for _, line := range strings.Split(output, "\n") {
		parts := displayLine.FindStringSubmatch(strings.TrimSpace(line))
		if parts == nil {
			continue
		}
		width, _ := strconv.Atoi(parts[2])
		height, _ := strconv.Atoi(parts[3])
		value := cast.Pixels{Width: width, Height: height}
		if !value.Known() {
			continue
		}
		if parts[1] == "Physical" {
			result.Panel = value
		} else {
			result.Capture = value
		}
	}
	if !result.Capture.Known() {
		result.Capture = result.Panel
	}
	return result
}

// 只在已授权的 ADB 会话中读取屏幕参数。不能读取时仍让 scrcpy 自动选取源尺寸。
func (s *Server) Screen(ctx context.Context, serial string) cast.DisplayInfo {
	hp, err := netip.ParseAddrPort(serial)
	if err != nil || hp.Port() < 1024 || !s.network.Contains(hp.Addr()) {
		return cast.DisplayInfo{}
	}
	info, err := s.adb(ctx, 1200*time.Millisecond, "", "-s", serial, "shell", "wm", "size")
	if err != nil {
		return cast.DisplayInfo{}
	}
	return readDisplaySize(info)
}
