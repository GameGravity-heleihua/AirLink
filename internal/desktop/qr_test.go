package desktop

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/skip2/go-qrcode"
)

func TestRoundedQRCodeKeepsSamplingGrid(t *testing.T) {
	samples := []string{
		"http://192.168.1.2:19771/app#AL1.ABCDEFGHIJKLMNOPQRSTUVWXYZ." + strings.Repeat("Q", 43),
		"http://192.168.200.216:42003/#ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		"WIFI:T:ADB;S:studio-qa;P:TEST123456;;",
	}
	for index, value := range samples {
		code, err := qrcode.New(value, qrcode.Medium)
		if err != nil {
			t.Fatal(err)
		}
		cells := code.Bitmap()
		bitmap := roundedQR(cells)
		size := bitmap.Bounds().Dx()
		pitch := size / len(cells)
		dark := func(x, y int) bool {
			r, _, _, a := bitmap.At(x, y).RGBA()
			if a != 65535 {
				t.Fatal("二维码出现透明像素")
			}
			return r < 32768
		}
		for y, row := range cells {
			for x, bit := range row {
				if dark(x*pitch+pitch/2, y*pitch+pitch/2) != bit {
					t.Fatalf("二维码采样点错误 %d %d", x, y)
				}
			}
		}
		for x := 0; x < size; x++ {
			for y := 0; y < 4*pitch; y++ {
				if dark(x, y) || dark(y, x) || dark(size-1-y, x) || dark(x, size-1-y) {
					t.Fatal("二维码静区被侵占")
				}
			}
		}
		if dark(4*pitch, 4*pitch) {
			t.Fatal("定位框仍是直角")
		}
		if dir := os.Getenv("AIRLINK_QR_SAMPLES"); dir != "" {
			file, e := os.Create(filepath.Join(dir, fmt.Sprintf("matrix-%d.png", index)))
			if e != nil {
				t.Fatal(e)
			}
			e = png.Encode(file, bitmap)
			file.Close()
			if e != nil {
				t.Fatal(e)
			}
		}
	}
}
