# 从源码构建 AirLink

使用 Windows x64、PowerShell 7.2 及以上、Visual Studio 2022 的 C++ 桌面开发组件和 CMake。在源码根目录执行以下命令。

```powershell
.\tools\build.ps1
.\tools\verify.ps1 -Race
.\tools\package.ps1
```

首次构建需要联网获取依赖，后续会使用工程内的工具和缓存。签名用的密钥仅在本地生成。源码包不包含已编译的手机应用、播放组件、密钥或任何手机数据。

- `tools/go-env.ps1` 配置本工程的 Go 1.27.5。Go 模块版本和摘要分别在 `go.mod`、`go.sum`。
- `tools/build-apk.ps1` 通过 Java 17、Android SDK 36、ZXing、D8 和 apksigner 构建安卓包，并复制到 `internal/session/app`。包名为 `io.airlink.lan`。请妥善备份 `.tools/signing`，签名不同的 APK 无法覆盖安装原版。不要把这个目录放入发布包或提交给代码托管服务。
- `tools/bundle.ps1` 下载并校验官方 scrcpy 发行包及源码，构建 SDL3 和接收端，生成 `internal/kit/payload`。补丁位于 `tools/*.inc` 和 `tools/build-client.ps1`。组件路径与摘要保存在生成的 `files.json`。
- `tools/build.ps1` 生成图标和版本资源，编译 MyGo 桌面端，输出 `dist/AirLink.exe`。仅修改 Go 代码后可用 `.\tools\build.ps1 -ReuseComponents`。本机正在运行正式版时，可追加 `-OutputPath .tools/AirLink-check.exe` 将测试文件写到别处。
- `tools/verify.ps1` 检查 APK 对齐和签名、相机预览方向、媒体静音释放、三种声音位置的 Java 与 Go 加密回环、实时设置的协商和部分确认、界面交互、版本和署名、安装页、加密连接、ADB 服务启停、缓存修复和监控统计。界面截图位于 `.tools/check/screenshots`。追加 `-Race` 可检查并发数据访问。
- `tools/package.ps1` 生成运行包、源码包与 SHA-256 校验文件。脚本只收录允许的文件，并逐项核对归档内容。Windows 程序没有商业代码签名。

## 界面与兼容性验收

- 运行测试后在 `.tools/check/screenshots` 分别检查经典、液态玻璃在日间与夜间模式下的首页、监控页、设置和关于页面。测试包含选中指示器的中间位置、快速改选、快捷键、系统减少动效、减少透明度、取消预览和外观持久化。
- 如需重新生成动效示例，可用工程内 Go 工具链设置 `AIRLINK_MOTION_FRAMES` 到已有空目录，然后运行 `go test -count=1 -run TestSettingsMotionPreview ./internal/desktop`。将这 315 张 PNG 以 30 fps 无声编码为 `docs/AirLink-Settings.mp4`。二维码及配置来自隔离的测试对象。
- 上线前请用实际手机播放允许共享的普通媒体，分别检查三种播放位置、手动调整音量、返回桌面、停止投屏和断线恢复。自动测试可覆盖协议和状态变化，最终扬声器输出取决于手机的音频策略。

## 窗口与扫码验收

- `internal/brand` 集中维护应用名和字体。`tools/icon` 使用首页的 SVG 生成多尺寸 ICO、SDL 窗口 PNG 和播放器用的字体与名称定义。`tools/player.rc` 将图标嵌入播放程序。修改名称、字体、图标后执行完整构建，确保桌面程序和播放器同步更新。验证脚本会比对Windows 版本资源、运行包图标和源图形。
- `internal/desktop/frame.go` 负责主窗口和标题栏。Windows 10 下由 MyGo 透明窗口裁剪边缘，Windows 11 使用系统圆角。检查最小尺寸、放大、还原、键盘焦点、两套主题和组件加载失败状态。
- `internal/desktop/qr.go` 在 go-qrcode 生成的点阵上绘制圆角。测试核对二维码中心采样值和四个模块宽的白边，再用手机版同款 ZXing 解码 72 组缩放旋转样本和 12 张日间与夜间完整界面截图。测试使用临时生成的数据。
- `tools/player-frame.inc` 以画面为基准计算直角投屏窗口的尺寸，左右和底部各预留 1 个物理像素。`tools/player-title.inc` 使用帧尺寸和 scrcpy 的渲染计数绘制顶部数据，`tools/player-events.inc` 处理标题栏交互。验收时检查窄窗、横竖屏切换、暂停后 0 fps、恢复、全屏顶边悬停和窗口还原。

## 原生分辨率验收

- `cast.Native()` 使用成对的零宽高作为跟随共享区域的标记。旧版的设备专属固定档只在读取历史设置时转换，不直接写入当前会话的检测值。
- 直投握手高位声明扩展格式能力及原生请求，原有接收方仍使用 8 字节格式。新手机根据 [Android 屏幕共享尺寸回调](https://developer.android.com/media/grow/media-projection) 更新共享区域，使用 [当前物理显示模式](https://developer.android.com/reference/android/view/Display.Mode) 补充屏幕尺寸。新格式的后 8 字节依次为屏幕宽高与原始共享区域宽高，均为大端无符号 16 位数。缺失屏幕信息时保留未知，禁止根据视频尺寸猜测。
- `CaptureSizeTest` 覆盖竖屏、横屏、折叠屏比例、单应用窗口、编解码器对齐与降级。Java 和 Go 双向回环测试会在同一会话从 1080p 上限切回原生尺寸，另有单独的换机清空、ADB 尺寸解析、迁移及畸形报文测试。
- 实机检查建议先共享全屏，再选择单个应用，比较监控页的手机尺寸、设置页的共享区域与播放器顶部的实际视频尺寸。结束后连接其他尺寸的设备，确认不继承上次的检测结果。

## 实时设置验收

- 用手机版 1.4 以「两端播放」直投，切换「仅电脑播放 → 仅手机播放 → 两端播放」，逐次保存。检查声音位置、手机媒体静音恢复、监控提示与计时连续性。以「仅手机播放」开始新会话时，改回电脑播放应提示重连。
- 同时修改帧率上限和视频编码，检查设置底部按生效时间分组。支持切换的编码器应在同一轮投屏内调整帧率上限。切换 H.264 / H.265 需重连。检查旋转后画面、声音及待重连项，结束重连后确认已保存配置。
- 用手机版 1.2 直投或使用 ADB 启动时，验证画质和声音要重连，调整缩放、置顶和全屏仍可在当前窗口使用。修改选项后取消，设置和窗口状态都应保持原样。
- `tools/live-window.inc` 在 SDL 主线程消费本机管道里的窗口指令。日夜选择保存在桌面偏好 `NightMode` 中。`internal/player/theme.go` 将首帧配色传给播放器，后续切换用本机管道的独立指令更新标题栏。它不参与视频协商。手机通过原来的加密连接交换设置和回执。只有双方都声明支持时才启用手机端实时设置。控制测试使用本机模拟手机，不能替代 Android 硬件编码器和扬声器实测。

## 可选的高帧测试

需要可运行的 FFmpeg，含 lavfi、testsrc2、hevc_metadata 和 HEVC 编码功能。默认通过 libx265 生成素材，指定 nvidia 时通过 hevc_nvenc 生成。测试会短暂打开三个窗口，用本机生成的彩色图案和静音音轨验证传输、播放窗口设置和手机端双向回执，不连接手机。

```powershell
.\tools\verify.ps1 -WithVideo -Decoder nvidia -Ffmpeg 'C:\ffmpeg\bin\ffmpeg.exe'
```

加上 `-WithFullscreen` 可在第一轮视频测试中短暂进入全屏并切回普通窗口。

第一项用测试程序模拟已授权设备，确认 ADB 路径能接收 2560 × 1440 HEVC 视频、统计帧率和传输速率。接下来由手机端同一份 Java 协议代码通过 TLS 连接 Go 接收端，测试 144 fps 输入和 120 fps 横竖屏切换，期间往返切换日夜模式，核对标题栏色彩和视频连续性。结果包含播放器使用的实际显卡、显示帧率、跳帧数和首帧时间。回环测试用于验证电脑端与协议，不能预测每台手机、显示器或局域网的表现。

## 源码索引

| 路径 | 用途 |
| --- | --- |
| `internal/desktop` | MyGo 主窗口、玻璃材质、动效、设置、署名、监控图表与交互测试 |
| `internal/session` | 短期邀请、局域网 HTTP 与 TLS 分流、连接状态及会话取消 |
| `internal/direct`、`internal/player` | 直投媒体协议、本机播放器进程、实际帧率和传输采样 |
| `internal/bridge` | 可选的 ADB 授权、重连和只读镜像 |
| `internal/cast`、`internal/monitor` | 画质偏好、历史曲线、Windows 进程与 GPU 性能计数器 |
| `internal/kit`、`internal/diagnostic` | 组件校验和本机限量日志 |
| `mobile/src/io/airlink/lan` | 扫码、相机方向、共享授权、MediaCodec、内部音频和网络传输 |
