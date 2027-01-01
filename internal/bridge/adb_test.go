package bridge_test

import (
	"airlink/internal/bridge"
	"airlink/internal/lan"
	"net/netip"
	"testing"
)

var selected = lan.Network{Address: netip.MustParsePrefix("192.168.21.2/24")}
var realIP = netip.MustParseAddr("192.168.21.31")

const services = "List of discovered mdns services\n" +
	"studio-different  _adb-tls-pairing._tcp. 192.168.21.30:54321\n" +
	"studio-LINK71\t_adb-tls-pairing._tcp\t192.168.21.31:40011\n" +
	"adb-pixel-AD731 _adb-tls-connect._tcp. 192.168.21.30:40077\n" +
	"adb-redmi-IBSY71  _adb-tls-connect._tcp  192.168.21.31:41287\n" +
	"adb-rogue _adb-tls-connect._tcp 192.168.22.30:49999\n" +
	"bad _adb._tcp 192.168.21.31:5555\n"

func TestAuthorizesOnlyCurrentQRAndLooksUpSeparateConnectPort(t *testing.T) {
	srvs := bridge.Discover(selected, services)
	p, ok := srvs.Pair("studio-LINK71", realIP)
	if !ok || p.String() != "192.168.21.31:40011" {
		t.Fatal(p)
	}
	if _, ok := srvs.Pair("studio-different", realIP); ok {
		t.Fatal("扫码手机地址不匹配")
	}
	dest, ok := srvs.Connect(realIP, "adb-redmi-IBSY71")
	if !ok || dest.String() != "192.168.21.31:41287" {
		t.Fatal(dest)
	}
	if _, ok := srvs.Connect(realIP, "adb-pixel-AD731"); ok {
		t.Fatal("错误复用其他设备端口")
	}
	if _, ok := srvs.Connect(netip.MustParseAddr("192.168.22.30"), ""); ok {
		t.Fatal("不接受其他子网")
	}
}

func TestNeverUsesAmbiguousPeerOrADBError(t *testing.T) {
	s := bridge.Discover(selected, services+"adb-dupe _adb-tls-connect._tcp 192.168.21.31:34532\n")
	if _, ok := s.Connect(realIP, ""); ok {
		t.Fatal("多条同地址服务不能猜测")
	}
	good := "Enter pairing code: Successfully paired to 192.168.21.31:40011 [guid=adb-redmi-IBSY71]"
	pair := netip.MustParseAddrPort("192.168.21.31:40011")
	if id, err := bridge.PairResult(good, pair); err != nil || id != "adb-redmi-IBSY71" {
		t.Fatal(id, err)
	}
	for _, bad := range []string{"Failed: Successfully paired but server returned unknown response=", "Successfully paired to 192.168.21.11:40011 [guid=bad]", "Failed: Wrong password or connection dropped."} {
		if _, err := bridge.PairResult(bad, pair); err == nil {
			t.Fatalf("不应确认 %s", bad)
		}
	}
}
