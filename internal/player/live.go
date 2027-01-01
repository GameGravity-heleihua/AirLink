package player

import (
	"airlink/internal/cast"
	"context"
	"encoding/binary"
	"fmt"
	"os/exec"
	"strings"
)

func windowPacket(u cast.Update) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint32(b, u.ID)
	b[4] = byte(u.Fields & cast.WindowFields)
	switch u.Profile.Fit {
	case "unscaled":
		b[5] = 1
	case "stretched":
		b[5] = 2
	}
	if u.Profile.OnTop {
		b[6] = 1
	}
	if u.Profile.Fullscreen {
		b[7] = 1
	}
	return b
}

// 窗口控制只使用此子进程的标准输入，不枚举、移动或操作其他程序的窗口。
func WindowSettings(ctx context.Context, cmd *exec.Cmd, bind cast.Bind) func(string) {
	ignore := func(string) {}
	theme, _ := ctx.Value(windowThemeKey{}).(*WindowTheme)
	var initial bool
	if theme != nil {
		initial, _ = theme.read()
		cmd.Env = append(cmd.Environ(), fmt.Sprintf("AIRLINK_NIGHT_MODE=%t", initial))
	}
	if bind == nil && theme == nil {
		return ignore
	}
	writer, err := cmd.StdinPipe()
	if err != nil {
		return ignore
	}
	cmd.Env = append(cmd.Environ(), "AIRLINK_WINDOW_PIPE=1")
	var port cast.Exchange
	send := port.Apply(func(u cast.Update) error {
		_, err := writer.Write(windowPacket(u))
		return err
	})
	ready := false
	return func(line string) {
		if strings.HasSuffix(strings.TrimSpace(line), "AirLink window ready") {
			if ready {
				return
			}
			ready = true
			if theme != nil {
				go theme.follow(ctx, writer, initial)
			}
			if bind != nil {
				bind(cast.WindowFields, send)
			}
			return
		}
		if _, rest, ok := strings.Cut(line, "AirLink window ack "); ok {
			var seq uint32
			var fields uint8
			if _, err := fmt.Sscanf(rest, "%d %d", &seq, &fields); err == nil {
				port.Ack(seq, cast.Fields(fields), nil)
			}
		}
	}
}
