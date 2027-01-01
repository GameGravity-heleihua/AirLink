# 仅对本次 PowerShell 进程配置工具链，不修改系统设置。
#Requires -Version 7.2
$ErrorActionPreference='Stop'
if (-not $IsWindows -or [Runtime.InteropServices.RuntimeInformation]::OSArchitecture -ne 'X64') {
    throw '桌面程序需要 Windows x64 构建环境'
}
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$downloads = Join-Path $PWD '.tools/downloads'
New-Item -ItemType Directory -Force -Path $downloads,'.tools/cache','.tools/gopath','dist' | Out-Null
. "$PSScriptRoot/archive.ps1"
$goZip = Get-CheckedArchive 'go.zip' 'https://go.dev/dl/go1.27.5.windows-amd64.zip' 'D32FAC0B088B92C35DF5C230FD5E8A71F3B68C5196C5C53DD349CBCB989E1847'
$env:GOROOT = Join-Path $PWD '.tools/go'
if (-not (Test-Path -LiteralPath "$env:GOROOT/bin/go.exe")) {
    tar.exe -xf $goZip -C .tools
    if ($LASTEXITCODE) { throw 'Go 工具链解压失败' }
}
$env:GOPATH = Join-Path $PWD '.tools/gopath'
$env:GOCACHE = Join-Path $PWD '.tools/cache'
$env:GOTOOLCHAIN='local'
$env:GOENV='off'
$env:GOTELEMETRY='off'
$env:CGO_ENABLED='0'
$env:PATH = "$env:GOROOT\bin;$env:PATH"
$llvmDir = Join-Path $PWD '.tools/client/llvm-mingw-20261215-ucrt-x86_64/bin'
if ((go version) -ne 'go version go1.27.5 windows/amd64') { throw 'Go 工具链不匹配' }

function Invoke-AirLinkStep([string]$File,[string[]]$Arguments) {
    & $File @Arguments
    if ($LASTEXITCODE) { throw "$File 执行失败，退出码 $LASTEXITCODE" }
}
