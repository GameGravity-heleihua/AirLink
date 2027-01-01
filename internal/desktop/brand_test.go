package desktop

import (
	"airlink/internal/brand"
	"airlink/internal/cast"
	"airlink/internal/kit"
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestProjectionNameMatchesHome(t *testing.T) {
	args := cast.Native().Scrcpy("demo")
	if !slices.Contains(args, "--window-title="+brand.WindowTitle) {
		t.Fatal("ADB 播放器没有使用首页的应用名")
	}
}

func TestPlayerUsesHomeIcon(t *testing.T) {
	if os.Getenv("AIRLINK_CHECK_KIT") != "1" {
		t.Skip("打包后验证播放器图标")
	}
	root, err := kit.Prepare(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "AirLink.png"))
	if err != nil || !bytes.Equal(data, LogoSize(256)) {
		t.Fatal("任务栏图标与首页图标不一致", err)
	}
	client, err := os.ReadFile(filepath.Join(root, "scrcpy.exe"))
	if err != nil {
		t.Fatal(err)
	}
	for _, px := range []int{16, 24, 32, 48, 64, 128, 256} {
		if !bytes.Contains(client, LogoSize(px)) {
			t.Errorf("缺少与首页一致的 %d 像素图标", px)
		}
	}
}
