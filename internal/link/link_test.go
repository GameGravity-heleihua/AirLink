package link_test

import (
	"airlink/internal/link"
	"net/netip"
	"strings"
	"testing"
)

func TestLANInviteFitsOrdinaryCamera(t *testing.T) {
	host := netip.MustParseAddrPort("192.168.1.32:46321")
	first := link.Invite(host)
	second := link.Invite(host)
	if !strings.HasPrefix(first, "http://192.168.1.32:46321/#") || first == second || len(strings.Split(first, "#")[1]) < 24 {
		t.Fatal("普通相机需要携带独立随机标记的局域网地址")
	}
}

func TestAndroidAuthorizationQR(t *testing.T) {
	q := link.Authorization()
	other := link.Authorization()
	if q.Service == other.Service || !strings.HasPrefix(q.Service, "studio-") || len(q.Secret) < 12 ||
		q.Payload() != "WIFI:T:ADB;S:"+q.Service+";P:"+q.Secret+";;" || strings.ContainsAny(q.Secret+q.Service, ";,:\\\"") {
		t.Fatal("授权码应匹配安卓无线调试协议，并且不能重复")
	}
}
