package desktop

import (
	"airlink/internal/monitor"
	"airlink/internal/session"
	"context"
	"github.com/egoist/mygo/ui"
	"time"
)

// 由主线程投递本轮播放进程。计数器读数在独立线程上完成，不阻塞图表和结束按钮。
func (d *Desktop) queueSample(v session.View) {
	if v.Phase != session.Playing {
		if d.start.IsZero() {
			return
		}
		d.start = time.Time{}
		d.sampleTime = time.Time{}
		d.perf.Set(monitor.Usage{})
	} else if v.Started == d.start && time.Since(d.sampleTime) < time.Second {
		return
	} else {
		d.start = v.Started
		d.sampleTime = time.Now()
	}
	select {
	case d.samples <- v:
	default:
	}
}
func (d *Desktop) measure(ctx context.Context, c *ui.Context) {
	p := monitor.New()
	defer p.Close()
	for {
		select {
		case <-ctx.Done():
			return
		case v := <-d.samples:
			if v.Phase != session.Playing {
				p.Close()
				continue
			}
			stats := p.Sample(v.Meter.ProcessID)
			if v.Meter.Decoder == "软件解码" {
				stats.GPUOK = false
			}
			c.Post(func() {
				if ctx.Err() == nil && d.start == v.Started {
					d.perf.Set(stats)
				}
			})
		}
	}
}
