# 对新下载和离线缓存做同样的摘要校验。下载中断不覆盖上一次可用的归档。
function Get-CheckedArchive([string]$Name,[string]$Url,[string]$Hash){
    $file=Join-Path $downloads $Name
    if(-not (Test-Path -LiteralPath $file)){
        Write-Host "正在下载 $Name"
        $temp="$file.part"
        curl.exe -fLsS --retry 2 --max-time 480 $Url -o $temp
        if ($LASTEXITCODE -ne 0) {throw "组件下载失败 $Name"}
        if((Get-FileHash -LiteralPath $temp -Algorithm SHA256).Hash -ne $Hash){throw "组件校验失败 $Name"}
        [IO.File]::Move($temp,$file)
    }
    if((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $Hash){throw "组件校验失败 $Name"}
    return $file
}
