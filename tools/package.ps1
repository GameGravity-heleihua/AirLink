#Requires -Version 7.2
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$root=$PWD.Path
$dist=Join-Path $root 'dist'
$version=(Get-Item -LiteralPath 'dist/AirLink.exe').VersionInfo.ProductVersion
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw '请先构建有版本号的桌面程序' }
if ((Get-FileHash 'dist/AirLink.apk').Hash -ne (Get-FileHash 'internal/session/app/AirLink.apk').Hash) { throw '手机包不一致' }
$shared=@('README.md','NOTICE.md','docs/build.md','docs/player-title.png','docs/player-title-night.png','docs/home-night.png','docs/settings-night.png','docs/monitor-night.png','docs/native-resolution.png','docs/monitor-example.png','docs/live-settings.png','docs/pending.png','docs/home-glass.png','docs/home-classic.png','docs/settings-glass.png','docs/sound-glass.png','docs/AirLink-Settings.mp4')
$shared+=@(Get-ChildItem -LiteralPath 'licenses' -File -Filter '*.txt' | ForEach-Object { 'licenses/'+$_.Name })
$binary=$shared+@('dist/AirLink.exe','dist/AirLink.apk')
$source=$shared+@('.gitignore','main.go','go.mod','go.sum','licenses/files.go','internal/kit/payload/readme.txt','internal/session/app/readme.txt')
foreach($item in Get-ChildItem -LiteralPath 'internal','tools','mobile' -File -Recurse) {
    $path=[IO.Path]::GetRelativePath($root,$item.FullName).Replace('\','/')
    if ($path -match '^internal/[^/]+/[^/]+\.(go|html)$|^tools/([^/]+\.(ps1|inc|rc)|icon/main\.go)$|^mobile/(AndroidManifest\.xml|res/.+\.xml|(src|test)/.+\.java)$') {
        $source+=$path
    }
}

# 只收录列出的文件。用每一项的内容摘要复核，避免把本机签名、调试数据或旧构建带入包中。
function New-AirLinkArchive([string]$Name,[string[]]$Items) {
    $target=Join-Path $dist $Name
    $temp=$target+'.partial'
    $hashes=@{}
    $stream=[IO.File]::Create($temp)
    $zip=[IO.Compression.ZipArchive]::new($stream,[IO.Compression.ZipArchiveMode]::Create)
    try {
        foreach ($path in $Items | Sort-Object) {
            $file=Get-Item -LiteralPath $path
            if ($file.Attributes -band [IO.FileAttributes]::ReparsePoint) { throw "不打包链接文件 $path" }
            $entryName='AirLink/'+($path -replace '^dist/','')
            if ($entryName -match '/\.(tools|git)/|\.\.|\.p12$|\.pass$|\.jks$|\.keystore$|\.log$' -or $hashes.ContainsKey($entryName)) {
                throw "清单异常 $path"
            }
            $hashes[$entryName]=(Get-FileHash -LiteralPath $file.FullName).Hash
            $entry=$zip.CreateEntry($entryName,[IO.Compression.CompressionLevel]::Optimal)
            $entry.LastWriteTime=[DateTimeOffset]::new(2027,1,1,0,0,0,[TimeSpan]::Zero)
            $sourceFile=[IO.File]::OpenRead($file.FullName)
            $output=$entry.Open()
            try { $sourceFile.CopyTo($output) } finally { $sourceFile.Dispose(); $output.Dispose() }
        }
    } finally { $zip.Dispose(); $stream.Dispose() }
    $check=[IO.Compression.ZipFile]::OpenRead($temp)
    try {
        foreach ($entry in $check.Entries) {
            $content=$entry.Open()
            try { $hash=(Get-FileHash -InputStream $content -Algorithm SHA256).Hash }
            finally { $content.Dispose() }
            if ($hash -ne $hashes[$entry.FullName]) { throw "归档内容与原件不同 $($entry.FullName)" }
            $hashes.Remove($entry.FullName)
        }
        if ($hashes.Count) { throw '归档缺少文件' }
    } finally { $check.Dispose() }
    [IO.File]::Move($temp,$target,$true)
    Write-Host "已核对 $($Items.Count) 个文件，生成 $Name"
}
$exeName="AirLink-$version-Windows-x64.zip"
$srcName="AirLink-$version-Source.zip"
New-AirLinkArchive $exeName $binary
New-AirLinkArchive $srcName $source
$checks=foreach ($name in @('AirLink.exe','AirLink.apk',$exeName,$srcName)) {
    (Get-FileHash -LiteralPath (Join-Path $dist $name)).Hash.ToLowerInvariant()+'  '+$name
}
$checks | Set-Content -LiteralPath (Join-Path $dist 'SHA256SUMS.txt') -Encoding ascii
$checks
