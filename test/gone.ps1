# A look, not a test: what AnyOwl can see from inside its package while Windows puts a newer one there.
$ErrorActionPreference = 'Stop'
$env:ANYOWL_NO_BROWSER = '1'
$file = (Get-ChildItem dist\*.msixbundle).FullName; $newer = (Get-ChildItem dist\newer\*.msixbundle).FullName
$cert = New-SelfSignedCertificate -Type Custom -Subject 'CN=AnyOwl Test' -KeyUsage DigitalSignature -CertStoreLocation Cert:\CurrentUser\My -TextExtension '2.5.29.37={text}1.3.6.1.5.5.7.3.3', '2.5.29.19={text}'
Export-Certificate -Cert $cert -FilePath "$env:TEMP\g.cer" | Out-Null
Import-Certificate -FilePath "$env:TEMP\g.cer" -CertStoreLocation Cert:\LocalMachine\TrustedPeople | Out-Null
$sign = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\10.*\x64\signtool.exe" | Sort-Object { [version]$_.Directory.Parent.Name } | Select-Object -Last 1
foreach ($f in $file, $newer) { & $sign.FullName sign /fd SHA256 /sha1 $cert.Thumbprint $f | Select-Object -Last 1 }
Add-AppxPackage $file; $p = Get-AppxPackage AnyOwl.Test; $family = $p.PackageFamilyName; $full = $p.PackageFullName
$alias = "$env:LOCALAPPDATA\Microsoft\WindowsApps\anyowl.exe"
Start-Process "shell:AppsFolder\$family!AnyOwl"; Start-Sleep 10
$out = 'C:\Users\Public\gone.txt'
Set-Content C:\Users\Public\gone.ps1 @"
Add-Type -Namespace W -Name P -MemberDefinition '[DllImport("kernel32.dll", CharSet=CharSet.Unicode)] public static extern int GetPackagePathByFullName(string n, ref uint l, System.Text.StringBuilder p); [DllImport("kernel32.dll", CharSet=CharSet.Unicode)] public static extern int GetPackagesByPackageFamily(string f, ref uint c, IntPtr n, ref uint l, IntPtr b); [DllImport("kernel32.dll", CharSet=CharSet.Unicode)] public static extern int GetCurrentPackageFullName(ref uint l, System.Text.StringBuilder p);'
for (`$i = 0; `$i -lt 24; `$i++) {
  `$key = Test-Path 'HKCU:\Software\Classes\Local Settings\Software\Microsoft\Windows\CurrentVersion\AppModel\Repository\Packages\$full'
  `$l = [uint32]1000; `$path = [W.P]::GetPackagePathByFullName('$full', [ref]`$l, (New-Object Text.StringBuilder 1000))
  `$c = [uint32]0; `$l = [uint32]0; `$r = [W.P]::GetPackagesByPackageFamily('$family', [ref]`$c, [IntPtr]::Zero, [ref]`$l, [IntPtr]::Zero)
  if (`$l) { `$b = [Runtime.InteropServices.Marshal]::AllocHGlobal(4 * `$l); `$n = [Runtime.InteropServices.Marshal]::AllocHGlobal(8 * `$c); `$r = [W.P]::GetPackagesByPackageFamily('$family', [ref]`$c, `$n, [ref]`$l, `$b); `$names = [Runtime.InteropServices.Marshal]::PtrToStringUni(`$b, [int]`$l) -replace [char]0, ' ' } else { `$names = '' }
  `$l = [uint32]1000; `$me = [W.P]::GetCurrentPackageFullName([ref]`$l, (New-Object Text.StringBuilder 1000))
  Add-Content $out "`$(Get-Date -Format HH:mm:ss) in a package `$me, key `$key, path `$path, family `$r `$names, alias `$(Test-Path '$alias')"
  Start-Sleep 5
}
"@
Invoke-CommandInDesktopPackage -PackageFamilyName $family -AppId AnyOwl -Command powershell.exe -Args '-NoProfile -WindowStyle Hidden -ExecutionPolicy Bypass -File C:\Users\Public\gone.ps1' -PreventBreakaway
Start-Sleep 12
function Look { "$(Get-Date -Format HH:mm:ss) $((cmd /c "`"$alias`" status 2>&1") -join ' / ') | $((Get-Process anyowl* | ForEach-Object { "$($_.Id) $($_.Path -replace '^.*WindowsApps.')" }) -join ', ') | $((Get-AppxPackage AnyOwl.Test).PackageFullName)" }
Look
"$(Get-Date -Format HH:mm:ss) the newer one"
Add-AppxPackage $newer -ForceUpdateFromAnyVersion -DeferRegistrationWhenPackagesAreInUse:$false
for ($i = 0; $i -lt 10; $i++) { Look; Start-Sleep 10 }
'from inside:'; Get-Content $out
