package bridge

import "testing"

func TestADBDisplayProbe(t *testing.T) {
	d := readDisplaySize("Physical size: 1440x3200\r\nOverride size: 1080x2400\r\n")
	if d.Panel.String() != "1440 × 3200" || d.Capture.String() != "1080 × 2400" || d.Capture.OrientedLike(1920, 864).String() != "2400 × 1080" {
		t.Fatal("物理分辨率、设置分辨率或旋转处理错误", d)
	}
	d = readDisplaySize("Physical size: 1840x2208\n")
	if d.Panel.Width != 1840 || d.Panel != d.Capture {
		t.Fatal(d)
	}
	for _, invalid := range []string{"", "Physical size: 0x0", "Physical size: 30000x20000", "error 1440x3200", "Physical size: 1440x3200; reset"} {
		d = readDisplaySize(invalid)
		if d.Panel.Known() || d.Capture.Known() {
			t.Fatal("不应推断未知尺寸", invalid)
		}
	}
}
