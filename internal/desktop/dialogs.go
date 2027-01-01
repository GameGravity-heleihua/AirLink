package desktop

import (
	"airlink/internal/brand"
	"airlink/internal/diagnostic"
	"airlink/internal/lan"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"strings"
)

func panelStart(panel ui.Element, text string) {
	panel.Label(text).Style(s.Width(612), s.Gap(12), s.FontSize(15), s.Padding(24), s.Radius(panelRadius), s.Background(dialogPanel), s.Font(brand.TextFont), s.TextColor(ink))
	label(text, 23, ink, s.Bold)
}

func (d *Desktop) dialogs() {
	ui.Dialog(d.logs, func(panel ui.Element) {
		d.dialogSurface(panel)
		panelStart(panel, "连接日志")
		caption("显示最近 60 条，本机保留 180 条。日志不含设备地址、扫码口令或投屏内容。")
		ui.ScrollView().FollowEnd().Style(s.Height(266), s.Padding(12, 14), s.Background(quiet), s.Radius(cardRadius), s.Overflow(s.Clip)).Children(func() {
			ui.Text(d.recent).Style(s.TextColor(body), s.FontSize(15), s.LineHeight(1.85))
		})
		caption("打开手机直投后，可依次查看扫码结果、编码尺寸与首帧时间。")
		ui.Row().Style(s.Gap(12), s.Justify(s.End)).Children(func() {
			if path := diagnostic.Path(); path != "" {
				action("定位日志文件", nil, flat, func() { mygo.Shell.ShowItemInFolder(path) })
			} else {
				caption("当前仅可查看内存记录")
			}
			action("关闭日志", nil, accentBtn, func() { d.logs.Set(false) })
		})
	})
	ui.Dialog(d.info, func(panel ui.Element) {
		d.dialogSurface(panel)
		panelStart(panel, "使用帮助")
		label("手机直投 · 无需调试", 17, ink, s.Semibold)
		caption("手机和电脑接入同一局域网。首次使用请用系统相机扫描电脑上的二维码，下载安装 AirLink。随后打开 AirLink 扫码，按提示确认共享范围。")
		caption("音频权限可选，部分应用会限制声音或画面。点「结束投屏」即可停止。")
		label("备用方式 · ADB 免安装", 17, ink, s.Semibold)
		caption("在「设置 → 连接方式」选择 ADB，点「首次授权」。\n在手机「无线调试」中选择「使用二维码配对设备」，以后可用系统相机扫码。\nADB 权限较广，仅授权可信电脑，可在手机上撤销。")
		label("连接问题", 17, ink, s.Semibold)
		caption("检查左下角网卡、网络隔离和专用网络权限，再查看「连接日志」。")
		caption("原生档自动检测共享区域，编码器可能对齐尺寸。画面静止时帧率会降低。")
		action("知道了", nil, accentBtn, func() { d.info.Set(false) })
	})
	ui.Dialog(d.adapters, func(panel ui.Element) {
		d.dialogSurface(panel)
		panelStart(panel, "选择局域网")
		caption("优先选择连接路由器的以太网。更换网卡后请扫描新码。")
		list := lan.Available()
		if len(list) == 0 {
			caption("未找到私有 IPv4 地址。")
		}
		for _, n := range list {
			ui.ButtonBase().Label(n.Name).Style(flat, s.Background(quiet), s.Radius(inputRadius), s.Padding(13, 14), s.Justify(s.Start)).OnClick(func() {
				if d.data.Peek().Busy() {
					return
				}
				d.adapters.Set(false)
				d.attach(n)
			}).Children(func() {
				icon(networkIcon, 18)
				ui.Text(n.Name).Style(s.Grow(1), s.SingleLine(true))
				label(n.Local().String(), 15, body, s.Regular)
				if d.data.Peek().Network.Address == n.Address {
					icon(tick, 15)
				}
			})
		}
		action("关闭", nil, flat, func() { d.adapters.Set(false) })
	})
	ui.Dialog(d.manual, func(panel ui.Element) {
		d.dialogSurface(panel)
		panelStart(panel, "手动连接")
		addr := ui.NewSignal("")
		code := ui.NewSignal("")
		message := ui.NewSignal("")
		caption("适用于局域网禁止自动发现时。只输入手机当前显示的地址。")
		label("手机 IP 和端口", 16, ink, s.Medium)
		ui.TextInput(addr).Placeholder("例如 192.168.1.26:37251").Label("手机地址").Style(s.Height(44), s.Width(s.Fill), s.Radius(inputRadius), s.Padding(0, 15))
		label("配对码（已授权可留空）", 16, ink, s.Medium)
		ui.TextInput(code).Password(true).Placeholder("6 位数字").Label("配对码").Style(s.Height(44), s.Width(s.Fill), s.Radius(inputRadius), s.Padding(0, 15))
		caption("首次请填「使用配对码配对设备」弹窗中的地址和配对码。已授权后用无线调试主页的连接地址。两个端口通常不同。")
		ui.Text(message).Style(s.TextColor(brick), s.FontSize(15))
		ui.Row().Style(s.Gap(10), s.Justify(s.End)).Children(func() {
			action("取消", nil, flat, func() { d.manual.Set(false) })
			action("连接手机", arrow, accentBtn, func() {
				if err := d.hub.Manual(addr.Peek(), strings.TrimSpace(code.Peek())); err != nil {
					message.Set(err.Error())
					return
				}
				code.Set("")
				d.manual.Set(false)
				d.Update()
			})
		})
	})
	d.settingsPanel()
}
