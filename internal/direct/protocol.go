// Package direct 以 Android MediaProjection 和本机播放器为两端实现 AirLink 局域网协议。
package direct

import (
	"airlink/internal/cast"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"math/big"
	"net"
	"net/netip"
	"time"
)

var (
	ErrWire         = errors.New("投屏数据格式不兼容，请使用配套的 AirLink 手机版")
	ErrInterrupted  = errors.New("手机连接已断开，请保持局域网畅通并重新扫码")
	ErrEncoder      = errors.New("手机编码器启动失败，请切换流畅档重试")
	ErrPlay         = errors.New("视频窗口无法启动，请检查电脑的播放组件")
	ErrAudioUpgrade = errors.New("仅电脑播放需要手机版 1.2 或更新版本。请点「重新扫码」，用系统相机扫码更新安装包。")
	ErrAudioGrant   = errors.New("无法采集应用声音，请允许手机 AirLink 的音频权限，或改用仅手机播放。")
	ErrSpeaker      = errors.New("手机无法暂停本机媒体声音，请改用两端播放或 ADB 免安装。")
	ErrAudioLost    = errors.New("手机音频采集已中断，请重新扫码或更换声音播放位置。")
)

type Identity struct {
	Pin    string
	config *tls.Config
}

// 每次启动生成独立 TLS 身份，手机使用二维码内的证书摘要校验接收端。私钥不写盘。
func NewIdentity(ip netip.Addr) (*Identity, error) {
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		return nil, e
	}
	serial, e := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if e != nil {
		return nil, e
	}
	cert := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "AirLink"}, NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(1, 0, 0), IPAddresses: []net.IP{ip.AsSlice()}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, e := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if e != nil {
		return nil, e
	}
	digest := sha256.Sum256(der)
	conf := &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}, SessionTicketsDisabled: true}
	return &Identity{Pin: base64.RawURLEncoding.EncodeToString(digest[:]), config: conf}, nil
}

func (i *Identity) ReadHello(raw net.Conn) (net.Conn, string, error) {
	raw.SetDeadline(time.Now().Add(6 * time.Second))
	c := tls.Server(raw, i.config)
	var hello [30]byte
	if _, err := io.ReadFull(c, hello[:]); err != nil || string(hello[:4]) != "AL01" {
		return nil, "", ErrWire
	}
	return c, string(hello[4:]), nil
}

// 旧 APK 只接受有限的正整数宽高。使用旧协议允许的最大范围，仍由手机
// 按共享区域取小值。支持原生模式的 APK 识别标志后忽略这对兼容上限。
const legacyLong, legacyShort = 3200, 1800
const maxNativeSide = 4096

func compatibleSize(p cast.Profile) (int, int) {
	if p.IsNative() {
		return legacyLong, legacyShort
	}
	return p.Width, p.Height
}

func sendProfile(w io.Writer, p cast.Profile) error {
	return sendOffer(w, p, false)
}
func sendOffer(w io.Writer, p cast.Profile, live bool) error {
	a := [16]byte{'O', 'K', 'A', 'Y'}
	put := binary.BigEndian.PutUint16
	width, height := compatibleSize(p)
	put(a[4:], uint16(width))
	put(a[6:], uint16(height))
	put(a[8:], uint16(p.FPS))
	put(a[10:], uint16(p.Rate))
	a[12] = 1
	if p.Codec == "h265" {
		a[12] = 2
	}
	switch p.Output(false) {
	case cast.Both:
		a[13] = 1
	case cast.Computer:
		a[13] = 2
	}
	// 高四位分别表示支持统计、实时设置、扩展尺寸回报，以及请求手机原生档。
	put(a[14:], 0xa000|uint16(p.Buffer))
	if p.IsNative() {
		a[14] |= 0x10
	}
	if live {
		a[14] |= 0x40
	}
	_, err := w.Write(a[:])
	return err
}

const (
	Format byte = iota + 1
	Config
	Key
	Delta
	PCM
	Ping
	Stop
	Failure
	Metrics
	LocalAudio
	Capabilities
	Applied
)

type frame struct {
	kind byte
	pts  uint64
	data []byte
}

var limits = [...]uint32{0, 16, 262144, 8 << 20, 8 << 20, 32768, 0, 0, 1, 12, 0, 1, 5}

func readFrame(r io.Reader) (frame, error) {
	var hdr [13]byte
	if _, e := io.ReadFull(r, hdr[:]); e != nil {
		return frame{}, e
	}
	kind, n, pts := hdr[0], binary.BigEndian.Uint32(hdr[1:]), binary.BigEndian.Uint64(hdr[5:])
	if kind < Format || kind > Applied || n > limits[kind] || pts >= 1<<61 || n == 0 && limits[kind] != 0 || kind == Format && n != 8 && n != 16 || kind == PCM && n%4 != 0 || kind == Metrics && n != 12 || kind == Applied && n != 5 {
		return frame{}, ErrWire
	}
	payload := make([]byte, n)
	if _, e := io.ReadFull(r, payload); e != nil {
		return frame{}, e
	}
	return frame{kind, pts, payload}, nil
}

func (f frame) stats() (cast.Source, error) {
	if f.kind != Metrics || len(f.data) != 12 {
		return cast.Source{}, ErrWire
	}
	read := func(n int) int { return int(binary.BigEndian.Uint16(f.data[n:])) }
	m := cast.Source{Panel: read(0), Virtual: read(2), Encoder: read(4), BlockMs: read(6), RateKbps: read(8), Draw: read(10)}
	if max(m.Panel, m.Virtual, m.Encoder, m.Draw) > 1000 {
		return cast.Source{}, ErrWire
	}
	return m, nil
}

// 格式帧前 8 字节与旧端一致，新增 8 字节只报告物理屏幕和共享区域尺寸。
func (f frame) display() (cast.DisplayInfo, error) {
	if f.kind != Format || len(f.data) != 8 && len(f.data) != 16 {
		return cast.DisplayInfo{}, ErrWire
	}
	if len(f.data) == 8 {
		return cast.DisplayInfo{}, nil
	}
	get := func(k int) int { return int(binary.BigEndian.Uint16(f.data[k:])) }
	d := cast.DisplayInfo{
		Panel:   cast.Pixels{Width: get(8), Height: get(10)},
		Capture: cast.Pixels{Width: get(12), Height: get(14)},
	}
	if !d.Capture.Known() || (d.Panel != (cast.Pixels{}) && !d.Panel.Known()) {
		return cast.DisplayInfo{}, ErrWire
	}
	return d, nil
}
func (f frame) profile(expected cast.Profile) (cast.Profile, error) {
	display, err := f.display()
	if err != nil {
		return cast.Profile{}, err
	}
	get := binary.BigEndian.Uint16
	v := expected
	v.Width = int(get(f.data))
	v.Height = int(get(f.data[2:]))
	v.FPS = int(get(f.data[6:]))
	long, short := compatibleSize(expected)
	if display.Capture.Known() {
		if v.Width > display.Capture.Width || v.Height > display.Capture.Height {
			return cast.Profile{}, ErrWire
		}
		if expected.IsNative() {
			long, short = maxNativeSide, maxNativeSide
		}
	}
	if min(v.Width, v.Height) < 16 || max(v.Width, v.Height) > long || min(v.Width, v.Height) > short || v.FPS < 1 || v.FPS > expected.FPS || f.data[5] > 2 {
		return cast.Profile{}, ErrWire
	}
	switch f.data[4] {
	case 1:
		v.Codec = "h264"
	case 2:
		v.Codec = "h265"
	default:
		return cast.Profile{}, ErrWire
	}
	// 只有确认手机已暂停本机媒体播放，才进入仅电脑播放。旧版 APK 不会回传 2。
	if expected.Output(false) == cast.Computer && f.data[5] != 2 {
		return cast.Profile{}, ErrAudioUpgrade
	}
	if f.data[5] == 2 && expected.Output(false) != cast.Computer {
		return cast.Profile{}, ErrWire
	}
	v.Audio = expected.Audio && f.data[5] != 0
	return v, nil
}

// 播放器本机接口沿用 scrcpy 5.1 的会话和访问单元格式。网络中的手机只使用上面的帧类型。
func writeSession(dst io.Writer, p cast.Profile, first bool) error {
	var header [16]byte
	copy(header[:4], p.Codec)
	header[4] = 0x80
	binary.BigEndian.PutUint32(header[8:], uint32(p.Width))
	binary.BigEndian.PutUint32(header[12:], uint32(p.Height))
	if first {
		_, e := dst.Write(header[:])
		return e
	}
	_, e := dst.Write(header[4:])
	return e
}
func writeUnit(dst io.Writer, f frame) error {
	pts := f.pts
	if f.kind == Config {
		pts = 1 << 62
	} else if f.kind == Key {
		pts |= 1 << 61
	}
	var h [12]byte
	binary.BigEndian.PutUint64(h[:], pts)
	binary.BigEndian.PutUint32(h[8:], uint32(len(f.data)))
	if _, e := dst.Write(h[:]); e != nil {
		return e
	}
	_, e := dst.Write(f.data)
	return e
}
