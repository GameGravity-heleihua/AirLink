# 用 Android 官方命令行工具构建。签名密钥只在本机创建，不会放进源码包。
$ErrorActionPreference='Stop'
. "$PSScriptRoot/android-deps.ps1"
$build=Join-Path $android 'apk'
$keys=Join-Path $PWD '.tools/signing'
$target=Join-Path $PWD 'dist/AirLink.apk'
New-Item -ItemType Directory -Path $build,"$build/generated","$build/classes","$build/dex",$keys,'dist','internal/session/app' -Force |Out-Null
function Invoke-BuildStep([string]$Command,[string[]]$Arguments) {
    & $Command @Arguments
    if($LASTEXITCODE -ne 0){throw "构建失败 $Command"}
}
Invoke-BuildStep "$bt/aapt2.exe" @('compile','--dir','mobile/res','-o',"$build/resources.zip")
Invoke-BuildStep "$bt/aapt2.exe" @('link','-o',"$build/unsigned.apk",'-I',$api,'--manifest','mobile/AndroidManifest.xml','--java',"$build/generated",'--auto-add-overlay',"$build/resources.zip")
$unit=@(Get-ChildItem -LiteralPath 'mobile/src',"$build/generated" -Recurse -Filter '*.java' -File | Select-Object -ExpandProperty FullName)
# 每次创建独立的字节码目录，避免重命名的类残留。
$classes=Join-Path $build ('classes-'+[guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $classes | Out-Null
Invoke-BuildStep "$jdk/javac.exe" (@('-encoding','UTF-8','-g:none','--release','8','-classpath',"$api;$zxing",'-d',$classes)+$unit)
Invoke-BuildStep "$jdk/jar.exe" @('--create','--file',"$build/mobile.jar",'-C',$classes,'.')
Invoke-BuildStep "$jdk/java.exe" @('-cp',"$bt/lib/d8.jar",'com.android.tools.r8.D8','--release','--min-api','29','--lib',$api,'--output',"$build/dex","$build/mobile.jar",$zxing)
Invoke-BuildStep "$jdk/jar.exe" @('--update','--file',"$build/unsigned.apk",'-C',"$build/dex",'classes.dex')
Invoke-BuildStep "$bt/zipalign.exe" @('-P','16','-f','4',"$build/unsigned.apk","$build/aligned.apk")
$ks=Join-Path $keys 'airlink.p12'
$pass=Join-Path $keys 'local.pass'
if(-not (Test-Path -LiteralPath $ks) -and -not (Test-Path -LiteralPath $pass)){
    [byte[]]$random=[byte[]]::new(32)
    [Security.Cryptography.RandomNumberGenerator]::Fill($random)
    [IO.File]::WriteAllText($pass,[Convert]::ToBase64String($random))
}
$env:AIRLINK_SIGN_PASS=[IO.File]::ReadAllText($pass).Trim()
try{
    if(-not (Test-Path -LiteralPath $ks)){
        Invoke-BuildStep "$jdk/keytool.exe" @('-genkeypair','-keystore',$ks,'-storetype','PKCS12','-storepass:env','AIRLINK_SIGN_PASS','-keypass:env','AIRLINK_SIGN_PASS','-alias','airlink','-keyalg','RSA','-keysize','3072','-validity','10000','-dname','CN=AirLink Local Build,O=AirLink')
    }
    Invoke-BuildStep "$jdk/java.exe" @('-jar',"$bt/lib/apksigner.jar",'sign','--ks',$ks,'--ks-key-alias','airlink','--ks-pass','env:AIRLINK_SIGN_PASS','--key-pass','env:AIRLINK_SIGN_PASS','--v4-signing-enabled','false','--out',$target,"$build/aligned.apk")
}finally{
    [Environment]::SetEnvironmentVariable('AIRLINK_SIGN_PASS',$null,'Process')
}
Invoke-BuildStep "$jdk/java.exe" @('-jar',"$bt/lib/apksigner.jar",'verify','--verbose','--print-certs',$target)
Invoke-BuildStep "$bt/zipalign.exe" @('-c','-P','16','4',$target)
Copy-Item -LiteralPath $target -Destination 'internal/session/app/AirLink.apk' -Force
Write-Host '已构建并验证' $target
