package bridge

import (
	"airlink/internal/lan"
	"airlink/internal/player"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var errADB = errors.New("本机调试服务未就绪，请检查应用组件后重试")

// Server 使用单独的回环端口和只属于本进程的前台 ADB。不会停止 Android Studio 使用的服务器。
type Server struct {
	dir     string
	network lan.Network
	env     []string
	ctx     context.Context
	stop    context.CancelFunc
	done    chan struct{}
}

func Open(ctx context.Context, dir string, network lan.Network) (*Server, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, errADB
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	session, cancel := context.WithCancel(ctx)
	s := &Server{dir: dir, network: network, ctx: session, stop: cancel, done: make(chan struct{})}
	for _, v := range os.Environ() {
		key, _, _ := strings.Cut(v, "=")
		switch strings.ToUpper(key) {
		case "ADB", "ADB_SERVER_SOCKET", "ANDROID_ADB_SERVER_PORT", "ANDROID_ADB_SERVER_ADDRESS", "ADB_MDNS", "ADB_MDNS_AUTO_CONNECT", "ADB_MDNS_OPENSCREEN", "ADB_LOCAL_TRANSPORT_MAX_PORT", "ANDROID_SERIAL", "SCRCPY_SERVER_PATH", "ADB_TRACE", "ADB_VENDOR_KEYS":
			continue
		}
		s.env = append(s.env, v)
	}
	s.env = append(s.env, "ADB="+filepath.Join(dir, "adb.exe"), "SCRCPY_SERVER_PATH="+filepath.Join(dir, "scrcpy-server"),
		fmt.Sprintf("ADB_SERVER_SOCKET=tcp:%d", port), "ADB_MDNS=1", "ADB_MDNS_OPENSCREEN=0",
		"ADB_MDNS_AUTO_CONNECT=0", "ADB_LOCAL_TRANSPORT_MAX_PORT=0")
	proc := s.command(session, "adb.exe", "--one-device", "AIRLINK-LAN-ONLY", "server", "nodaemon")
	if proc.Start() != nil {
		cancel()
		return nil, errADB
	}
	go func() { _ = proc.Wait(); cancel(); close(s.done) }()
	for range 65 {
		select {
		case <-session.Done():
			return nil, errADB
		case <-time.After(85 * time.Millisecond):
		}
		c, e := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.1:%d", port), 110*time.Millisecond)
		if e == nil {
			c.SetDeadline(time.Now().Add(time.Second))
			_, e = c.Write([]byte("000chost:version"))
			var ok [4]byte
			if e == nil {
				_, e = c.Read(ok[:])
			}
			c.Close()
			if e == nil && string(ok[:]) == "OKAY" {
				return s, nil
			}
		}
	}
	s.Close()
	return nil, errADB
}

func (s *Server) Close() {
	s.stop()
	select {
	case <-s.done:
	case <-time.After(2500 * time.Millisecond):
	}
}

func (s *Server) command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := player.Command(ctx, filepath.Join(s.dir, name), args...)
	cmd.Env = s.env
	return cmd
}

func (s *Server) adb(ctx context.Context, timeout time.Duration, input string, args ...string) (string, error) {
	if s.ctx.Err() != nil || ctx.Err() != nil {
		return "", errADB
	}
	limited, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	detach := context.AfterFunc(s.ctx, cancel)
	defer detach()
	cmd := s.command(limited, "adb.exe", args...)
	if input != "" {
		cmd.Stdin = strings.NewReader(input + "\n")
	}
	out, e := cmd.CombinedOutput()
	if e != nil {
		return "", errADB
	}
	return string(out), nil
}

func (s *Server) Services(ctx context.Context) (Services, error) {
	out, e := s.adb(ctx, 3*time.Second, "", "mdns", "services")
	if e != nil {
		return nil, e
	}
	return Discover(s.network, out), nil
}
