package cast_test

import (
	"airlink/internal/cast"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSavedSettingsReachBothRenderers(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	p := cast.Native()
	p.Decoder = "disabled"
	p.Buffer = 32
	p.AudioBuffer = 60
	p.Fit = "unscaled"
	p.OnTop = true
	p.Fullscreen = true
	p.FPS = 90
	if e := cast.Save(file, p); e != nil {
		t.Fatal(e)
	}
	q := cast.Load(file)
	if p != q {
		t.Fatal("配置未还原", q)
	}
	for _, args := range [][]string{q.Scrcpy("192.168.1.22:32767"), q.RenderArgs()} {
		for _, arg := range []string{"--hwdec=disabled", "--always-on-top", "--fullscreen", "--render-fit=unscaled", "--audio-buffer=60", "--video-buffer=32"} {
			if !slices.Contains(args, arg) {
				t.Errorf("未传递 %s  %v", arg, args)
			}
		}
	}
	q.Audio = false
	q.Width, q.Height = 1200, 2670
	if !slices.Contains(q.RenderArgs(), "--no-audio") || !slices.Contains(q.RenderArgs(), "--hwdec=disabled") {
		t.Fatal("转屏后丢失播放参数")
	}
	q.Width, q.Height = p.Width, p.Height
	for _, arg := range q.RenderArgs() {
		if strings.HasPrefix(arg, "--audio-buffer=") {
			t.Error("静音时不应设置音频队列")
		}
	}
	q.Decoder = "d3d11va"
	if !slices.Contains(q.RenderArgs(), "--hwdec=d3d11va") {
		t.Fatal("没有指定硬件解码")
	}
	if e := cast.Save(file, q); e != nil || cast.Load(file) != q {
		t.Fatal("不能修改已有配置", e)
	}
	q.Decoder = "--record=bad.mp4"
	if cast.Save(file, q) == nil {
		t.Fatal("不应存储任意参数")
	}
	os.WriteFile(file, []byte("{\"Decoder\":\"abc\"}"), 0600)
	if cast.Load(file) != cast.Native() {
		t.Fatal("损坏配置未回退默认值")
	}
}

func TestNvidiaSelectionChoosesVerifiedD3DDevice(t *testing.T) {
	p := cast.Native()
	p.Decoder = "nvidia"
	if !p.Valid() || !slices.Contains(p.RenderArgs(), "--render-driver=direct3d11") {
		t.Fatal("NVIDIA 未启用 Direct3D 11 渲染")
	}
	env := p.DecoderEnv([]string{"PATH=local", "AIRLINK_D3D11_VENDOR=previous", "airlink_render_ticket=stale"})
	if !slices.Equal(env, []string{"PATH=local", "AIRLINK_D3D11_VENDOR=nvidia"}) {
		t.Fatal("驱动偏好没有隔离", env)
	}
	if len(cast.Native().DecoderEnv(env)) != 1 {
		t.Error("自动选择不应强制 NVIDIA")
	}
}

func TestSoundTargetsAndLegacyProfiles(t *testing.T) {
	file := filepath.Join(t.TempDir(), "settings.json")
	p := cast.Native()
	if p.Output(false) != cast.Both || p.Output(true) != cast.Computer {
		t.Fatal("升级前的直投和 ADB 行为应保留")
	}
	for _, route := range []cast.AudioOutput{cast.Phone, cast.Both, cast.Computer} {
		p.SetOutput(route)
		if err := cast.Save(file, p); err != nil {
			t.Fatal(err)
		}
		q := cast.Load(file).WithQuality(cast.Ultra())
		if q.Output(true) != route || q.Output(false) != route {
			t.Fatal("声音偏好丢失", route)
		}
		args := q.Scrcpy("192.168.1.25:46445")
		if slices.Contains(args, "--no-audio") != (route == cast.Phone) ||
			slices.Contains(args, "--audio-dup") != (route == cast.Both) ||
			slices.Contains(args, "--audio-source=output") != (route == cast.Computer) ||
			slices.Contains(args, "--audio-source=playback") != (route == cast.Both) ||
			slices.Contains(args, "--require-audio") != (route == cast.Computer) ||
			strings.Contains(strings.Join(args, " "), "mic") ||
			strings.Contains(strings.Join(q.RenderArgs(), " "), "--audio-source") {
			t.Fatal("声音来源错误", route, args)
		}
	}
	p.AudioRoute = "mic"
	if p.Valid() {
		t.Fatal("不允许指定外部音源")
	}
}

func TestMigrateRetiredProfilePreservesOtherPreferences(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	original := []byte(`{"Width":2670,"Height":1200,"FPS":120,"Rate":64,"Codec":"h265","Audio":true,"AudioRoute":"both","Buffer":0,"Decoder":"nvidia","Fit":"letterbox","AudioBuffer":20,"OnTop":true,"LiquidGlass":true}`)
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	p := cast.LoadPreferences(path)
	want := cast.Native()
	want.Rate, want.AudioBuffer, want.OnTop = 64, 20, true
	want.Decoder = "nvidia"
	want.SetOutput(cast.Both)
	if p.NightMode || !p.LiquidGlass || p.Profile != want || p.Width != 0 || p.Height != 0 {
		t.Fatalf("既有档位没有单独迁移 %+v", p)
	}
	p.NightMode = true
	if err := cast.SavePreferences(path, p); err != nil {
		t.Fatal(err)
	}
	if got := cast.LoadPreferences(path); got != p {
		t.Fatal("未持久化原生档", got)
	}
	for _, fixed := range []cast.Profile{cast.Smooth(), cast.Ultra()} {
		if err := cast.Save(path, fixed); err != nil || cast.Load(path) != fixed {
			t.Fatal("固定档改变", err)
		}
		if got := cast.LoadPreferences(path); !got.LiquidGlass || !got.NightMode {
			t.Fatal("只修改画质时不应丢失材质和日夜模式")
		}
	}
	p.Width, p.Height = 0, 1080
	if p.Valid() {
		t.Fatal("禁止只有一边为零的尺寸")
	}
	p.Width, p.Height = 2670, 1200
	if p.Valid() {
		t.Fatal("旧档只允许迁移，不允许新增")
	}
}
