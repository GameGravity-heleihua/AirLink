# AirLink 第三方组件

本项目使用下列第三方组件。各组件的著作权、许可文本和适用条款归原作者或相应项目所有，随包的许可文本见 [licenses](licenses)。下列版本对应本次构建。

| 组件 | 用途与来源 |
| --- | --- |
| [MyGo v1.0.0-beta.20](https://github.com/egoist/mygo/tree/v1.0.0-beta.20) | Windows 原生界面、窗口内手势与滑动转场、[Liquid Glass 插件](https://github.com/egoist/mygo/tree/v1.0.0-beta.20/plugins/glass)，MIT |
| [scrcpy v5.1](https://github.com/Genymobile/scrcpy/tree/v5.1) | 基于开源客户端改造播放器，采用原版 Android 服务端，Apache 2.0 |
| [scrcpy Windows 发行包](https://github.com/Genymobile/scrcpy/releases/tag/v5.1) | 附带的 adb.exe、Windows ADB 库、Android 服务端、资源和媒体动态库。ADB 的项目源代码见 [Android Open Source Project](https://android.googlesource.com/platform/packages/modules/adb/) |
| [SDL 3.4.22](https://github.com/libsdl-org/SDL/tree/release-3.4.22) | 窗口和渲染，zlib 许可。使用修改后编译的 SDL3.dll |
| [FFmpeg 9.1 源码](https://ffmpeg.org/releases/ffmpeg-9.1.tar.xz) | 动态链接官方 scrcpy 发行包中的 avcodec、avutil、avformat、swresample，相关许可和说明见 licenses/FFmpeg-* |
| [libusb 1.0.30](https://github.com/libusb/libusb/tree/v1.0.30) | scrcpy 发行包附带的未修改动态库，LGPL 2.1 或更新版本 |
| [ZXing Core 3.5.3](https://github.com/zxing/zxing/tree/zxing-3.5.3) | 安卓本地二维码识别，Apache 2.0 |
| [go-qrcode](https://github.com/skip2/go-qrcode/tree/da1b6568686e) | 电脑端生成二维码，MIT |
| [Go](https://go.dev/)、[x/sys](https://pkg.go.dev/golang.org/x/sys)、[x/text](https://pkg.go.dev/golang.org/x/text)、[purego](https://github.com/ebitengine/purego)、[typesetting](https://github.com/go-text/typesetting) | 编译运行时、系统调用、文本与原生接口，具体版本见源码中的 go.mod |

## 修改记录与重建

AirLink 修改了 scrcpy 的 Windows 播放端，增加本机回环媒体输入、有效画面尺寸与显卡信息上报，音视频负载统计，以及缩放、置顶、全屏的本机设置管道与回执（`tools/live-window.inc`）。播放窗口使用 AirLink 自制图标、直角窄边框和自绘标题栏，并同步显示实际画面尺寸和渲染帧率（`tools/player-frame.inc`、`tools/player-title.inc`、`tools/player-events.inc`）。修改后的 SDL3 在启用 NVIDIA 偏好时按 DXGI 厂商选择适配器。补丁和命令位于源码包的 `tools/build-client.ps1`、`tools/build-sdl.ps1` 和 `tools/*.inc`。未经修改的组件和原作保留其原有标识，AirLink 与上游项目独立。

FFmpeg 和 libusb 动态库来自 [scrcpy 的 Windows 发行包](https://github.com/Genymobile/scrcpy/releases/tag/v5.1)。对应上游构建脚本见 [FFmpeg](https://github.com/Genymobile/scrcpy/blob/v5.1/app/deps/ffmpeg.sh) 与 [libusb](https://github.com/Genymobile/scrcpy/blob/v5.1/app/deps/libusb.sh)。需要替换动态库时可在源码工程的 `.tools/scrcpy-unpack/scrcpy-win64-v5.1` 准备兼容的库，在 `tools/bundle.ps1` 的白名单收集前替换对应文件，重新生成清单和嵌入包，然后运行 `tools/build.ps1 -ReuseComponents`。完整构建步骤见 [构建与验证](docs/build.md)。
