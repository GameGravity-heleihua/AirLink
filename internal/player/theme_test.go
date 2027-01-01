package player

import (
	"context"
	"io"
	"testing"
	"time"
)

func TestThemePipeLifetime(t *testing.T) {
	var theme WindowTheme
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	r, w := io.Pipe()
	defer r.Close()
	defer w.Close()
	go func() { <-ctx.Done(); r.Close() }()
	done := make(chan struct{})
	// 用户在进程启动后、管道就绪前又切换了一次。
	theme.SetNight(true)
	go func() { defer close(done); theme.follow(ctx, w, false) }()
	read := func(want byte) {
		t.Helper()
		var packet [8]byte
		if _, err := io.ReadFull(r, packet[:]); err != nil || packet != [8]byte{4: 0x80, 5: want} {
			t.Fatalf("标题栏指令不匹配 %v, %v", packet, err)
		}
	}
	read(1)
	theme.SetNight(true)
	theme.SetNight(false)
	read(0)
	theme.SetNight(true)
	read(1)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("已退出的播放器仍在监听配色")
	}
}
