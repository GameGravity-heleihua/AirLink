# 仅下载编译所需的工具和头文件归档。运行 AirLink 不需要这些文件。
$ErrorActionPreference='Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$downloads=Join-Path $PWD '.tools/downloads'
New-Item -ItemType Directory -Path $downloads -Force | Out-Null
. "$PSScriptRoot/archive.ps1"
$llvm=Get-CheckedArchive 'llvm-mingw.zip' 'https://github.com/mstorsjo/llvm-mingw/releases/download/20261215/llvm-mingw-20261215-ucrt-x86_64.zip' '3a8a99a53ba23f48e8f9c41214e3170a97aeb1b0b7d9dd2eb4e2c514669a2797'
$ffmpeg=Get-CheckedArchive 'ffmpeg-9.1.tar.xz' 'https://ffmpeg.org/releases/ffmpeg-9.1.tar.xz' '1a4d394ae63d190a526cd052eb4415c156b5c5e2df37efab41a7de0b8fde2433'
$sdl=Get-CheckedArchive 'sdl-3.4.22.tar.gz' 'https://github.com/libsdl-org/SDL/archive/refs/tags/release-3.4.22.tar.gz' '57f2e10625fcc9190e3393d1c28dc9162e86c72414c50fff679d3e3c3519c349'
$sources=Get-CheckedArchive 'scrcpy-src.tar.gz' 'https://github.com/Genymobile/scrcpy/archive/refs/tags/v5.1.tar.gz' 'af919613f5676cd5310e5b0a4a9bbf58f8f34dd35ff34f00d3ba5f2d93958763'
