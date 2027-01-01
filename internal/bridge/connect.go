package bridge

import (
	"airlink/internal/link"
	"context"
	"errors"
	"net/netip"
	"regexp"
	"strings"
	"time"
)

var (
	ErrAuth     = errors.New("需要在手机上确认首次授权")
	ErrExpired  = errors.New("授权码已过期，请重新生成")
	ErrPair     = errors.New("授权未完成，请在手机上重新扫码")
	ErrOffline  = errors.New("手机未在线，请确认无线调试已开启，或手动输入连接地址")
	guidPattern = regexp.MustCompile("\\[guid=([a-zA-Z0-9_.-]{1,160})\\]")
)

// PairResult 需要明确的成功消息和完全匹配的端点，不能仅判断退出码。
func PairResult(output string, expected netip.AddrPort) (string, error) {
	prefix := "Successfully paired to " + expected.String()
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "Enter pairing code:"))
		if line == prefix {
			return "", nil
		}
		if strings.HasPrefix(line, prefix+" ") {
			if m := guidPattern.FindStringSubmatch(line); m != nil {
				return m[1], nil
			}
		}
	}
	return "", ErrPair
}

func (s *Server) wait(ctx context.Context, d time.Duration, match func(Services) (netip.AddrPort, bool)) (netip.AddrPort, bool) {
	end := time.Now().Add(d)
	for ctx.Err() == nil && s.ctx.Err() == nil && time.Now().Before(end) {
		services, e := s.Services(ctx)
		if e == nil {
			if hp, ok := match(services); ok {
				return hp, true
			}
		}
		select {
		case <-ctx.Done():
		case <-s.ctx.Done():
		case <-time.After(550 * time.Millisecond):
		}
	}
	return netip.AddrPort{}, false
}

// Pair 支持直接扫系统授权码，也可在手机先扫普通邀请后将授权限制到该手机地址。
func (s *Server) Pair(ctx context.Context, q link.Grant, peer netip.Addr, onMatch func(netip.Addr)) (string, error) {
	hp, found := s.wait(ctx, 150*time.Second, func(d Services) (netip.AddrPort, bool) { return d.Pair(q.Service, peer) })
	if !found {
		return "", ErrExpired
	}
	onMatch(hp.Addr())
	return s.PairCode(ctx, hp, q.Secret)
}

func (s *Server) PairCode(ctx context.Context, hp netip.AddrPort, code string) (string, error) {
	if !s.network.Contains(hp.Addr()) || hp.Port() < 1024 || code == "" || strings.ContainsAny(code, "\n\r") {
		return "", ErrPair
	}
	out, e := s.adb(ctx, 12*time.Second, code, "pair", hp.String())
	if e != nil {
		return "", ErrPair
	}
	guid, e := PairResult(out, hp)
	if e != nil {
		return "", e
	}
	return s.Reconnect(ctx, hp.Addr(), guid, 12*time.Second)
}

func (s *Server) Reconnect(ctx context.Context, peer netip.Addr, guid string, d time.Duration) (string, error) {
	endpoint, found := s.wait(ctx, d, func(d Services) (netip.AddrPort, bool) { return d.Connect(peer, guid) })
	if !found {
		return "", ErrOffline
	}
	return s.Connect(ctx, endpoint)
}

// Connect 只在 ADB 明确报告对应端点在线时才把序列号交给 scrcpy。
func (s *Server) Connect(ctx context.Context, hp netip.AddrPort) (string, error) {
	if !s.network.Contains(hp.Addr()) || hp.Port() < 1024 {
		return "", ErrOffline
	}
	key := hp.String()
	out, e := s.adb(ctx, 7*time.Second, "", "connect", key)
	if e != nil || strings.Contains(strings.ToLower(out), "failed to authenticate") {
		return "", ErrAuth
	}
	if !strings.Contains(strings.ToLower(out), "connected to "+key) {
		return "", ErrOffline
	}
	for range 10 {
		state, _ := s.adb(ctx, time.Second, "", "devices")
		for _, line := range strings.Split(state, "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == key && fields[1] == "device" {
				return key, nil
			}
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		time.Sleep(150 * time.Millisecond)
	}
	return "", ErrAuth
}
