package cast_test

import (
	"airlink/internal/cast"
	"slices"
	"strings"
	"testing"
)

func TestDeviceIndependentNativeAnd144(t *testing.T) {
	p := cast.Native()
	if p.Width != 0 || p.Height != 0 || !p.Valid() || p.FPS != 120 || p.Rate < 24 {
		t.Fatal(p)
	}
	for _, v := range p.Scrcpy("demo") {
		if strings.HasPrefix(v, "--max-size=") {
			t.Fatalf("原生档不应限制 ADB 长边 %q", v)
		}
	}
	if p.Diff(cast.Ultra(), false)&cast.Size == 0 {
		t.Fatal("切换原生档未产生尺寸变化")
	}
	q := cast.Ultra()
	if q.Width != 2560 || q.Height != 1440 || q.FPS != 144 {
		t.Fatal(q)
	}
	args := q.Scrcpy("192.168.1.100:45001")
	for _, flag := range []string{"--serial=192.168.1.100:45001", "--no-control", "--no-clipboard-autosync", "--max-fps=144", "--max-size=2560", "--hwdec=auto", "--video-buffer=0", "--print-fps"} {
		if !slices.Contains(args, flag) {
			t.Fatalf("缺少参数 %s", flag)
		}
	}
}
