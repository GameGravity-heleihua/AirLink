package player

import (
	"context"
	"io"
	"sync"
)

// WindowTheme 只用于同一台电脑上的播放器标题栏，不属于手机配置。
// 主题只在有变化时唤醒播放器。连续切换时总是读取最新状态。
type WindowTheme struct {
	mu      sync.Mutex
	night   bool
	changed chan struct{}
}

func (t *WindowTheme) SetNight(night bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.night != night {
		t.night = night
		if t.changed != nil {
			close(t.changed)
			t.changed = nil
		}
	}
}

func (t *WindowTheme) read() (bool, <-chan struct{}) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.changed == nil {
		t.changed = make(chan struct{})
	}
	return t.night, t.changed
}

type windowThemeKey struct{}

// WithWindowTheme 让直投和 ADB 的播放器共享本次桌面会话的外观。
func WithWindowTheme(ctx context.Context, theme *WindowTheme) context.Context {
	return context.WithValue(ctx, windowThemeKey{}, theme)
}

// 独立操作码与窗口设置的请求编号和回执隔离。管道中的每次写入是完整的 8 字节。
func (t *WindowTheme) follow(ctx context.Context, w io.Writer, initial bool) {
	for ctx.Err() == nil {
		night, changed := t.read()
		if night != initial {
			packet := [8]byte{4: 0x80}
			if night {
				packet[5] = 1
			}
			if n, err := w.Write(packet[:]); err != nil || n != len(packet) {
				return
			}
			initial = night
		}
		select {
		case <-ctx.Done():
			return
		case <-changed:
		}
	}
}
