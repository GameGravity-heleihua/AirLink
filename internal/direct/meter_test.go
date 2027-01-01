package direct

import (
	"testing"
	"time"
)

func TestRatesMeasureTheSameIntervalAsDisplayedFrames(t *testing.T) {
	var m traffic
	first := time.Unix(1, 0)
	if _, _, ok := m.sample(first); ok {
		t.Fatal("刚连接时应等待完整采样")
	}
	for range 120 {
		m.record(Delta, 12000)
		m.record(PCM, 500)
	}
	speed, fps, ok := m.sample(first.Add(time.Second))
	if !ok || fps != 120 || speed != 12.0 {
		t.Fatal(speed, fps, ok)
	}
	speed, fps, ok = m.sample(first.Add(2 * time.Second))
	if !ok || fps != 0 || speed != 0 {
		t.Fatal("静止且静音时不应继续显示上次的传输速率", speed, fps)
	}
	m.record(PCM, 192000)
	speed, fps, ok = m.sample(first.Add(3 * time.Second))
	if !ok || fps != 0 || speed != 1.536 {
		t.Fatal("仅有音频时统计不正确", speed, fps)
	}
}
