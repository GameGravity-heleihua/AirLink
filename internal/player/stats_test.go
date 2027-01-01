package player_test

import (
	"airlink/internal/player"
	"testing"
	"time"
)

func TestStatsNeverSubstituteTargetForActualFrames(t *testing.T) {
	var r player.Reporter
	start := time.Now()
	if _, changed := r.Parse("INFO: FPS counter started", start); changed {
		t.Fatal("进程启动时还没有视频帧")
	}
	if got, _ := r.Parse("INFO: Texture: 1192x2664", start); got.Width != 1192 || got.Height != 2664 || got.Sampled {
		t.Fatal(got)
	}
	got, _ := r.Parse("INFO: 87 fps (+3 frames skipped)", start.Add(time.Second))
	if !got.Playing || got.FPS != 87 || got.Skipped != 3 || !got.Sampled {
		t.Fatal(got)
	}
	got, _ = r.Parse("INFO: 0 fps", start.Add(2*time.Second))
	if !got.Playing || got.FPS != 0 || got.Skipped != 0 {
		t.Fatal(got)
	}
}

func TestReportsRealDriverOnlyAfterTexture(t *testing.T) {
	var parser player.Reporter
	if _, shown := parser.Parse("INFO: AirLink GPU: NVIDIA GeForce RTX 5070 Ti", time.Now()); shown {
		t.Fatal("仅枚举显卡不等于出帧")
	}
	m, shown := parser.Parse("INFO: Texture (NVIDIA D3D11VA): 1200x2670", time.Now())
	if !shown || m.GPU != "NVIDIA GeForce RTX 5070 Ti" || m.Decoder != "NVIDIA D3D11VA" {
		t.Fatal(m)
	}
	m, shown = parser.Parse("INFO: Texture: 1920x1080", time.Now())
	if !shown || m.GPU != "" || m.Decoder != "软件解码" {
		t.Fatal("CPU 回退仍显示硬件信息", m)
	}
}
