// Package bridge 是可选的 scrcpy 高帧投屏通道。只对本次扫描的局域网手机建立连接。
package bridge

import (
	"airlink/internal/lan"
	"net/netip"
	"strings"
)

type record struct {
	name     string
	pair     bool
	endpoint netip.AddrPort
}

type Services []record

func Discover(network lan.Network, output string) Services {
	var res Services
	for _, line := range strings.Split(output, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 {
			continue
		}
		typ := strings.TrimSuffix(strings.TrimSuffix(f[1], "."), ".local")
		if typ != "_adb-tls-pairing._tcp" && typ != "_adb-tls-connect._tcp" {
			continue
		}
		for _, raw := range f[2:] {
			hp, err := netip.ParseAddrPort(strings.Trim(raw, ","))
			if err != nil || hp.Port() < 1024 || !network.Contains(hp.Addr()) {
				continue
			}
			res = append(res, record{strings.TrimSuffix(f[0], "."), typ == "_adb-tls-pairing._tcp", hp})
			break
		}
	}
	return res
}

func (s Services) find(pair bool, who netip.Addr, id string) (netip.AddrPort, bool) {
	var found netip.AddrPort
	for _, a := range s {
		if a.pair != pair || who.IsValid() && a.endpoint.Addr() != who || id != "" && !strings.EqualFold(a.name, id) {
			continue
		}
		if found.IsValid() && a.endpoint != found {
			return netip.AddrPort{}, false
		}
		found = a.endpoint
	}
	return found, found.IsValid()
}

func (s Services) Pair(name string, peer netip.Addr) (netip.AddrPort, bool) {
	if name == "" {
		return netip.AddrPort{}, false
	}
	return s.find(true, peer, name)
}

func (s Services) Connect(peer netip.Addr, guid string) (netip.AddrPort, bool) {
	if !peer.IsValid() {
		return netip.AddrPort{}, false
	}
	return s.find(false, peer, guid)
}
