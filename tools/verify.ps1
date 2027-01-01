#Requires -Version 7.2
[CmdletBinding()]
param(
    [switch]$Race,
    [switch]$WithVideo,
    [switch]$WithFullscreen,
    [string]$Ffmpeg = 'ffmpeg.exe',
    [ValidateSet('auto','nvidia','d3d11va','disabled')][string]$Decoder = 'auto'
)
. "$PSScriptRoot/go-env.ps1"
. "$PSScriptRoot/android-deps.ps1"
$work = Join-Path $PWD '.tools/check'
$classes = Join-Path $work 'classes'
$frames = Join-Path $work 'screenshots'
$payload = Join-Path $PWD 'internal/kit/payload'
$apk = Join-Path $PWD 'dist/AirLink.apk'
if (-not (Test-Path "$payload/runtime.zip") -or -not (Test-Path $apk)) { throw '请先运行 tools/build.ps1' }
if ((Get-FileHash $apk).Hash -ne (Get-FileHash 'internal/session/app/AirLink.apk').Hash) { throw '安装包不一致' }
Invoke-AirLinkStep "$jdk/java.exe" @('-jar',"$bt/lib/apksigner.jar",'verify','--verbose',$apk)
Invoke-AirLinkStep "$bt/zipalign.exe" @('-c','-P','16','4',$apk)
New-Item -ItemType Directory -Force -Path $classes,$frames | Out-Null
Invoke-AirLinkStep "$jdk/javac.exe" @('-encoding','UTF-8','-classpath',$zxing,'-d',$classes,
    'mobile/src/io/airlink/lan/CaptureSize.java','mobile/test/io/airlink/lan/CaptureSizeTest.java',
    'mobile/test/io/airlink/lan/RoundedQrTest.java',
    'mobile/src/io/airlink/lan/PreviewFit.java','mobile/test/io/airlink/lan/PreviewTest.java',
    'mobile/src/io/airlink/lan/MediaSilence.java','mobile/test/io/airlink/lan/MediaSilenceTest.java',
    'mobile/src/io/airlink/lan/PlaybackRoute.java','mobile/test/io/airlink/lan/LiveSettingsTest.java',
    'mobile/test/io/airlink/lan/AudioLoopback.java',
    'mobile/src/io/airlink/lan/Wire.java','mobile/test/io/airlink/lan/Loopback.java')
Invoke-AirLinkStep "$jdk/java.exe" @('-cp',$classes,'io.airlink.lan.PreviewTest')
Invoke-AirLinkStep "$jdk/java.exe" @('-cp',$classes,'io.airlink.lan.CaptureSizeTest')
Invoke-AirLinkStep "$jdk/java.exe" @('-cp',$classes,'io.airlink.lan.MediaSilenceTest')
Invoke-AirLinkStep "$jdk/java.exe" @('-cp',$classes,'io.airlink.lan.LiveSettingsTest')
$env:AIRLINK_JAVA="$jdk/java.exe"
$env:AIRLINK_CLASSES=$classes
# 还原运行时，用与桌面端一致的组件测 ADB 启停和本机解码。只对打包文件中的条目做操作。
$parts = Get-Content -Raw -LiteralPath "$payload/files.json" | ConvertFrom-Json -AsHashtable
$bin = Join-Path $work ('bin-' + (Get-FileHash "$payload/files.json").Hash.Substring(0,16))
New-Item -ItemType Directory -Force -Path $bin | Out-Null
$archive = [IO.Compression.ZipFile]::OpenRead("$payload/runtime.zip")
try {
    foreach ($entry in $archive.Entries) {
        if ($entry.FullName -notmatch '^[A-Za-z0-9._-]+$' -or -not $parts.Contains($entry.FullName)) { throw '运行时清单有误' }
        $path = Join-Path $bin $entry.FullName
        [IO.Compression.ZipFileExtensions]::ExtractToFile($entry,$path,$true)
        if ((Get-FileHash $path).Hash -ne $parts[$entry.FullName]) { throw "组件校验失败 $($entry.FullName)" }
        $parts.Remove($entry.FullName)
    }
    if ($parts.Count) { throw '运行时有缺失' }
} finally { $archive.Dispose() }
$env:AIRLINK_CHECK_KIT='1'
$env:AIRLINK_SCREENSHOTS=$frames
$env:AIRLINK_QR_SAMPLES=$frames
$env:AIRLINK_TEST_ADB=$bin
$env:AIRLINK_TEST_WINDOW='0'
$env:AIRLINK_TEST_ROTATE='0'
$env:AIRLINK_TEST_SILENT='0'
$env:AIRLINK_LOOPBACK_CHILD=$null
Invoke-AirLinkStep 'go' @('vet','./...')
Invoke-AirLinkStep 'go' @('test','-count=1','./...')
Invoke-AirLinkStep "$jdk/java.exe" @('-Djava.awt.headless=true','-Dfile.encoding=UTF-8','-cp',"$classes;$zxing",'io.airlink.lan.RoundedQrTest',$frames)
if ($Race) {
    $env:CGO_ENABLED='1'
    $env:CC="$llvmDir/x86_64-w64-mingw32-clang.exe"
    try {
        Invoke-AirLinkStep 'go' @('test','-race','-count=1','./internal/...')
    } finally { $env:CGO_ENABLED='0' }
}
Write-Host "已验证组件、手机扫码预览、桌面交互和会话。测试界面保存在 $frames"
if (-not $WithVideo) { return }

# 下述可选测试仅播放本机生成的无声图案，窗口结束后会自动关闭。
function New-AirLinkVideo([string]$Name,[string]$Size,[int]$Fps,[int]$Count,[int]$Interval,[int]$Mbps) {
    $file=Join-Path $work "$Name.hevc"
    if (Test-Path -LiteralPath $file -PathType Leaf) { return }
    $tmp = "$file.partial"
    $params=@('-loglevel','error','-hide_banner','-f','lavfi','-i',"testsrc2=size=$($Size):rate=$Fps",'-frames:v',"$Count",'-an','-pix_fmt','yuv420p')
    if ($Decoder -eq 'nvidia') {
        $params+=@('-c:v','hevc_nvenc','-tune','ull','-preset','p3','-rc','cbr')
    } else {
        $params+=@('-c:v','libx265','-preset','ultrafast','-x265-params','scenecut=0:log-level=error')
    }
    $params+=@('-b:v',"$($Mbps)M",'-maxrate',"$($Mbps)M",'-bufsize','2M','-g',"$Interval",'-bf','0','-bsf:v','hevc_metadata=aud=insert','-f','hevc','-y',$tmp)
    Invoke-AirLinkStep $Ffmpeg $params
    [IO.File]::Move($tmp,$file)
}
New-AirLinkVideo '144' '2560x1440' 144 720 72 48
New-AirLinkVideo '1200x2670' '1200x2670' 120 360 60 32
New-AirLinkVideo '2670x1200' '2670x1200' 120 360 60 32
$env:AIRLINK_DIRECT_BIN=$bin
$env:AIRLINK_LAB_HEVC="$work/144.hevc"
$env:AIRLINK_TEST_DECODER=$Decoder
$env:AIRLINK_TEST_WINDOW='1'
$env:AIRLINK_TEST_FULLSCREEN=if ($WithFullscreen) {'1'} else {'0'}
Invoke-AirLinkStep 'go' @('test','-count=1','-v','-run','^TestScrcpyWindowWithSyntheticPhone$','./internal/bridge')
foreach ($rotate in '0','1') {
    $env:AIRLINK_TEST_ROTATE=$rotate
    Invoke-AirLinkStep 'go' @('test','-count=1','-v','-run','^TestAPKStreamWithJavaAndRenderer$','./internal/direct')
}
