package monitor_test

import (
	"airlink/internal/monitor"
	"testing"
	"time"
)

func TestProcessCountersAndCleanShutdown(t *testing.T) {
	c := monitor.New()
	defer c.Close()
	first := c.Sample(0)
	if !first.MemoryOK || first.MiB <= 0 || first.CPUOK {
		t.Fatal(first)
	}
	if first.TotalMiB <= first.MiB {
		t.Fatal("没有获取到整机物理内存", first.TotalMiB, first.MiB)
	}
	end := time.Now().Add(40 * time.Millisecond)
	for time.Now().Before(end) {
	}
	m := c.Sample(0)
	if m.TotalMiB != first.TotalMiB {
		t.Fatal("同一次采样期间内存总量发生变化")
	}
	if !m.CPUOK || m.CPU < 0 || m.CPU > 100 || !m.MemoryOK || m.GPUOK {
		t.Fatal(m)
	}
	c.Close()
}
