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
function Look { "$(Get-Date -Format HH:mm:ss) $((cmd /c "`"$alias`" status 2>&1" | Select-Object -First 1)) | $((Get-Process anyowl* | ForEach-Object { "$($_.Id) $($_.Path -replace '^.*WindowsApps.')" }) -join ', ') | $((Get-AppxPackage AnyOwl.Test).PackageFullName)" }
Look
"$(Get-Date -Format HH:mm:ss) the newer one"
Add-AppxPackage $newer -ForceUpdateFromAnyVersion -DeferRegistrationWhenPackagesAreInUse:$false
for ($i = 0; $i -lt 10; $i++) { Look; Start-Sleep 10 }
'after a click in the Start menu:'; Start-Process "shell:AppsFolder\$family!AnyOwl"; Start-Sleep 10; Look
Get-AppxPackage AnyOwl.Test | Remove-AppxPackage; Start-Sleep 5; "after it was removed: $((Get-Process anyowl* | ForEach-Object Path) -join ', ')"
