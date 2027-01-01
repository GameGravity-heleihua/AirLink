package kit_test

import (
	"airlink/internal/kit"
	"os"
	"path/filepath"
	"testing"
)

func TestCleanBundleAndRepair(t *testing.T) {
	if os.Getenv("AIRLINK_CHECK_KIT") != "1" {
		t.Skip("打包测试单独运行")
	}
	base := t.TempDir()
	d, e := kit.Prepare(base)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"adb.exe", "scrcpy.exe", "scrcpy-server", "SDL3.dll"} {
		fn := filepath.Join(d, name)
		st, e := os.Stat(fn)
		if e != nil || st.Size() < 100000 {
			t.Fatal("缺少依赖", name)
		}
	}
	fn := filepath.Join(d, "scrcpy-server")
	if e = os.WriteFile(fn, []byte("broken"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = kit.Prepare(base); e != nil {
		t.Fatal(e)
	}
	if st, _ := os.Stat(fn); st.Size() < 100000 {
		t.Fatal("未修复损坏文件")
	}
}
