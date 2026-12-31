# The package for the Microsoft Store has no right to write past Windows: Microsoft refused "unvirtualizedResources". What AnyOwl itself writes
# into AppData and the registry goes into a copy that only the package sees, and is gone with it. What it starts belongs to the person, and must
# write to the real place, and stay there.
#   powershell -File test/rights.ps1 <package>, on a computer that may be thrown away
param([string]$file = (Get-ChildItem dist\*.msixbundle).FullName)
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'this is for a computer that may be thrown away' }
$env:ANYOWL_NO_BROWSER = '1'
$failed = $false
function Step($name, $do) { try { $note = & $do; "ok   $name"; if ($note) { "     $($note -join "`n     ")" } } catch { $script:failed = $true; "NOT  ${name}: $_" } }
function Until($what, $do, $seconds = 40) { for ($i = 0; $i -lt $seconds * 2; $i++) { if (& $do) { return }; Start-Sleep -Milliseconds 500 }; throw "not within $seconds seconds: $what" }
Get-CimInstance Win32_OperatingSystem | ForEach-Object { "$($_.Caption) $($_.Version)" }
if ((Get-AuthenticodeSignature $file).Status -ne 'Valid') {
  $cert = New-SelfSignedCertificate -Type Custom -Subject 'CN=AnyOwl Test' -KeyUsage DigitalSignature -CertStoreLocation Cert:\CurrentUser\My -TextExtension '2.5.29.37={text}1.3.6.1.5.5.7.3.3', '2.5.29.19={text}'
  Export-Certificate -Cert $cert -FilePath "$env:TEMP\rights.cer" | Out-Null
  Import-Certificate -FilePath "$env:TEMP\rights.cer" -CertStoreLocation Cert:\LocalMachine\TrustedPeople | Out-Null
  $sign = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\10.*\x64\signtool.exe" | Sort-Object { [version]$_.Directory.Parent.Name } | Select-Object -Last 1
  & $sign.FullName sign /fd SHA256 /sha1 $cert.Thumbprint $file | Select-Object -Last 1
}
$alias = "$env:LOCALAPPDATA\Microsoft\WindowsApps\anyowl.exe"
$bin = "$env:USERPROFILE\.local\bin"; New-Item -ItemType Directory -Force $bin | Out-Null
go build -o "$bin\claude.exe" ./test/writer; if ($LASTEXITCODE) { throw 'no writer' }
function Seen { # What the writer left, seen from outside of the package.
  $r = Get-Item HKCU:\Software\AnyOwl-Writer -ErrorAction SilentlyContinue
  [ordered]@{
    APPDATA = @(Get-ChildItem "$env:APPDATA\AnyOwl-Writer" -ErrorAction SilentlyContinue | ForEach-Object Name)
    LOCALAPPDATA = @(Get-ChildItem "$env:LOCALAPPDATA\AnyOwl-Writer" -ErrorAction SilentlyContinue | ForEach-Object Name)
    HKCU = @(if ($r) { $r.GetValueNames() })
  }
}
function All($what) { $s = Seen; foreach ($k in $s.Keys) { foreach ($w in $what, "child-$what") { if ($s[$k] -notcontains $w) { return $false } } }; $true }
function Told { $s = Seen; $s.Keys | ForEach-Object { "${_}: $($s[$_] -join ' ')" }; "in the package's own copy: $((Get-ChildItem -Recurse -File "$env:LOCALAPPDATA\Packages\$family\LocalCache" -ErrorAction SilentlyContinue | ForEach-Object { $_.FullName -replace '^.*LocalCache\\' }) -join ', ')" }
Step 'is installed, and runs' {
  Add-AppxPackage $file; $script:family = (Get-AppxPackage AnyOwl.Test).PackageFamilyName
  if ((Get-AppxPackage AnyOwl.Test | Get-AppxPackageManifest).OuterXml -match 'unvirtualizedResources|WriteVirtualization') { throw 'it asks for the right' }
  Start-Process "shell:AppsFolder\$family!AnyOwl"
  Until 'it runs' { "$(cmd /c "`"$alias`" status 2>&1")" -match ' runs at ' }
}
$page = (& $alias page)[0] -split '/#ticket='
$head = @{ 'Content-Type' = 'application/json' }
$head['X-Page-Key'] = (Invoke-RestMethod "$($page[0])/ui/enter" -Method Post -Headers $head -Body (@{ ticket = $page[1] } | ConvertTo-Json)).key
Invoke-RestMethod "$($page[0])/ui/state?rev=-1" -Headers $head | Out-Null
Step 'an AI''s program, and what that starts, writes to the real place' { try { Until 'all of it' { All 'version' } 90 } catch { throw "$_`n$((Told) -join "`n")" }; Told }
Step 'so does what the page''s button starts' {
  Invoke-RestMethod "$($page[0])/ui/ai/claude/setup" -Method Post -Headers $head -Body '{"what":"update"}' | Out-Null
  try { Until 'all of it' { All 'update' } } catch { throw "$_`n$((Told) -join "`n")" }
}
Step 'so does what it opens in a window' {
  Invoke-RestMethod "$($page[0])/ui/ai/claude/terminal" -Method Post -Headers $head -Body '{"what":"signin"}' | Out-Null
  try { Until 'all of it' { All 'auth-login' } } catch { throw "$_`n$((Told) -join "`n")" }
}
Step 'an AI that is installed with a line for PowerShell is where the person finds it' {
  $was = [Environment]::GetEnvironmentVariable('PATH', 'User')
  Invoke-RestMethod "$($page[0])/ui/ai/codex/setup" -Method Post -Headers $head -Body '{"what":"install"}' | Out-Null
  Until 'it is installed' { $script:one = (Invoke-RestMethod "$($page[0])/ui/state?rev=-1" -Headers $head).ai | Where-Object id -eq 'codex'; $one.state.found -or $one.setup.code } 150
  if (-not $one.state.found) { throw ($one.setup | ConvertTo-Json) }
  if (-not (Test-Path $one.state.path)) { throw "only the package sees $($one.state.path)" }
  $one.state.path; "PATH: $(([Environment]::GetEnvironmentVariable('PATH', 'User') -split ';' | Where-Object { ($was -split ';') -notcontains $_ }) -join ', ')"
}
$can = try { Invoke-RestMethod "$($page[0])/ui/install/look" -Method Post -Headers $head -Body '{"address":"https://github.com/limulidae/anyowl-sample-apps"}' } catch { "     $_" }
if ($can.apps) {
  Step 'an app that AnyOwl installs is in the person''s Start menu, until it is taken away' {
    $name = @($can.apps | Where-Object file)[0].name
    Invoke-RestMethod "$($page[0])/ui/install" -Method Post -Headers $head -Body (@{ repo = $can.repo; tag = $can.tag; names = @($name) } | ConvertTo-Json) | Out-Null
    Until 'it is installed' { $script:got = @((Invoke-RestMethod "$($page[0])/ui/state?rev=-1" -Headers $head).installed)[0]; $got.menu } 90
    if (-not (Test-Path $got.menu)) { throw "only the package sees $($got.menu)" }
    $to = (New-Object -ComObject WScript.Shell).CreateShortcut($got.menu).TargetPath; "$($got.menu) opens $to"
    if (-not (Test-Path $to)) { throw 'it opens nothing' }
    Invoke-RestMethod "$($page[0])/ui/installed/$($got.id)" -Method Delete -Headers $head | Out-Null
    if (Test-Path $got.menu) { throw 'it is still there' }
  }
} else { "     this AnyOwl installs no apps: $can" }
Step 'nothing of AnyOwl is in the package''s own copy, and its settings are in .anyowl' {
  $own = Get-ChildItem -Recurse -File "$env:LOCALAPPDATA\Packages\$family\LocalCache" -ErrorAction SilentlyContinue | ForEach-Object FullName
  if ($own) { throw ($own -join ', ') }
  if (-not (Test-Path "$env:USERPROFILE\.anyowl\command.key")) { throw "$(Get-ChildItem "$env:USERPROFILE\.anyowl")" }
}
Step 'after AnyOwl is removed, all of that is still there' {
  Get-AppxPackage AnyOwl.Test | Remove-AppxPackage; Start-Sleep 5
  foreach ($w in 'version', 'update', 'auth-login') { if (-not (All $w)) { throw "gone: $w`n$((Told) -join "`n")" } }
  if ($one.state.path -and -not (Test-Path $one.state.path)) { throw "gone: $($one.state.path)" }
  if (-not (Test-Path "$env:USERPROFILE\.anyowl\command.key")) { throw 'the settings are gone' }
}
Get-Process claude, codex -ErrorAction SilentlyContinue | Stop-Process -Force
Remove-Item -Recurse -Force "$bin\claude.exe", "$env:APPDATA\AnyOwl-Writer", "$env:LOCALAPPDATA\AnyOwl-Writer", HKCU:\Software\AnyOwl-Writer, "$env:USERPROFILE\.anyowl" -ErrorAction SilentlyContinue
if ($failed) { exit 1 }
