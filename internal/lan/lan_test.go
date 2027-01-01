package lan_test

import (
	"airlink/internal/lan"
	"net/netip"
	"testing"
)

var desk = lan.Network{Address: netip.MustParsePrefix("192.168.16.7/24")}

func TestOnlyPeersInSelectedLAN(t *testing.T) {
	for _, s := range []string{"192.168.16.1", "192.168.16.99", "192.168.16.254"} {
		if !desk.Contains(netip.MustParseAddr(s)) {
			t.Errorf("应允许局域网手机 %s", s)
		}
	}
	for _, s := range []string{"192.168.16.0", "192.168.16.7", "192.168.16.255", "192.168.17.5", "127.0.0.1", "203.0.113.7", "::1", "0.0.0.0"} {
		if desk.Contains(netip.MustParseAddr(s)) {
			t.Errorf("不应接受 %s", s)
		}
	}
}
