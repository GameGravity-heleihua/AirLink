. "$PSScriptRoot/go-env.ps1"
. "$PSScriptRoot/scrcpy-deps.ps1"
$build=Join-Path $PWD '.tools/client'
New-Item -ItemType Directory -Force -Path $build | Out-Null
function Expand-ClientSource([string]$Source,[string]$Marker,[string[]]$Files){
    if (-not (Test-Path -LiteralPath (Join-Path $build $Marker))){
        tar.exe -xf $Source -C $build @Files
        if($LASTEXITCODE -ne 0){throw "无法展开 $Source"}
    }
}
Expand-ClientSource $llvm 'llvm-mingw-20261215-ucrt-x86_64/bin/x86_64-w64-mingw32-clang.exe' @()
Expand-ClientSource $sdl 'SDL-release-3.4.22/include/SDL3/SDL.h' @('SDL-release-3.4.22/include')
$seven=Get-CheckedArchive '7zr.exe' 'https://www.7-zip.org/a/7zr.exe' '256FECA8E274E5DA655E2A284FABAFD9F554365EB164862089DACD4E8276D282'
if(-not (Test-Path -LiteralPath "$build/ffmpeg-9.1/libavcodec/avcodec.h")){
    & $seven e -y "-o$build" $ffmpeg | Out-Null
    if($LASTEXITCODE -ne 0){throw '无法解压 FFmpeg 头文件'}
    Expand-ClientSource "$build/ffmpeg-9.1.tar" 'ffmpeg-9.1/libavcodec/avcodec.h' @('ffmpeg-9.1/libavcodec','ffmpeg-9.1/libavutil','ffmpeg-9.1/libavformat','ffmpeg-9.1/libswresample')
}
tar.exe -xf $sources -C $build scrcpy-5.1/app
if ($LASTEXITCODE -ne 0){throw '无法解压 scrcpy 源码'}
$compiler=Join-Path $build 'llvm-mingw-20261215-ucrt-x86_64/bin/x86_64-w64-mingw32-clang.exe'
$app=Join-Path $build 'scrcpy-5.1/app'
# 首页、投屏标题和系统任务栏共享同一份多尺寸图标。
Invoke-AirLinkStep 'go' @('run','./tools/icon')
$playerResource=Join-Path $build 'player-res.o'
Invoke-AirLinkStep "$llvmDir/x86_64-w64-mingw32-windres.exe" @('--codepage=65001','-i','tools/player.rc','-O','coff','-o',$playerResource)
$ff=Join-Path $build 'ffmpeg-9.1'
$sdlHeaders=Join-Path $build 'SDL-release-3.4.22/include'
@'
#define HAVE_STRDUP 1
#define HAVE_ASPRINTF 1
#define HAVE_VASPRINTF 1
#define SCRCPY_VERSION "5.1"
#define PREFIX "."
#define PORTABLE 1
#define DEFAULT_LOCAL_PORT_RANGE_FIRST 27183
#define DEFAULT_LOCAL_PORT_RANGE_LAST 27199
#define HAVE_D3D11VA 1
'@ | Set-Content -Encoding ascii -LiteralPath "$app/config.h"
@'
#define AV_HAVE_BIGENDIAN 0
#define AV_HAVE_FAST_UNALIGNED 1
'@ | Set-Content -Encoding ascii -LiteralPath "$ff/libavutil/avconfig.h"
# 这里仅修改开源客户端的硬解尺寸上报。原版会输出补齐到显卡对齐边界的纹理宽高。
$texture="$app/src/interop/interop_d3d11va.c"
$old=Get-Content -Raw -Encoding utf8 -LiteralPath $texture
$insert=@'
    /* AirLink 修改：回报有效视频尺寸，显卡纹理可能有额外的对齐填充。 */
    if (interop->frame_size.width != frame_size.width ||
        interop->frame_size.height != frame_size.height) {
        LOGI("Texture (%s): %" PRIu16 "x%" PRIu16,
             interop->name, frame_size.width, frame_size.height);
    }
    interop->frame_size = frame_size;
'@
$new=$old.Replace('LOGI("Texture (D3D11VA): %" PRIu16 "x%" PRIu16, size.width, size.height);','').Replace('    interop->frame_size = frame_size;', $insert)
$new=$new.Replace('    d3d11va->interop.texture = NULL;', "    d3d11va->interop.texture = NULL;`n    d3d11va->interop.frame_size = (struct sc_size){0};")
if ($new -eq $old -or $new.Contains('LOGI("Texture (D3D11VA): %" PRIu16 "x%" PRIu16, size.width')){throw 'scrcpy 源码版本未匹配'}
$adapter=Get-Content "$PSScriptRoot/adapter.inc" -Raw
$new=$new.Replace('    d3d11va->interop.name = "d3d11va";',('    d3d11va->interop.name = "D3D11VA";' + "`n" + $adapter))
Set-Content -Encoding utf8NoBOM -LiteralPath $texture -Value $new
$server="$app/src/server.c"
$custom=Get-Content -LiteralPath "$PSScriptRoot/renderer.inc" -Raw
$engine=(Get-Content -LiteralPath $server -Raw).Replace("`r`n","`n")
$entry="static int`nrun_server(void *data) {"
if(-not $engine.Contains($entry)){throw '未找到开源播放线程的入口'}
$branch=@'
    const char *port_env = getenv("AIRLINK_RENDER_PORT");
    if (port_env) {
        return airlink_render(data, port_env);
    }
'@
$engine=$engine.Replace($entry,($custom+"`n"+$entry+"`n"+$branch))
Set-Content -Encoding utf8NoBOM -LiteralPath $server -Value $engine
$demux="$app/src/demuxer.c"
$raw=Get-Content -LiteralPath $demux -Raw
$marker='    AVPacket *packet = av_packet_alloc();'
$anchor='            if (must_merge_config_packet) {'
if(-not $raw.Contains($marker) -or -not $raw.Contains($anchor)){throw '接收速率补丁不匹配'}
$raw=$raw.Replace($marker,("    uint64_t airlink_bytes = 0;`n    sc_tick airlink_mark = sc_tick_now();`n"+$marker))
$raw=$raw.Replace($anchor,((Get-Content -LiteralPath "$PSScriptRoot/meter.inc" -Raw)+"`n"+$anchor))
Set-Content -Encoding utf8NoBOM -LiteralPath $demux -Value $raw
# 播放区与标题栏分开计算。只从已有渲染计数器投递每秒一次的实际采样。
$eventsFile="$app/src/events.h"
$fpsFile="$app/src/fps_counter.c"
$events=Get-Content $eventsFile -Raw
$counter=Get-Content $fpsFile -Raw
$eventAnchor='    SC_EVENT_DISCONNECTED_TIMEOUT,'
$rateAnchor='    if (counter->nr_skipped) {'
if(!$events.Contains($eventAnchor) -or !$counter.Contains($rateAnchor)){throw '帧率事件补丁未匹配'}
$events.Replace($eventAnchor,$eventAnchor+"`n    SC_EVENT_AIRLINK_STATS,") | Set-Content -Encoding utf8NoBOM -LiteralPath $eventsFile
$publish=@'
    SDL_Event sample = {0};
    sample.type = SC_EVENT_AIRLINK_STATS;
    sample.user.code = (Sint32)rendered_per_second;
    SDL_PushEvent(&sample);
'@
('#include "events.h"'+"`n"+$counter.Replace($rateAnchor,$publish+"`n"+$rateAnchor)) | Set-Content -Encoding utf8NoBOM -LiteralPath $fpsFile
$screenFile="$app/src/screen.c"
$screenSource=(Get-Content -LiteralPath $screenFile -Raw).Replace("`r`n","`n")
$getSize=@'
static struct sc_size
sc_screen_get_window_size(struct sc_screen *screen) {
    return sc_sdl_get_window_size_in_pixels(screen->window);
}
'@
$setSize='sc_screen_set_window_size(struct sc_screen *screen, struct sc_size size) {'
$position="                         &screen->rect);"
$initialize="    // The window has been created with a size in logical units"
$border='    if (params->window_borderless) {'
$present='    sc_sdl_render_present(renderer);'
$iconLoad='sc_icon_load(SC_ICON_FILENAME_SCRCPY)'
$dispose='sc_screen_destroy(struct sc_screen *screen) {'
$screenEvent="bool`nsc_screen_handle_event(struct sc_screen *screen, const SDL_Event *event) {"
$getSize=$getSize.Replace("`r`n","`n")
foreach($pattern in @($getSize,$setSize,$position,$initialize,$border,$present,$dispose,$screenEvent,$iconLoad)) {
    if([regex]::Matches($screenSource,[regex]::Escape($pattern)).Count -ne 1) {throw "播放窗口补丁未匹配 $pattern"}
}
$placeVideo=@'
    if (airlink.active && !airlink.fullscreen) {
        screen->rect.x += airlink.edge;
        screen->rect.y += airlink.title;
    }
'@
$frame=(Get-Content -LiteralPath "$PSScriptRoot/player-frame.inc" -Raw).Replace('/* AIRLINK_TITLE */',(Get-Content -LiteralPath "$PSScriptRoot/player-title.inc" -Raw))
$frameEvent=Get-Content -LiteralPath "$PSScriptRoot/player-events.inc" -Raw
$screenSource=$screenSource.Replace($getSize,$frame).Replace($iconLoad,'sc_icon_load("AirLink.png")')
$screenSource=$screenSource.Replace($border,'    if (params->video || params->window_borderless) {')
$screenSource=$screenSource.Replace($initialize,"    airlink_start_frame(screen);`n"+$initialize)
$screenSource=$screenSource.Replace($setSize,$setSize+"`n    airlink_outer_size(screen, &size);")
$screenSource=$screenSource.Replace($position,$position+"`n"+$placeVideo)
$screenSource=$screenSource.Replace($present,"    airlink_draw_frame(screen);`n"+$present)
$screenSource=$screenSource.Replace($dispose,$dispose+"`n    airlink_destroy_bar();")
$screenSource=$screenSource.Replace($screenEvent,$frameEvent+"`n"+$screenEvent+"`n    if (airlink_bar_event(screen, event)) return true;")
Set-Content -Encoding utf8NoBOM -LiteralPath $screenFile -Value $screenSource
$mainFile="$app/src/scrcpy.c"
$eventSource=(Get-Content $mainFile -Raw).Replace("`r`n","`n")
$eventEntry="static enum scrcpy_exit_code`nevent_loop(struct scrcpy *s, bool has_screen) {`n    SDL_Event event;`n    while (SDL_WaitEvent(&event)) {"
if(-not $eventSource.Contains($eventEntry)){throw '播放器事件循环与实时设置补丁不匹配'}
$patchedEntry=$eventEntry.Replace('    while (SDL_WaitEvent(&event)) {',"    HANDLE pipe = has_screen ? airlink_window_pipe() : NULL;`n    while (airlink_window_wait(&s->screen, &pipe, &event)) {")
$eventSource.Replace($eventEntry,((Get-Content "$PSScriptRoot/live-window.inc" -Raw)+"`n"+$patchedEntry)) | Set-Content -LiteralPath $mainFile -Encoding utf8NoBOM
$meson=Get-Content -Raw "$app/meson.build"
$inputs=[regex]::Matches($meson.Split('feature_test_macros')[0],"'(src/[^']+\.c)'") | ForEach-Object {$_.Groups[1].Value}
$inputs+=@('src/util/command.c','src/sys/win/file.c','src/sys/win/process.c','src/interop/interop_d3d11va.c')
if ($inputs.Count -lt 60){throw '编译单元列表异常'}
$original=Join-Path $PWD '.tools/scrcpy-unpack/scrcpy-win64-v5.1'
$libs=@('avformat-63.dll','avcodec-63.dll','avutil-61.dll','swresample-7.dll','SDL3.dll') | ForEach-Object {Join-Path $original $_}
Push-Location -LiteralPath $app
try{
    $flags=@('-std=c11','-O2','-DNDEBUG','-D_GNU_SOURCE','-D_POSIX_C_SOURCE=200809L','-D_XOPEN_SOURCE=700','-D_WIN32_WINNT=0x0600','-DWINVER=0x0600','-I.','-Isrc',"-I$ff","-I$sdlHeaders","-I$build",'-Wno-deprecated-declarations','-Wno-c23-extensions')
    & $compiler @flags @inputs $playerResource @libs '-lcomctl32' '-lgdi32' '-ldwmapi' '-luser32' '-lws2_32' '-lshell32' '-ladvapi32' '-lole32' '-luuid' '-static' '-s' '-o' "$build/scrcpy.exe"
    if ($LASTEXITCODE -ne 0) {throw '开源接收端编译失败'}
}finally{Pop-Location}
