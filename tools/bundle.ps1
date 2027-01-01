# 在项目内生成离线运行包，原始归档和输出文件都要验证。
$ErrorActionPreference='Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$downloads=Join-Path $PWD '.tools/downloads'
$target=Join-Path $PWD 'internal/kit/payload'
New-Item -ItemType Directory -Path $downloads,$target,'.tools/scrcpy-unpack' -Force | Out-Null

. "$PSScriptRoot/archive.ps1"

$scrcpy=Get-CheckedArchive 'scrcpy-win64-v5.1.zip' 'https://github.com/Genymobile/scrcpy/releases/download/v5.1/scrcpy-win64-v5.1.zip' 'c605b06a5875f54dcceecc499dcee0eca0e3102ecfacf738660c12dbcbdc78d4'
tar.exe -xf $scrcpy -C .tools/scrcpy-unpack
if($LASTEXITCODE -ne 0){throw 'scrcpy 解压失败'}
& "$PSScriptRoot/build-sdl.ps1"
& "$PSScriptRoot/build-client.ps1"
# 只打包白名单内的官方依赖和当前构建的客户端。
$bins=foreach($part in 'adb.exe','AdbWinApi.dll','AdbWinUsbApi.dll','avcodec-63.dll','avformat-63.dll','avutil-61.dll','disconnected.png','libusb-1.0.dll','LICENSE.txt','scrcpy-server','swresample-7.dll'){
    Get-Item -LiteralPath ".tools/scrcpy-unpack/scrcpy-win64-v5.1/$part"
}
$bins+=Get-Item -LiteralPath '.tools/client/scrcpy.exe','.tools/client/SDL3.dll','.tools/client/AirLink.png'
$hashes=[ordered]@{}
$stream=[IO.File]::Create((Join-Path $target 'runtime.zip'))
$zip=[IO.Compression.ZipArchive]::new($stream,[IO.Compression.ZipArchiveMode]::Create)
try{
    foreach($file in ($bins | Sort-Object Name)){
        $hashes[$file.Name]=(Get-FileHash -LiteralPath $file.FullName).Hash.ToLowerInvariant()
        $entry=$zip.CreateEntry($file.Name,[IO.Compression.CompressionLevel]::Optimal)
        $entry.LastWriteTime=[DateTimeOffset]::new(2026,12,11,0,0,0,[TimeSpan]::Zero)
        $source=[IO.File]::OpenRead($file.FullName)
        $dest=$entry.Open()
        try{$source.CopyTo($dest)}finally{$dest.Dispose();$source.Dispose()}
    }
}finally{
    $zip.Dispose()
    $stream.Dispose()
}
$hashes | ConvertTo-Json | Set-Content -Encoding utf8NoBOM -LiteralPath (Join-Path $target 'files.json')
Write-Output "已校验并打包 $($bins.Count) 个组件"
