// Package cast 定义手机与接收端之间共享的画质目标和实测数据。
package cast

import (
	"airlink/internal/brand"
	"fmt"
	"strings"
	"time"
)

type Profile struct {
	Width, Height, FPS, Rate int // 画面目标，码率单位为 Mbps。
	Codec                    string
	Audio                    bool
	AudioRoute               AudioOutput
	Buffer                   int // 额外的视频抗抖动缓冲，单位毫秒。
	Decoder, Fit             string
	AudioBuffer              int
	OnTop, Fullscreen        bool
}

// 保留旧版开关。没有设置播放位置的旧配置，直投仍为两端，ADB 仍转发系统输出。
type AudioOutput string

const (
	Phone    AudioOutput = "phone"
	Both     AudioOutput = "both"
	Computer AudioOutput = "computer"
)

func (p Profile) Output(adb bool) AudioOutput {
	if !p.Audio {
		return Phone
	}
	if p.AudioRoute == Computer || (p.AudioRoute == "" && adb) {
		return Computer
	}
	return Both
}

func (p *Profile) SetOutput(route AudioOutput) {
	p.Audio = route != Phone
	p.AudioRoute = route
	if !p.Audio {
		p.AudioRoute = ""
	}
}

func preset(width, height, fps, rate int, codec string) Profile {
	return Profile{Width: width, Height: height, FPS: fps, Rate: rate, Codec: codec, Audio: true, Decoder: "auto", Fit: "letterbox", AudioBuffer: 42}
}
func Smooth() Profile            { return preset(1920, 1080, 60, 14, "h264") }
func Native() Profile            { return preset(0, 0, 120, 32, "h265") }
func (p Profile) IsNative() bool { return p.Width == 0 && p.Height == 0 }
func Ultra() Profile             { return preset(2560, 1440, 144, 48, "h265") }

func (p Profile) RenderArgs() []string {
	// 手机实际编码尺寸会因旋转和编码器对齐发生变化，此处单独检查播放选项。
	if !p.WithQuality(Native()).Valid() {
		p = Native()
	}
	hw := p.Decoder
	if hw == "nvidia" {
		hw = "auto"
	}
	args := []string{"--no-control", "--no-clipboard-autosync", "--no-terminal-title", "--print-fps", "--hwdec=" + hw, "--render-fit=" + p.Fit, fmt.Sprintf("--video-buffer=%d", p.Buffer)}
	if p.Decoder == "nvidia" || p.Decoder == "d3d11va" {
		args = append(args, "--render-driver=direct3d11")
	}
	if p.OnTop {
		args = append(args, "--always-on-top")
	}
	if p.Fullscreen {
		args = append(args, "--fullscreen")
	}
	if p.Audio {
		args = append(args, fmt.Sprintf("--audio-buffer=%d", p.AudioBuffer))
	} else {
		args = append(args, "--no-audio")
	}
	return args
}

// 只给本次播放器传递偏好。切换自动模式或使用调试通道时不沿用旧的本机接收凭据。
func (p Profile) DecoderEnv(base []string) []string {
	env := make([]string, 0, len(base)+1)
	for _, entry := range base {
		name, _, _ := strings.Cut(entry, "=")
		name = strings.ToUpper(name)
		if name != "AIRLINK_D3D11_VENDOR" && !strings.HasPrefix(name, "AIRLINK_RENDER_") {
			env = append(env, entry)
		}
	}
	if p.Decoder == "nvidia" {
		env = append(env, "AIRLINK_D3D11_VENDOR=nvidia")
	}
	return env
}

func (p Profile) Scrcpy(serial string) []string {
	args := []string{
		"--serial=" + serial, "--window-title=" + brand.WindowTitle,
		"--video-codec=" + p.Codec,
		fmt.Sprintf("--max-fps=%d", p.FPS),
		fmt.Sprintf("--video-bit-rate=%dM", p.Rate),
	}
	if !p.IsNative() {
		args = append(args, fmt.Sprintf("--max-size=%d", p.Width))
	}
	switch p.Output(true) {
	case Computer:
		args = append(args, "--audio-source=output", "--require-audio")
	case Both:
		args = append(args, "--audio-source=playback", "--audio-dup")
	}
	return append(args, p.RenderArgs()...)
}

// Meter 的零值代表尚未看到实测数据。静止画面的实际帧率可以为零。
type Meter struct {
	Display        DisplayInfo
	PhoneAdjusted  bool // 手机主动恢复了媒体音量，当前会话尊重手动操作。
	Sound          AudioOutput
	ProcessID      uint32
	RateKnown      bool
	GPU            string
	Source         Source
	Received       int
	Width, Height  int
	FPS, Skipped   int
	Sampled        bool
	Decoder, Codec string
	Updated        time.Time
	RateMbps       float64
	Playing        bool
	Notice         string
}

// Source 由手机每秒报告一次。刷新率是系统当前模式，区别于实际编码画面数。
type Source struct {
	Panel, Virtual, Encoder, BlockMs, RateKbps, Draw int
}
