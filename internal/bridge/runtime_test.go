package bridge_test

import (
	"airlink/internal/bridge"
	"airlink/internal/cast"
	"context"
	"os"
	"testing"
	"time"
)

func TestLocalADBServerCanStartAndExit(t *testing.T) {
	dir := os.Getenv("AIRLINK_TEST_ADB")
	if dir == "" {
		t.Skip("需要官方 scrcpy 工具目录")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	s, e := bridge.Open(ctx, dir, selected)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if _, e = s.Services(ctx); e != nil {
		t.Fatal(e)
	}
	s.Close()
	if _, e = s.Services(ctx); e == nil {
		t.Fatal("关停后不应自动重启服务")
	}
}

func TestScrcpyRefusesOffNetworkTargets(t *testing.T) {
	dir := os.Getenv("AIRLINK_TEST_ADB")
	if dir == "" {
		t.Skip("需要官方 scrcpy 工具目录")
	}
	s, e := bridge.Open(t.Context(), dir, selected)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	for _, serial := range []string{"--tcpip", "127.0.0.1:5512", "192.168.20.13:5560", "203.0.113.1:5555"} {
		if err := s.Mirror(t.Context(), serial, cast.Ultra(), nil); err != bridge.ErrOffline {
			t.Fatalf("不应启动 %s %v", serial, err)
		}
	}
}
