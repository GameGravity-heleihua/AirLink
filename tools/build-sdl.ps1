# 重新编译与上游 scrcpy 对应版本的 SDL。仅给当前播放器选择 DXGI 适配器。
$ErrorActionPreference='Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$downloads=Join-Path $PWD '.tools/downloads'
. "$PSScriptRoot/archive.ps1"
$src=Get-CheckedArchive 'sdl-3.4.22.tar.gz' 'https://github.com/libsdl-org/SDL/archive/refs/tags/release-3.4.22.tar.gz' '57f2e10625fcc9190e3393d1c28dc9162e86c72414c50fff679d3e3c3519c349'
$patch=Join-Path $PSScriptRoot 'nvidia.inc'
$id=(Get-FileHash $patch).Hash.Substring(0,12)
$base=Join-Path $PWD ".tools/sdl-$id"
$out=Join-Path $base 'out'
$source=Join-Path $base 'SDL-release-3.4.22'
New-Item -ItemType Directory -Force -Path $base,'./.tools/client' |Out-Null
if (-not (Test-Path -LiteralPath "$out/SDL3.dll")){
    tar.exe -xf $src -C $base
    if ($LASTEXITCODE){throw 'SDL 解压失败'}
    $path=Join-Path $source 'src/render/direct3d11/SDL_render_d3d11.c'
    $old=Get-Content -LiteralPath $path -Raw
    $tag='        result = IDXGIFactory2_EnumAdapters(data->dxgiFactory, 0, &dxgiAdapter);'
    if (-not $old.Contains($tag)){throw 'SDL 版本与适配器补丁不匹配'}
    $old.Replace($tag,(Get-Content $patch -Raw)) | Set-Content -LiteralPath $path -Encoding utf8NoBOM
    $vs=Get-ChildItem -Path 'C:\Program Files\Microsoft Visual Studio\2022\*\Common7\IDE\CommonExtensions\Microsoft\CMake' -Directory|Select-Object -First 1
    if ($vs){
        $cmake="$($vs.FullName)\CMake\bin\cmake.exe"
    }else{$cmake='cmake.exe'}
    & $cmake -S $source -B $out -G "Visual Studio 17 2022" -A x64 -DSDL_SHARED=ON -DSDL_STATIC=OFF -DSDL_TEST_LIBRARY=OFF -DSDL_TESTS=OFF -DSDL_EXAMPLES=OFF -DSDL_INSTALL=OFF -DCMAKE_MSVC_RUNTIME_LIBRARY=MultiThreaded -DSDL_LIBC=ON -DCMAKE_DISABLE_PRECOMPILE_HEADERS=ON
    if ($LASTEXITCODE){throw '请安装 Visual Studio 2022 的 C++ 桌面开发和 CMake 工具'}
    & $cmake --build $out --target SDL3-shared --config Release --parallel 8 -- '/p:UseStructuredOutput=false' '/p:CL_MPCount=6' '/v:minimal'
    if ($LASTEXITCODE){throw 'SDL 编译失败'}
    Copy-Item -LiteralPath "$out/Release/SDL3.dll" -Destination "$out/SDL3.dll" -Force
}
Copy-Item -LiteralPath "$out/SDL3.dll" -Destination '.tools/client/SDL3.dll' -Force
