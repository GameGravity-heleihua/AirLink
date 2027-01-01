// Package player 管理本机视频播放器及其公开的播放统计。
package player

import (
	"airlink/internal/cast"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var texture = regexp.MustCompile("Texture(?: \\(([^)]+)\\))?: ([0-9]{2,5})x([0-9]{2,5})")
var rate = regexp.MustCompile("(?:^|: )([0-9]+) fps(?: \\(\\+([0-9]+) frames? skipped\\))?")

type Reporter struct {
	gpu                  string
	videoRate, audioRate float64
	videoAt, audioAt     time.Time
	m                    cast.Meter
}

func number(s string) int { n, _ := strconv.Atoi(s); return n }

func (r *Reporter) Parse(line string, now time.Time) (cast.Meter, bool) {
	line = strings.TrimSpace(line)
	if _, text, ok := strings.Cut(line, "AirLink bps "); ok {
		fields := strings.Fields(text)
		if len(fields) == 2 {
			n, e := strconv.ParseUint(fields[1], 10, 32)
			if e == nil {
				if fields[0] == "v" {
					r.videoAt = now
					r.videoRate = float64(n) / 1e6
					r.m.RateKnown = true
				}
				if fields[0] == "a" {
					r.audioAt = now
					r.audioRate = float64(n) / 1e6
				}
				r.m.RateMbps = r.videoRate + r.audioRate
			}
		}
		return r.m, false
	}
	if _, name, ok := strings.Cut(line, "AirLink GPU: "); ok && len(name) < 256 {
		r.gpu = strings.TrimSpace(name)
		return r.m, false
	}
	if t := texture.FindStringSubmatch(line); t != nil {
		r.m.Sampled = false
		r.m.Skipped = 0
		r.m.FPS = 0
		r.m.Width, r.m.Height = number(t[2]), number(t[3])
		r.m.Decoder = t[1]
		r.m.GPU = r.gpu
		if r.m.Decoder == "" {
			r.m.Decoder = "软件解码"
			r.m.GPU = ""
		}
		r.m.Playing = true
		return r.m, true
	}
	if f := rate.FindStringSubmatch(line); f != nil {
		if now.Sub(r.videoAt) > 2*time.Second {
			r.videoRate = 0
		}
		if now.Sub(r.audioAt) > 2*time.Second {
			r.audioRate = 0
		}
		r.m.RateMbps = r.videoRate + r.audioRate
		r.m.FPS = number(f[1])
		r.m.Skipped = number(f[2])
		r.m.Sampled = true
		r.m.Playing = r.m.Playing || r.m.FPS > 0
		r.m.Updated = now
		return r.m, r.m.Playing
	}
	return r.m, false
}
