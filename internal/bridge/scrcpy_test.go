package bridge

import (
	"airlink/internal/cast"
	"airlink/internal/lan"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// 仅供测试二进制使用的本地视频源。只走回环套接字，不调用手机、不执行 shell 命令。
func TestMain(m *testing.M) {
	if root := os.Getenv("AIRLINK_LOOPBACK_CHILD"); root != "" {
		if err := fixtureCommand(root, os.Args[1:]); err != nil {
			os.WriteFile(filepath.Join(root, "source.error"), []byte(err.Error()), 0600)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

const labID = "192.168.21.31:41287"

func fixtureCommand(root string, a []string) error {
	if len(a) > 2 && a[0] == "-s" && a[1] == labID {
		a = a[2:]
	}
	if len(a) == 0 {
		return fmt.Errorf("缺少命令")
	}
	switch a[0] {
	case "start-server", "push":
		return nil
	case "devices":
		fmt.Println("List of devices attached")
		fmt.Println(labID + "\tdevice product:airlink model:AirLink_Lab device:lab transport_id:1")
		fmt.Println()
		return nil
	case "reverse":
		if len(a) < 3 {
			return fmt.Errorf("无效的测试端口")
		}
		if a[1] == "--remove" {
			return nil
		}
		if strings.HasPrefix(a[1], "localabstract:scrcpy") && strings.HasPrefix(a[2], "tcp:") {
			port, e := strconv.ParseUint(a[2][4:], 10, 16)
			if e != nil || port < 1024 {
				return fmt.Errorf("端口范围错误")
			}
			return os.WriteFile(filepath.Join(root, "port.txt"), []byte(strconv.Itoa(int(port))), 0600)
		}
	case "shell":
		if len(a) >= 2 && a[1] == "getprop" {
			fmt.Println("35")
			return nil
		}
		opts := " " + strings.Join(a[1:], " ") + " "
		if strings.Contains(opts, " app_process ") && strings.Contains(opts, " control=false ") && strings.Contains(opts, " audio=false ") {
			return feed(root)
		}
	}
	return fmt.Errorf("测试收到未知命令 %s", strings.Join(a, " "))
}

func feed(root string) error {
	port, err := os.ReadFile(filepath.Join(root, "port.txt"))
	if err != nil {
		return err
	}
	data, err := os.ReadFile(os.Getenv("AIRLINK_LAB_HEVC"))
	if err != nil {
		return err
	}
	aud := []byte{0, 0, 0, 1, 0x46, 1}
	chunks := bytes.Split(data, aud)
	if len(chunks) != 721 || len(chunks[0]) != 0 {
		return fmt.Errorf("测试流不是 720 帧")
	}
	c, err := net.DialTimeout("tcp4", "127.0.0.1:"+string(port), time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetWriteDeadline(time.Now().Add(8 * time.Second))
	meta := make([]byte, 64)
	copy(meta, "AirLink Lab")
	meta = append(meta, "h265"...)
	meta = binary.BigEndian.AppendUint32(meta, 1<<31)
	meta = binary.BigEndian.AppendUint32(meta, 2560)
	meta = binary.BigEndian.AppendUint32(meta, 1440)
	if _, err = c.Write(meta); err != nil {
		return err
	}
	start := time.Now()
	for i, nal := range chunks[1:] {
		pts := uint64(i) * 1000000 / 144
		if i%72 == 0 {
			pts |= 1 << 61
		}
		h := binary.BigEndian.AppendUint64(nil, pts)
		h = binary.BigEndian.AppendUint32(h, uint32(len(aud)+len(nal)))
		time.Sleep(time.Until(start.Add(time.Second * time.Duration(i) / 144)))
		if _, err = c.Write(append(h, aud...)); err != nil {
			return err
		}
		if _, err = c.Write(nal); err != nil {
			return err
		}
	}
	time.Sleep(300 * time.Millisecond)
	return nil
}

func TestScrcpyWindowWithSyntheticPhone(t *testing.T) {
	source, dir := os.Getenv("AIRLINK_LAB_HEVC"), os.Getenv("AIRLINK_TEST_ADB")
	if source == "" || dir == "" || os.Getenv("AIRLINK_TEST_WINDOW") != "1" {
		t.Skip("需要显式启用本机窗口和合成测试流")
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	server := &Server{dir: dir, network: lan.Network{Address: netip.MustParsePrefix("192.168.21.2/24")}, ctx: ctx}
	server.env = append(os.Environ(), "ADB="+exe, "AIRLINK_LOOPBACK_CHILD="+root, "SCRCPY_SERVER_PATH="+filepath.Join(dir, "scrcpy-server"))
	p := cast.Ultra()
	p.Audio = false
	var last cast.Meter
	var shots []int
	started := time.Now()
	windowReady := make(chan cast.Apply, 1)
	windowTest := make(chan cast.Fields, 1)
	running := make(chan struct{}, 1)
	go func() {
		select {
		case <-running:
		case <-ctx.Done():
			return
		}
		select {
		case apply := <-windowReady:
			stretched := p
			stretched.Fit = "stretched"
			stretched.OnTop = true
			first := apply(ctx, cast.Update{ID: 1, Fields: cast.Fit | cast.Top, Profile: stretched})
			if os.Getenv("AIRLINK_TEST_FULLSCREEN") == "1" {
				stretched.Fullscreen = true
				if apply(ctx, cast.Update{ID: 2, Fields: cast.Full, Profile: stretched}) != cast.Full {
					windowTest <- 0
					return
				}
				time.Sleep(350 * time.Millisecond)
			}
			second := apply(ctx, cast.Update{ID: 3, Fields: cast.WindowFields, Profile: p})
			windowTest <- first&second | second&cast.Full
		case <-ctx.Done():
		}
	}()
	err := server.MirrorLive(ctx, labID, p, func(m cast.Meter) {
		last = m
		if m.Sampled {
			shots = append(shots, m.FPS)
			if len(shots) == 1 {
				running <- struct{}{}
			}
		}
		if len(shots) == 4 {
			cancel()
		}
	}, func(mask cast.Fields, apply cast.Apply) {
		if mask == cast.WindowFields {
			windowReady <- apply
		}
	})
	select {
	case fields := <-windowTest:
		if fields != cast.WindowFields {
			t.Errorf("动态窗口设置回执不完整 %d", fields)
		}
		t.Logf("播放中切换和恢复缩放、置顶、窗口模式，确认位 %d", fields)
		if os.Getenv("AIRLINK_TEST_FULLSCREEN") == "1" && fields == cast.WindowFields {
			t.Log("已验证全屏进入与退出")
		}
	default:
		t.Error("未收到运行中的播放器回执")
	}
	if a, e := os.ReadFile(filepath.Join(root, "source.error")); e == nil && len(shots) < 3 {
		t.Log(string(a))
	}
	t.Logf("scrcpy 合成流 %d × %d，%s，%s，每秒显示 %v，耗时 %v，退出 %v", last.Width, last.Height, last.Codec, last.Decoder, shots, time.Since(started), err)
	t.Logf("实测速率 %.1f Mbps", last.RateMbps)
	if !last.RateKnown || last.RateMbps < 1 || last.ProcessID == 0 {
		t.Fatal("未收到播放进程或传输速率")
	}
	if last.Width != 2560 || last.Height != 1440 || len(shots) < 3 || !last.Playing || last.FPS < 90 {
		t.Fatal("未能稳定接收 1440p 测试画面")
	}
}
