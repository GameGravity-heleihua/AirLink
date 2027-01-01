package desktop

import (
	"airlink/internal/monitor"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPerformanceRings(t *testing.T) {
	d := New(nil)
	tt := ui.NewTester(d.resourceRings, 540, 126)
	defer tt.Close()
	wait := func() { tt.Advance(350 * time.Millisecond) }
	wait()
	if !tt.HasExactText("—") || tt.HasExactText("0.0%") {
		t.Fatal("缺少读数不能当作零负载", tt.Texts())
	}
	for _, label := range []string{"CPU 占用", "内存占用", "GPU 解码占用"} {
		r, ok := tt.Find(label)
		if !ok || r.W < 80 || r.W != r.H {
			t.Fatal("找不到圆环", label, r)
		}
	}
	d.perf.Set(monitor.Usage{CPU: 25, CPUOK: true, MiB: 4096, TotalMiB: 8192, MemoryOK: true, GPU: 75, GPUOK: true})
	wait()
	for _, v := range []string{"25.0%", "50.0%", "75.0%", "4096 MiB"} {
		if !tt.HasExactText(v) {
			t.Fatalf("指标 %q 未显示 %v", v, tt.Texts())
		}
	}
	d.perf.Set(monitor.Usage{CPU: 0, CPUOK: true, MiB: 161, MemoryOK: true, GPU: 100, GPUOK: true})
	wait()
	if !tt.HasExactText("0.0%") || !tt.HasExactText("100%") || !tt.HasExactText("161 MiB") || !tt.HasExactText("—") {
		t.Fatal("必须区分零、满载和内存总量不可用", tt.Texts())
	}
	v := d.data.Peek()
	v.Meter.Decoder = "软件解码"
	d.data.Set(v)
	wait()
	if !tt.HasExactText("未启用") || tt.HasExactText("100%") {
		t.Fatal("软解不应展示上一轮的 GPU 负载", tt.Texts())
	}
}
