package direct

import (
	"sync/atomic"
	"time"
)

// 接收线程只累加媒体负载，播放器输出帧率时按同一时间段取样。
// 即使画面静止、音频关闭，也会在下次采样时归零。
type traffic struct {
	bytes  atomic.Uint64
	frames atomic.Uint32
	last   time.Time
}

func (t *traffic) record(kind byte, payload int) {
	if kind == Key || kind == Delta {
		t.frames.Add(1)
	}
	t.bytes.Add(uint64(payload))
}

func (t *traffic) sample(now time.Time) (float64, int, bool) {
	prev := t.last
	if !prev.IsZero() && !now.After(prev) {
		return 0, 0, false
	}
	t.last = now
	bytes, frames := t.bytes.Swap(0), t.frames.Swap(0)
	if prev.IsZero() {
		return 0, 0, false
	}
	seconds := now.Sub(prev).Seconds()
	return float64(bytes) * 8 / (1e6 * seconds), int(float64(frames)/seconds + .5), true
}
