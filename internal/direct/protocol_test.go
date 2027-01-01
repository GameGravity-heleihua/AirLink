package direct

import (
	"airlink/internal/cast"
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"
)

func TestOnlyCompleteMessages(t *testing.T) {
	for _, size := range []uint32{0, 1, 1024, 0x7fffffff} {
		var b bytes.Buffer
		b.WriteByte(Key)
		binary.Write(&b, binary.BigEndian, size)
		binary.Write(&b, binary.BigEndian, uint64(105))
		b.Write([]byte{1})
		p, e := readFrame(&b)
		if size == 1 && (e != nil || p.pts != 105 || p.kind != Key || len(p.data) != 1) {
			t.Fatal(e)
		}
		if size != 1 && e == nil {
			t.Fatal("不得转发未收齐的视频帧")
		}
	}
}

func TestPinnedInvite(t *testing.T) {
	id, err := NewIdentity(netip.MustParseAddr("192.168.1.3"))
	if err != nil || len(id.Pin) != 43 {
		t.Fatal(id.Pin, err)
	}
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	secret := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	errc := make(chan error, 1)
	go func() {
		c, k, err := id.ReadHello(a)
		if err == nil && k != secret {
			err = io.ErrUnexpectedEOF
		}
		if err == nil {
			_, err = c.Write([]byte("OKAY"))
		}
		errc <- err
	}()
	b.SetDeadline(time.Now().Add(4 * time.Second))
	leaf := id.config.Certificates[0].Certificate[0]
	client := tls.Client(b, &tls.Config{RootCAs: trust(t, leaf), ServerName: "192.168.1.3", MinVersion: tls.VersionTLS13})
	if _, err = client.Write([]byte("AL01" + secret)); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(client.ConnectionState().PeerCertificates[0].Raw)
	if base64.RawURLEncoding.EncodeToString(digest[:]) != id.Pin {
		t.Fatal("扫码指纹不匹配")
	}
	var answer [4]byte
	if _, err = io.ReadFull(client, answer[:]); err != nil || string(answer[:]) != "OKAY" {
		t.Fatal(err)
	}
	if err = <-errc; err != nil {
		t.Fatal(err)
	}
}

func trust(t *testing.T, data []byte) *x509.CertPool {
	cert, e := x509.ParseCertificate(data)
	if e != nil {
		t.Fatal(e)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return pool
}

func TestMetricsVersionAndBounds(t *testing.T) {
	var prof bytes.Buffer
	if e := sendProfile(&prof, cast.Ultra()); e != nil {
		t.Fatal(e)
	}
	if prof.Bytes()[14]&0x80 == 0 {
		t.Fatal("未宣告统计支持")
	}
	var body []byte
	for _, n := range []uint16{120, 120, 117, 13, 32000, 119} {
		body = binary.BigEndian.AppendUint16(body, n)
	}
	var b bytes.Buffer
	b.WriteByte(Metrics)
	binary.Write(&b, binary.BigEndian, uint32(len(body)))
	binary.Write(&b, binary.BigEndian, uint64(0))
	b.Write(body)
	packet, e := readFrame(&b)
	if e != nil {
		t.Fatal(e)
	}
	v, e := packet.stats()
	if e != nil || v.Encoder != 117 || v.Panel != 120 || v.Virtual != 120 || v.Draw != 119 || v.BlockMs != 13 {
		t.Fatal(v, e)
	}
	packet.data[0] = 0xff
	if _, e = packet.stats(); e == nil {
		t.Fatal("异常数字不得进入界面")
	}
}

func TestSpeakerRequestNeedsMobileAcknowledgement(t *testing.T) {
	for index, route := range []cast.AudioOutput{cast.Phone, cast.Both, cast.Computer} {
		target := cast.Native()
		target.SetOutput(route)
		var buf bytes.Buffer
		if err := sendProfile(&buf, target); err != nil || buf.Bytes()[13] != byte(index) {
			t.Fatal("声音设置未正确下发", route, err)
		}
		f := frame{kind: Format, data: []byte{0x4, 0xb0, 0x0a, 0x6e, 2, byte(index), 0, 120}}
		v, e := f.profile(target)
		if e != nil || v.Output(false) != route {
			t.Fatal("无法识别手机回报", index, v, e)
		}
		if route == cast.Computer {
			f.data[5] = 0
			if _, e = f.profile(target); e != ErrAudioUpgrade {
				t.Fatal("旧端未确认手机静音，禁止误报成功")
			}
		} else {
			f.data[5] = 2
			if _, e = f.profile(target); e == nil {
				t.Fatal("拒绝未授权的静音模式")
			}
		}
	}
}
