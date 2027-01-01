package direct

import (
	"airlink/internal/cast"
	"encoding/binary"
	"net"
	"sync"
	"time"
)

// 只传固定白名单里的视频参数和声音播放位置，沿用本次投屏的 TLS 连接。
func mobilePacket(u cast.Update) []byte { return mobilePacketFor(u, true) }
func mobilePacketFor(u cast.Update, extended bool) []byte {
	b := make([]byte, 15)
	b[0] = 3
	binary.BigEndian.PutUint32(b[1:], u.ID)
	b[5] = byte(u.Fields & cast.MobileFields)
	put := binary.BigEndian.PutUint16
	p := u.Profile
	width, height := p.Width, p.Height
	if !extended {
		width, height = compatibleSize(p)
	}
	put(b[6:], uint16(width))
	put(b[8:], uint16(height))
	put(b[10:], uint16(p.FPS))
	put(b[12:], uint16(p.Rate))
	if p.Output(false) == cast.Computer {
		b[14] = 2
	} else if p.Audio {
		b[14] = 1
	}
	return b
}

type mobileControl struct {
	mu       sync.Mutex
	stream   net.Conn
	exchange cast.Exchange
	ready    bool
	extended bool
}

func (m *mobileControl) write(data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stream.SetWriteDeadline(time.Now().Add(3 * time.Second))
	_, e := m.stream.Write(data)
	return e
}
func (m *mobileControl) announce(f frame, bind cast.Bind, audio bool) error {
	if bind == nil || m.ready || len(f.data) != 1 {
		return ErrWire
	}
	fields := cast.Fields(f.data[0])
	if fields == 0 || fields&^cast.MobileFields != 0 || (!audio && fields.Has(cast.Sound)) {
		return ErrWire
	}
	m.ready = true
	extended := m.extended
	bind(fields, m.exchange.Apply(func(u cast.Update) error { return m.write(mobilePacketFor(u, extended)) }))
	return nil
}
func (m *mobileControl) confirm(f frame, limits *cast.Profile, r *renderer) error {
	if !m.ready || len(f.data) != 5 {
		return ErrWire
	}
	id := binary.BigEndian.Uint32(f.data)
	fields := cast.Fields(f.data[4])
	if fields&^cast.MobileFields != 0 {
		return ErrWire
	}
	// 图像边界先于新的 Format 更新。音频通道存在性与初次协商一致，路由可以改变。
	m.exchange.Ack(id, fields, func(u cast.Update) {
		*limits = limits.Merge(u.Profile, u.Fields&^cast.Sound)
		if u.Fields.Has(cast.Sound) {
			value := u.Profile.Output(false)
			r.liveSound.Store(&value)
			r.localAudio.Store(false)
		}
	})
	return nil
}
