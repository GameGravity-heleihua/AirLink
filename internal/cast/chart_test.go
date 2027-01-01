package cast_test

import (
	"airlink/internal/cast"
	"testing"
	"time"
)

func TestStatsGraphUsesRealTimestampsAndPreservesMissingSamples(t *testing.T) {
	var h cast.History
	origin := time.Unix(1000, 0)
	for i := 0; i < 71; i++ {
		if i == 66 {
			continue
		}
		m := cast.Meter{FPS: i, RateMbps: float64(i) / 10, RateKnown: true, Sampled: true, Updated: origin.Add(time.Duration(i) * time.Second)}
		h.Push(m)
		h.Push(m)
	}
	if len(h.Window(60)) != 60 || len(h.Window(30)) != 30 {
		t.Fatal("历史范围不正确")
	}
	a := h.Window(60)
	if a[0].FPS != 11 || a[59].FPS != 70 || a[55].Valid || !a[59].Valid || a[59].Rate != 7 {
		t.Fatal(a)
	}
	h.Push(cast.Meter{Updated: origin.Add(500 * time.Second), Sampled: true, FPS: 0})
	a = h.Window(30)
	if !a[29].Valid || a[29].RateKnown || a[28].Valid {
		t.Fatal("空白不应被当成实测零值")
	}
}
