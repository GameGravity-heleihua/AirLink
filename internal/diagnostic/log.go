// Package diagnostic 记录本机连接阶段。仅允许固定事件和性能统计等数字元数据。
package diagnostic

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var labels = map[string]string{
	"APP-DISCONNECTED": "画面连接已断开，已更换扫码邀请",
	"PIPELINE":         "屏幕 %d Hz · 编码 %d · 接收 %d · 显示 %d fps · 跳帧 %d",
	"MOTION":           "自检绘制 %d · 编码 %d · 接收 %d · 显示 %d fps",
	"APP-HELLO":        "直投扫码成功，已建立加密连接",
	"APP-DENIED":       "直投邀请已失效或已有手机连接",
	"APP-READY":        "已发送画质设置，等待手机确认共享",
	"APP-STOP":         "手机已停止或取消本次共享",
	"APP-ERROR":        "手机端报告投屏错误 · 编号 %d",
	"APP-FORMAT":       "手机编码尺寸 %d × %d · 目标 %d fps",
	"DISPLAY":          "手机屏幕 %d × %d · 共享区域 %d × %d",
	"APP-RESIZE":       "共享区域变为 %d × %d",
	"APP-AUDIO":        "已启用手机内部声音",
	"APP-PC-AUDIO":     "已开启仅电脑播放，手机媒体已静音",
	"LIVE-READY":       "手机支持实时设置，本次可调整 %d 项",
	"LIVE-APPLY":       "本次投屏已确认 %d 项设置，另有 %d 项未确认",
	"APP-LOCAL-AUDIO":  "手机媒体音量已手动调整",
	"APP-MUTE":         "未开启手机内部声音，继续接收画面",
	"APP-STATS":        "%d × %d · %d fps · 跳帧 %d",
	"APP-INSTALL":      "手机已请求下载 AirLink 安装包",
	"START":            "AirLink 已启动，等待建立局域网入口",
	"READY":            "局域网页面已就绪，等待扫码",
	"NO-NET":           "无可用网卡或无法启动局域网页面",
	"PAGE":             "已向局域网浏览器发送扫码页",
	"BAD-ORIGIN":       "手机请求未通过来源校验",
	"EXPIRED":          "二维码已更换、过期或已被占用",
	"JOIN":             "手机扫码成功，已绑定本次连接",
	"POLL":             "扫码页在线，正在查询投屏状态",
	"VIDEO":            "播放器已解码首帧",
	"FAST":             "已选择 ADB 免安装连接",
	"SEARCH":           "正在查找已授权手机",
	"GRANT":            "等待手机扫码完成系统授权",
	"PAIR":             "发现本次授权请求",
	"GRANTED":          "已通过系统授权，正在启动镜像",
	"ADB-ERROR":        "手机调试服务未连接",
	"MIRROR":           "ADB 画面窗口已就绪",
	"CANCEL":           "电脑已取消当前会话",
	"STOP":             "手机已取消当前会话",
	"END":              "投屏正常结束",
	"FAIL":             "连接已结束，未能继续投屏",
	"CLOSE":            "AirLink 已关闭",
}

const limit = 180

var journal struct {
	sync.Mutex
	path           string
	lines, display []string
	last           map[string]time.Time
	active         bool
	saved          bool
}

// Start 仅加载本机滚动记录。界面仅展示本次启动后的日志，不会展示外部文件内容。
func Start(dir string) {
	journal.Lock()
	defer journal.Unlock()
	journal.lines = nil
	journal.display = nil
	journal.active = dir != ""
	journal.path = ""
	journal.last = map[string]time.Time{}
	journal.saved = false
	if dir == "" {
		return
	}
	journal.path = filepath.Join(dir, "connection-log.txt")
	if f, err := os.Stat(journal.path); err == nil && f.Mode().IsRegular() && f.Size() < 65536 {
		if data, err := os.ReadFile(journal.path); err == nil {
			journal.saved = true
			prev := strings.Split(strings.TrimSpace(string(data)), "\n")
			for _, line := range prev[max(0, len(prev)-limit):] {
				if line != "" && len(line) < 300 {
					journal.lines = append(journal.lines, strings.TrimRight(line, "\r"))
				}
			}
		}
	}
}

func Path() string {
	journal.Lock()
	defer journal.Unlock()
	if !journal.saved {
		return ""
	}
	return journal.path
}

func Tail(n int) string {
	journal.Lock()
	defer journal.Unlock()
	lines := journal.display
	return strings.Join(lines[len(lines)-min(max(n, 0), len(lines)):], "\n")
}

func Event(code string, args ...int) { Occasionally(code, 0, args...) }

// Occasionally 为轮询和网络发现消息限频。设备地址、凭据和原始数据不进入此接口。
func Occasionally(code string, period time.Duration, args ...int) {
	format, ok := labels[code]
	if !ok || strings.Count(format, "%") != len(args) {
		return
	}
	journal.Lock()
	defer journal.Unlock()
	if !journal.active {
		return
	}
	now := time.Now()
	if code == "JOIN" || code == "APP-HELLO" {
		clear(journal.last)
	}
	if period > 0 && now.Sub(journal.last[code]) < period {
		return
	}
	journal.last[code] = now
	values := make([]any, len(args))
	for i, n := range args {
		values[i] = min(max(n, 0), 99999999)
	}
	msg := fmt.Sprintf(format, values...)
	appendLine := func(lines []string, line string) []string {
		if len(lines) >= limit {
			lines = lines[len(lines)-limit+1:]
		}
		return append(lines, line)
	}
	journal.display = appendLine(journal.display, now.Format("15:04:05")+"    "+msg)
	journal.lines = appendLine(journal.lines, now.Format("2006-01-02 15:04:05.000")+"  "+code+"  "+msg)
	data := []byte(strings.Join(journal.lines, "\r\n") + "\r\n")
	journal.saved = os.WriteFile(journal.path, data, 0600) == nil
}
