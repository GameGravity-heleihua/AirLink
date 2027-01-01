# 工具全部放在工程目录，构建时不依赖 Android Studio 或已安装的 JDK。
$ErrorActionPreference='Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$downloads=Join-Path $PWD '.tools/downloads'
$android=Join-Path $PWD '.tools/android'
New-Item -ItemType Directory -Force -Path $downloads,$android |Out-Null
. "$PSScriptRoot/archive.ps1"
$openjdk=Get-CheckedArchive 'jdk17.zip' 'https://github.com/adoptium/temurin17-binaries/releases/download/jdk-17.0.21.1%2B2/OpenJDK17U-jdk_x64_windows_hotspot_17.0.21.1_2.zip' 'eafba0944f777abdc74d5aad16049c9b5a1275b6ce99e2939ba9f7f3e6f08c87'
$toolsZip=Get-CheckedArchive 'build-tools_r36_windows.zip' 'https://dl.google.com/android/repository/build-tools_r36_windows.zip' 'AA1095CB14D83E483818A748A2C06FAAEB8E601561B06A356A119A1B2CA280D3'
$platformZip=Get-CheckedArchive 'platform-36_r02.zip' 'https://dl.google.com/android/repository/platform-36_r02.zip' '37607369A28C5B640B3A7998868D45898EBCB777565A0E85F9ACF36F29631D2E'
$zxing=Get-CheckedArchive 'zxing-core.jar' 'https://repo.maven.apache.org/maven2/com/google/zxing/core/3.5.3/core-3.5.3.jar' '8D8064C1636FDAEF7189DD9055C7D59950A8940A12F2293956446EC3C109FD82'
$env:JAVA_HOME=Join-Path $android 'jdk-17.0.21.1+2'
$jdk=Join-Path $env:JAVA_HOME 'bin'
$bt=Join-Path $android 'android-16'
$api=Join-Path $android 'android-36/android.jar'
foreach($pair in @(@($openjdk,"$jdk/javac.exe"),@($toolsZip,"$bt/lib/d8.jar"),@($platformZip,$api))){
    if(-not (Test-Path -LiteralPath $pair[1])){
        tar.exe -xf $pair[0] -C $android
        if ($LASTEXITCODE -ne 0){throw '安卓构建组件展开失败'}
    }
}
