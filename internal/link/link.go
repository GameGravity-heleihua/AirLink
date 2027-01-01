// Package link 构造一次性局域网投屏邀请与安卓系统授权码。
package link

import (
	"crypto/rand"
	"net/netip"
)

// Invite 把随机标记放在 URL 片段里，避免它随首次 GET 进入访问记录。
func Invite(host netip.AddrPort) string {
	return "http://" + host.String() + "/#" + rand.Text()
}

// Grant 的口令只用于当次系统配对，不通过手机网页或命令行参数传输。
type Grant struct {
	Service, Secret string
}

func Authorization() Grant {
	return Grant{Service: "studio-" + rand.Text()[:10], Secret: rand.Text()[:16]}
}

func (g Grant) Payload() string {
	return "WIFI:T:ADB;S:" + g.Service + ";P:" + g.Secret + ";;"
}
