package cast

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
)

type Resolution struct {
	Width, Height int
	Label         string
}

// 两边同时为零表示跟随本次共享区域。检测到的尺寸只属于当前会话。
var Resolutions = []Resolution{{1280, 720, "720p"}, {1920, 1080, "1080p"}, {2560, 1440, "2K"}, {0, 0, "手机原生分辨率"}}
var FrameLimits = []int{30, 60, 90, 120, 144}
var BitRates = []int{10, 14, 24, 32, 48, 64}
var Buffers = []int{0, 16, 32, 50, 80}
var AudioBuffers = []int{20, 42, 60, 90, 120}

func (p Profile) Valid() bool {
	size := slices.ContainsFunc(Resolutions, func(r Resolution) bool { return r.Width == p.Width && r.Height == p.Height })
	return size && (p.AudioRoute == "" || p.AudioRoute == Both || p.AudioRoute == Computer) &&
		slices.Contains(FrameLimits, p.FPS) && slices.Contains(BitRates, p.Rate) && slices.Contains(Buffers, p.Buffer) && slices.Contains(AudioBuffers, p.AudioBuffer) &&
		(p.Codec == "h264" || p.Codec == "h265") && (p.Decoder == "auto" || p.Decoder == "nvidia" || p.Decoder == "d3d11va" || p.Decoder == "disabled") &&
		(p.Fit == "letterbox" || p.Fit == "stretched" || p.Fit == "unscaled")
}

// 外观与画质一起原子保存，外观变化无需重连，也不参与手机协商。
type Preferences struct {
	Profile
	LiquidGlass bool
	NightMode   bool
}

func Load(path string) Profile { return LoadPreferences(path).Profile }

func LoadPreferences(path string) Preferences {
	var p Preferences
	fallback := Preferences{Profile: Native()}
	if path == "" {
		return fallback
	}
	if info, e := os.Stat(path); e != nil || !info.Mode().IsRegular() || info.Size() > 4096 {
		return fallback
	}
	data, e := os.ReadFile(path)
	if e != nil || json.Unmarshal(data, &p) != nil {
		return fallback
	}
	// 旧版本仅有这一档使用该固定尺寸。迁移时不覆盖自定义帧率、音频或外观。
	retired := p.Width == 2670 && p.Height == 1200
	if retired {
		p.Width, p.Height = 0, 0
	}
	if !p.Valid() {
		return fallback
	}
	if retired {
		// 用户目录只读时仍可按原生档启动，下次保存时再尝试写入。
		_ = SavePreferences(path, p)
	}
	return p
}

func Save(path string, p Profile) error {
	prefs := LoadPreferences(path)
	prefs.Profile = p
	return SavePreferences(path, prefs)
}

func SavePreferences(path string, p Preferences) error {
	if !p.Valid() {
		return errors.New("不支持这组投屏参数")
	}
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), "preferences-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(append(data, '\n'))
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}

// 切换画质档位时保留用户对解码、声音和窗口的独立选择。
func (p Profile) WithQuality(q Profile) Profile {
	p.Width = q.Width
	p.Height = q.Height
	p.FPS = q.FPS
	p.Rate = q.Rate
	p.Codec = q.Codec
	return p
}
func (p Profile) SameQuality(q Profile) bool {
	return p.Width == q.Width && p.Height == q.Height && p.FPS == q.FPS && p.Rate == q.Rate && p.Codec == q.Codec
}
