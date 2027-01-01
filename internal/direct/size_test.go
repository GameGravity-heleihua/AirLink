package direct

import (
	"airlink/internal/cast"
	"bytes"
	"encoding/binary"
	"testing"
)

func geometryFrame(w, h, sw, sh, cw, ch int) frame {
	var b []byte
	for _, n := range []int{w, h, 0x0201, 120, sw, sh, cw, ch} {
		b = binary.BigEndian.AppendUint16(b, uint16(n))
	}
	return frame{kind: Format, data: b}
}
func TestNativeNegotiationAndLegacyLimits(t *testing.T) {
	native := cast.Native()
	var a, b bytes.Buffer
	if sendOffer(&a, native, true) != nil || sendOffer(&b, cast.Ultra(), true) != nil {
		t.Fatal("发送参数失败")
	}
	if a.Bytes()[14]&0xf0 != 0xf0 || b.Bytes()[14]&0xf0 != 0xe0 {
		t.Fatal("未区分原生和固定分辨率")
	}
	if binary.BigEndian.Uint16(a.Bytes()[4:]) != 3200 || binary.BigEndian.Uint16(a.Bytes()[6:]) != 1800 {
		t.Fatal("旧手机无法识别原生档")
	}
	q := cast.Update{ID: 53, Profile: native, Fields: cast.Size}
	if !bytes.Equal(mobilePacket(q)[6:10], make([]byte, 4)) {
		t.Fatal("新手机未收到按源尺寸采集的指令")
	}
	if !bytes.Equal(mobilePacketFor(q, false)[6:10], a.Bytes()[4:8]) {
		t.Fatal("不能向旧手机发送零尺寸")
	}
	legacy := geometryFrame(1080, 2412, 0, 0, 0, 0)
	legacy.data = legacy.data[:8]
	if _, err := legacy.profile(native); err != nil {
		t.Fatal(err)
	}
	if d, err := legacy.display(); err != nil || d.Panel.Known() || d.Capture.Known() {
		t.Fatal("未报告屏幕时不得以解码值代替")
	}
}
func TestSourceReportedApartFromStream(t *testing.T) {
	for _, f := range []frame{
		geometryFrame(1440, 3200, 1440, 3200, 1440, 3200),
		geometryFrame(3200, 1440, 3200, 1440, 3200, 1440),
		geometryFrame(1920, 2040, 1920, 2040, 1920, 2040),
		geometryFrame(1512, 3440, 1512, 3440, 1512, 3440),
		geometryFrame(1072, 1912, 1440, 3120, 1079, 1915),
		geometryFrame(1080, 2400, 0, 0, 1080, 2400),
	} {
		packet := binary.BigEndian.AppendUint32([]byte{Format}, 16)
		packet = binary.BigEndian.AppendUint64(packet, 0)
		parsed, err := readFrame(bytes.NewReader(append(packet, f.data...)))
		if err != nil {
			t.Fatal(err)
		}
		p, err := parsed.profile(cast.Native())
		if err != nil {
			t.Fatal(err)
		}
		d, err := parsed.display()
		if err != nil || !d.Capture.Known() || p.Width > d.Capture.Width || p.Height > d.Capture.Height {
			t.Fatal(p, d, err)
		}
	}
	f := geometryFrame(864, 1920, 1440, 3200, 1080, 2400)
	if _, e := f.profile(cast.Smooth()); e == nil {
		t.Fatal("不能超过固定档帧率上限")
	}
	f.data[7] = 60
	if _, e := f.profile(cast.Smooth()); e != nil {
		t.Fatal(e)
	}
	d, _ := f.display()
	if d.Panel.String() != "1440 × 3200" || d.Capture.String() != "1080 × 2400" {
		t.Fatal("丢失原始尺寸")
	}
	for _, bad := range []frame{
		geometryFrame(1440, 3200, 1440, 3200, 1080, 2400),
		geometryFrame(200, 300, 0, 2400, 200, 300),
		geometryFrame(200, 300, 200, 300, 0, 0),
		geometryFrame(2048, 4098, 2048, 4098, 2048, 4098),
		geometryFrame(1080, 2400, 65535, 2400, 1080, 2400),
		{kind: Format, data: f.data[:12]},
	} {
		if _, e := bad.profile(cast.Native()); e == nil {
			t.Error("不应接受无效尺寸", bad)
		}
	}
}
