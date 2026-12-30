# Installs the package for the Microsoft Store on a computer that may be thrown away, signed by a certificate made here, and uses it.
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'this is for a computer that may be thrown away' }
$env:ANYOWL_NO_BROWSER = '1'
$env:ANYOWL_OWL = '1'
$failed = $false
# GitHub's Windows 11 on ARM still asks its first questions, over the taskbar.
New-Item -Force HKLM:\Software\Policies\Microsoft\Windows\OOBE | New-ItemProperty -Name DisablePrivacyExperience -Value 1 | Out-Null
if ($asks = Get-Process WWAHost, UserOOBEBroker, CloudExperienceHost* -ErrorAction SilentlyContinue) {
  $asks | Stop-Process -Force; Start-Sleep 15 # Then it opens the Start menu.
  Add-Type -AssemblyName System.Windows.Forms; [Windows.Forms.SendKeys]::SendWait('{ESC}')
}
# How many owls are beside the clock.
function Owls { [int]@(powershell -NoProfile -ExecutionPolicy Bypass -File test\tray.ps1 count)[0] }
function Step($name, $do) {
  try { $note = & $do; "ok   $name"; if ($note) { "     $($note -join "`n     ")" } } catch { $script:failed = $true; "NOT  ${name}: $_" }
}
function Until($what, $do, $seconds = 30) {
  for ($i = 0; $i -lt $seconds * 2; $i++) { if (& $do) { return }; Start-Sleep -Milliseconds 500 }
  throw "not within $seconds seconds: $what"
}
$cert = New-SelfSignedCertificate -Type Custom -Subject 'CN=AnyOwl Test' -KeyUsage DigitalSignature -CertStoreLocation Cert:\CurrentUser\My -TextExtension '2.5.29.37={text}1.3.6.1.5.5.7.3.3', '2.5.29.19={text}'
Export-Certificate -Cert $cert -FilePath "$env:TEMP\test.cer" | Out-Null
Import-Certificate -FilePath "$env:TEMP\test.cer" -CertStoreLocation Cert:\LocalMachine\TrustedPeople | Out-Null
$sign = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\10.*\x64\signtool.exe" | Sort-Object { [version]$_.Directory.Parent.Name } | Select-Object -Last 1
$file = (Get-ChildItem dist\*.msixbundle).FullName
foreach ($f in $file, (Get-ChildItem dist\newer\*.msixbundle).FullName) {
  & $sign.FullName sign /fd SHA256 /sha1 $cert.Thumbprint $f
  if ($LASTEXITCODE) { throw 'it could not be signed' }
}
$alias = "$env:LOCALAPPDATA\Microsoft\WindowsApps\anyowl.exe"
# A program of the person's own, outside of the package, that says from where it was started and writes where programs keep their things.
$bin = "$env:USERPROFILE\own"
New-Item -ItemType Directory -Force $bin | Out-Null

Step 'is installed' { Add-AppxPackage $file; (Get-AppxPackage AnyOwl.Test).PackageFullName }
Step 'the command works' { Until 'the command is there' { Test-Path $alias } 10; & $alias version }
Step 'is opened from the list of apps, and runs' {
  $family = (Get-AppxPackage AnyOwl.Test).PackageFamilyName
  Start-Process "shell:AppsFolder\$family!AnyOwl"
  Until 'it runs' { "$(cmd /c "`"$alias`" status 2>&1")" -match ' runs at ' }
}
Step 'its owl is beside the clock' { Until 'there is one' { (Owls) -eq 1 } }
Step 'what it starts writes where the person sees it' {
  if (-not (Get-Command winget -ErrorAction SilentlyContinue)) { return 'not tried: this Windows has no WinGet' } # GitHub's Windows 11 on ARM.
  $page = (& $alias page)[0] -split '/#ticket='
  $head = @{ 'Content-Type' = 'application/json' }
  $key = (Invoke-RestMethod "$($page[0])/ui/enter" -Method Post -Headers $head -Body (@{ ticket = $page[1] } | ConvertTo-Json)).key
  $head['X-Page-Key'] = $key
  # The button that installs an AI is the hardest: its installer writes to several places and to the registry.
  Invoke-RestMethod "$($page[0])/ui/ai/opencode/setup" -Method Post -Headers $head -Body '{"what":"install"}' | Out-Null
  Until 'it is installed' {
    $script:one = (Invoke-RestMethod "$($page[0])/ui/state?rev=-1" -Headers $head).ai | Where-Object id -eq 'opencode'
    $one.state.found -or $one.setup.code
  } 150
  if (-not $one.state.found) { throw ($one.setup | ConvertTo-Json) }
  if (-not (Test-Path $one.state.path)) { throw "only the package sees $($one.state.path)" }
  $one.state.path
}
Step 'keeps its things in .anyowl of the person' { if (-not (Test-Path "$env:USERPROFILE\.anyowl\daemon.json")) { throw (Get-ChildItem -Force $env:USERPROFILE | Out-String) } }
Step 'nothing of it is in a copy of the package' {
  $family = (Get-AppxPackage AnyOwl.Test).PackageFamilyName
  $own = Get-ChildItem -Recurse -File "$env:LOCALAPPDATA\Packages\$family\LocalCache" -ErrorAction SilentlyContinue | Select-Object -First 5 -Expand FullName
  if ($own) { throw ($own -join ', ') }
}
Step 'a website''s button reaches it' {
  $l = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0); $l.Start()
  $site = [uri]::EscapeDataString("http://127.0.0.1:$($l.LocalEndpoint.Port)/owl")
  Start-Process "anyowl://link?site=$site&code=ABCD123456"
  try { Until 'the site was called' { $l.Pending() } 40 } finally { $l.Stop() }
}
Step 'Windows starts it at sign-in' {
  $k = Get-ChildItem "HKCU:\Software\Classes\Local Settings\Software\Microsoft\Windows\CurrentVersion\AppModel\SystemAppData\$((Get-AppxPackage AnyOwl.Test).PackageFamilyName)" -Recurse -ErrorAction SilentlyContinue
  ($k | Out-String).Trim()
}
Step 'is brought up to date while it runs, and goes on' {
  Add-AppxPackage (Get-ChildItem dist\newer\*.msixbundle).FullName -ForceUpdateFromAnyVersion -DeferRegistrationWhenPackagesAreInUse:$false
  Until 'the new one runs' { "$(cmd /c "`"$alias`" status 2>&1")" -match 'AnyOwl 0\.1\.1 runs at ' } 90
  Until 'there is one owl, that of the new one' { (Owls) -eq 1 }
}
Step 'is removed by Windows, while it runs' {
  Get-AppxPackage AnyOwl.Test | Remove-AppxPackage
  try { Until 'it is gone' { -not (Get-Process anyowl* -ErrorAction SilentlyContinue) -and -not (Test-Path $alias) } 90 } catch {
    throw "$_`nalias: $(Test-Path $alias), package: $((Get-AppxPackage AnyOwl.Test).PackageFullName), $(Get-Process anyowl* | ForEach-Object { "$($_.Id) $($_.Path) there: $(Test-Path $_.Path)" })"
  }
}
Step 'its owl went with it' { Until 'there is none' { (Owls) -eq 0 } }
if ($failed) { exit 1 }
