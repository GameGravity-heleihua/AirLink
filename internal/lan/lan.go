// Package lan 只允许应用选中的局域网接口收发连接请求。
package lan

import (
	"encoding/binary"
	"net"
	"net/netip"
	"sort"
	"strings"
)

type Network struct {
	Name    string
	Index   int
	Address netip.Prefix
}

func (n Network) Local() netip.Addr { return n.Address.Addr() }

// Contains 排除主机自身和广播地址，不能用二维码邀请连接到其他网段。
func (n Network) Contains(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.Is4() || !ip.IsPrivate() || n.Local() == ip || !n.Address.Contains(ip) {
		return false
	}
	if n.Address.Bits() >= 31 {
		return true
	}
	b := ip.As4()
	hostmask := uint32(0xffffffff) >> n.Address.Bits()
	id := binary.BigEndian.Uint32(b[:]) & hostmask
	return id != 0 && id != hostmask
}

// Available 优先实际以太网，避免把 VPN 或虚拟交换机的地址放进手机二维码。
func Available() []Network {
	ifaces, _ := net.Interfaces()
	var nets []Network
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 || len(i.HardwareAddr) != 6 {
			continue
		}
		name := strings.ToLower(i.Name)
		if strings.Contains(name, "loopback") || strings.Contains(name, "vethernet (default switch)") || strings.Contains(name, "tunnel") || strings.Contains(name, "vmware") || strings.Contains(name, "virtualbox") {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			p, err := netip.ParsePrefix(a.String())
			if err == nil && p.Addr().Is4() && p.Addr().IsPrivate() && p.Bits() >= 8 && p.Bits() < 32 {
				nets = append(nets, Network{Name: i.Name, Index: i.Index, Address: p})
			}
		}
	}
	priority := func(n Network) int {
		name := strings.ToLower(n.Name)
		if strings.Contains(name, "vethernet") || strings.Contains(name, "virtual") || strings.Contains(name, "vpn") {
			return 3
		}
		if strings.Contains(name, "以太网") || strings.Contains(name, "ethernet") {
			return 0
		}
		return 1
	}
	sort.SliceStable(nets, func(i, j int) bool { return priority(nets[i]) < priority(nets[j]) })
	return nets
}
