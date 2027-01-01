#Requires -Version 7.2
[CmdletBinding()]
param(
    [switch]$ReuseComponents,
    [string]$OutputPath = 'dist/AirLink.exe'
)
. "$PSScriptRoot/go-env.ps1"
$target = [IO.Path]::GetFullPath($OutputPath,$PWD.Path)
if ([IO.Path]::GetExtension($target) -ne '.exe') { throw '输出文件应为 .exe' }
if (Get-Process -Name AirLink -ErrorAction SilentlyContinue | Where-Object { $_.Path -eq $target }) {
    throw '请先关闭正在运行的 AirLink，或使用 -OutputPath 指定其他文件'
}
if (-not $ReuseComponents) {
    & "$PSScriptRoot/build-apk.ps1"
    & "$PSScriptRoot/bundle.ps1"
}
foreach ($path in 'internal/kit/payload/files.json','internal/kit/payload/runtime.zip','internal/session/app/AirLink.apk','dist/AirLink.apk',"$llvmDir/x86_64-w64-mingw32-windres.exe") {
    if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { throw "缺少 $path，请先完整构建一次" }
}
if ((Get-FileHash 'dist/AirLink.apk').Hash -ne (Get-FileHash 'internal/session/app/AirLink.apk').Hash) {
    throw '内嵌安装包和输出目录里的安装包不同'
}
Invoke-AirLinkStep 'go' @('mod','download')
Invoke-AirLinkStep 'go' @('mod','verify')
Invoke-AirLinkStep 'go' @('run','./tools/icon')
Invoke-AirLinkStep "$llvmDir/x86_64-w64-mingw32-windres.exe" @('--codepage=65001','-i','tools/airlink.rc','-O','coff','-o','resource_windows_amd64.syso')
$env:AIRLINK_CHECK_KIT='1'
Invoke-AirLinkStep 'go' @('test','-count=1','./internal/kit','./internal/session')
Invoke-AirLinkStep 'go' @('build','-buildvcs=false','-trimpath','-ldflags=-s -w -H=windowsgui','-o',$target,'.')
Write-Host "已生成 $target"
Get-FileHash -Algorithm SHA256 -LiteralPath $target,'dist/AirLink.apk' | Format-List Path,Hash
