package diagnostic_test

import (
	"airlink/internal/diagnostic"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPrivateBoundedLog(t *testing.T) {
	dir := t.TempDir()
	diagnostic.Start(dir)
	defer diagnostic.Start("")
	diagnostic.Event("JOIN")
	diagnostic.Event("123456,192.168.0.8,token")
	diagnostic.Event("APP-HELLO")
	diagnostic.Event("APP-FORMAT", 2670, 1200, 120)
	diagnostic.Event("VIDEO")
	for range 50 {
		diagnostic.Occasionally("POLL", 10*time.Second)
	}
	out, err := os.ReadFile(filepath.Join(dir, "connection-log.txt"))
	if err != nil {
		t.Fatal(err)
	}
	log := string(out)
	if strings.Contains(log, "123456") || strings.Contains(log, "192.168") || strings.Count(log, "POLL") != 1 || !strings.Contains(log, "2670 × 1200") || !strings.Contains(log, "手机") || !strings.Contains(log, "VIDEO") {
		t.Fatal(log)
	}
	if s := diagnostic.Tail(2); strings.Count(s, "\n") != 1 || !strings.Contains(s, "首帧") {
		t.Fatal(s)
	}
	for range 220 {
		diagnostic.Event("PAGE")
	}
	out, _ = os.ReadFile(diagnostic.Path())
	if bytes := len(out); bytes > 65536 || bytes == 0 {
		t.Fatal(bytes)
	}
	if strings.Contains(string(out), "VIDEO") {
		t.Fatal("过期记录仍被保存")
	}
	diagnostic.Start(dir)
	out, _ = os.ReadFile(diagnostic.Path())
	if !strings.Contains(string(out), "PAGE") {
		t.Fatal("重启没有保留上次可查记录")
	}
}
