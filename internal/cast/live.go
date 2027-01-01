package cast

import (
	"context"
	"sync"
)

// 前七位与播放器、手机端共用。其余项在建立下一次投屏管线时应用。
type Fields uint16

const (
	Fit Fields = 1 << iota
	Top
	Full
	Bitrate
	Sound
	Size
	Frames
	Codec
	Decoder
	VideoBuffer
	AudioBuffer

	WindowFields  = Fit | Top | Full
	MobileFields  = Size | Frames | Bitrate | Sound
	QualityFields = Size | Frames | Bitrate | Codec
)

func (m Fields) Has(field Fields) bool { return m&field != 0 }

func (p Profile) Diff(q Profile, adb bool) Fields {
	var m Fields
	if p.Fit != q.Fit {
		m |= Fit
	}
	if p.OnTop != q.OnTop {
		m |= Top
	}
	if p.Fullscreen != q.Fullscreen {
		m |= Full
	}
	if p.Rate != q.Rate {
		m |= Bitrate
	}
	if p.Output(adb) != q.Output(adb) {
		m |= Sound
	}
	if p.Width != q.Width || p.Height != q.Height {
		m |= Size
	}
	if p.FPS != q.FPS {
		m |= Frames
	}
	if p.Codec != q.Codec {
		m |= Codec
	}
	if p.Decoder != q.Decoder {
		m |= Decoder
	}
	if p.Buffer != q.Buffer {
		m |= VideoBuffer
	}
	if p.AudioBuffer != q.AudioBuffer {
		m |= AudioBuffer
	}
	return m
}

func (p Profile) Merge(q Profile, m Fields) Profile {
	if m.Has(Fit) {
		p.Fit = q.Fit
	}
	if m.Has(Top) {
		p.OnTop = q.OnTop
	}
	if m.Has(Full) {
		p.Fullscreen = q.Fullscreen
	}
	if m.Has(Bitrate) {
		p.Rate = q.Rate
	}
	if m.Has(Sound) {
		p.Audio, p.AudioRoute = q.Audio, q.AudioRoute
	}
	if m.Has(Size) {
		p.Width, p.Height = q.Width, q.Height
	}
	if m.Has(Frames) {
		p.FPS = q.FPS
	}
	return p
}

type Update struct {
	ID      uint32
	Fields  Fields
	Profile Profile
}
type Apply func(context.Context, Update) Fields
type Bind func(Fields, Apply)

// 每个端点同一时刻只发一条配置，下一条使用用户最后保存的值。
// 回执在最终使用设置的一侧发出，不能用写入成功代替应用成功。
type Exchange struct {
	mu     sync.Mutex
	active Update
	result chan Fields
}

func (x *Exchange) Apply(send func(Update) error) Apply {
	return func(ctx context.Context, u Update) Fields {
		if ctx.Err() != nil {
			return 0
		}
		done := make(chan Fields, 1)
		x.mu.Lock()
		x.active = u
		x.result = done
		x.mu.Unlock()
		defer func() { x.mu.Lock(); x.result = nil; x.mu.Unlock() }()
		if send(u) != nil {
			return 0
		}
		select {
		case fields := <-done:
			return fields
		case <-ctx.Done():
			return 0
		}
	}
}
func (x *Exchange) Ack(id uint32, fields Fields, commit func(Update)) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.result == nil || id != x.active.ID || fields&^x.active.Fields != 0 {
		return false
	}
	if commit != nil {
		u := x.active
		u.Fields = fields
		commit(u)
	}
	x.result <- fields
	x.result = nil
	return true
}
