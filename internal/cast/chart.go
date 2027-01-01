// 最近一分钟的有效样本。未采到数据时留空，避免误把断流画成零负载。
package cast

import "time"

type Point struct {
	Valid, RateKnown bool
	FPS              int
	Rate             float64
}
type History struct {
	Samples [60]Point
	Updated time.Time
}

func (h *History) Push(m Meter) {
	if !m.Sampled || m.Updated.IsZero() || !m.Updated.After(h.Updated) {
		return
	}
	n := 60
	if !h.Updated.IsZero() {
		n = min(60, int((m.Updated.Sub(h.Updated)+time.Second/2)/time.Second))
	}
	if n > 0 {
		copy(h.Samples[:], h.Samples[n:])
		clear(h.Samples[60-n:])
	}
	h.Samples[59] = Point{Valid: true, RateKnown: m.RateKnown, FPS: m.FPS, Rate: m.RateMbps}
	h.Updated = m.Updated
}
func (h *History) Window(seconds int) []Point {
	return h.Samples[60-min(max(seconds, 1), 60):]
}
