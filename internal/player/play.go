package player

import (
	"bytes"
	"context"

	"os/exec"
	"path/filepath"

	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

// Command 隐藏控制台，视频窗口仍可见。指定绝对路径，避免从 PATH 误启动同名工具。
func Command(ctx context.Context, exe string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

type Lines struct {
	OnLine func(string)
	buf    []byte
}

// Write 兼容 CR 进度行、LF 和分次到达的 UTF-8，丢弃过长日志。
func (l *Lines) Write(b []byte) (int, error) {
	n := len(b)
	for len(b) > 0 {
		i := bytes.IndexAny(b, "\n\r")
		end := i
		if end < 0 {
			end = len(b)
		}
		if len(l.buf)+end <= 16384 {
			l.buf = append(l.buf, b[:end]...)
		}
		if i < 0 {
			break
		}
		if len(l.buf) > 0 {
			l.OnLine(string(l.buf))
			l.buf = l.buf[:0]
		}
		b = b[i+1:]
	}
	return n, nil
}
