# AnyOwl comes in one way, and later in another: pwsh test/both.ps1. There must never be two that start.
# After test/store.ps1, which signs the packages: dist/ holds the .msi and the package of 0.1.0, and dist/newer/ those of 0.1.1. The .msi must
# know the package by its name for tests: see .github/workflows/store.yml.
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'this is for a computer that may be thrown away' }
Import-Module Appx -UseWindowsPowerShell -WarningAction SilentlyContinue
$env:ANYOWL_NO_BROWSER = '1'
$failed = $false
function Step($name, $do) {
  try { $note = & $do; "ok   $name"; if ($note) { "     $($note -join "`n     ")" } } catch { $script:failed = $true; "NOT  ${name}: $_"; State }
}
function Until($what, $do, $seconds = 40) {
  for ($i = 0; $i -lt $seconds * 4; $i++) { if (& $do) { return }; Start-Sleep -Milliseconds 250 }
  throw "not within $seconds seconds: $what"
}
$as = if ([Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Machine') -eq 'ARM64') { 'arm64' } else { 'x64' }
$old = "`"$PWD\dist\AnyOwl-$as.msi`""; $new = "`"$PWD\dist\newer\AnyOwl-$as.msi`""
$mine = "$env:LOCALAPPDATA\Programs\AnyOwl"; $all = "$env:ProgramFiles\AnyOwl"
$alias = "$env:LOCALAPPDATA\Microsoft\WindowsApps\anyowl.exe"
function Msi { $p = Start-Process msiexec -PassThru -ArgumentList ($args + '/norestart' + "/l*v `"$env:TEMP\both.log`""); $null = $p.Handle; if (-not $p.WaitForExit(120000)) { throw 'msiexec does not end' }; if ($p.ExitCode) { throw "msiexec ended with $($p.ExitCode): $(Get-Content "$env:TEMP\both.log" | Where-Object { $_ -match '^MSI .*-- ' })" } }
function Listed { @('HKCU', 'HKLM' | ForEach-Object { Get-ItemProperty "${_}:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*" -ErrorAction SilentlyContinue } | Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'AnyOwl' }) }
function Status($exe) { $ErrorActionPreference = 'Continue'; "$(& $exe status 2>&1)" }
function Runs { @(Get-Process anyowl* -ErrorAction SilentlyContinue | ForEach-Object Path) }
function State {
  Listed | ForEach-Object { "       listed: $($_.DisplayVersion) $($_.InstallLocation)" }
  Runs | ForEach-Object { "       runs: $_" }
  foreach ($r in 'HKCU', 'HKLM') { foreach ($k in 'Software\Microsoft\Windows\CurrentVersion\Run', 'Software\Classes\anyowl\shell\open\command', 'Software\AnyOwl') { $i = Get-Item "${r}:\$k" -ErrorAction SilentlyContinue; if ($i) { $i.GetValueNames() | Where-Object { $k -notlike '*Run' -or $_ -eq 'anyowl' } | ForEach-Object { "       ${r}\${k} $_ = $($i.GetValue($_))" } } } }
}
# Nothing is left of the person's own copy.
function Gone-Mine {
  if (Test-Path $mine) { throw "left: $(Get-ChildItem $mine)" }
  if (Test-Path "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\AnyOwl.lnk") { throw 'it is still in the Start menu' }
  $k = Get-Item HKCU:\Software\Microsoft\Windows\CurrentVersion\Run -ErrorAction SilentlyContinue
  if ($k -and $k.GetValue('anyowl')) { throw 'it still starts at sign-in' }
  if (Test-Path HKCU:\Software\Classes\anyowl\shell) { throw "websites still open it: $((Get-Item HKCU:\Software\Classes\anyowl\shell\open\command).GetValue(''))" }
  if ([Environment]::GetEnvironmentVariable('PATH', 'User') -match 'AnyOwl') { throw 'it is still on the PATH' }
}
function Button { # A website's button reaches AnyOwl.
  $l = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0); $l.Start()
  Remove-Item Env:ANYOWL_NO_BROWSER # It is the page that calls the site.
  Start-Process "anyowl://link?site=$([uri]::EscapeDataString("http://127.0.0.1:$($l.LocalEndpoint.Port)/owl"))&code=ABCD123456"
  try { Until 'the site was called' { $l.Pending() } } finally { $l.Stop(); $env:ANYOWL_NO_BROWSER = '1' }
}
# What the person chose is still there: everything is paused.
function Page($exe) {
  $page = "$(& $exe page)" -replace '\s.*' -split '/#ticket='
  $script:base = $page[0]; $script:head = @{ 'Content-Type' = 'application/json' }
  $script:head['X-Page-Key'] = (Invoke-RestMethod "$base/ui/enter" -Method Post -Headers $head -Body (@{ ticket = $page[1] } | ConvertTo-Json)).key
}
function Pause($exe) { Page $exe; Invoke-RestMethod "$base/ui/settings" -Method Patch -Headers $head -Body '{"paused":true}' | Out-Null }
function Kept($exe) { Page $exe; if (-not (Invoke-RestMethod "$base/ui/state?rev=-1" -Headers $head).settings.paused) { throw 'what the person chose is gone' } }
function Sweep {
  Listed | ForEach-Object { if ($_.PSChildName -like '{*') { Msi /x $_.PSChildName /qn } else { Remove-Item $_.PSPath } }
  Get-AppxPackage AnyOwl.Test | ForEach-Object { Remove-AppxPackage $_.PackageFullName }
  Get-Process anyowl* -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep 1
  Remove-Item -Recurse -Force "$env:USERPROFILE\.anyowl", $mine -ErrorAction SilentlyContinue
}
function Store($dir) { Add-AppxPackage (Get-ChildItem "$dir\*.msixbundle").FullName }
function Open-Store { Start-Process "shell:AppsFolder\$((Get-AppxPackage AnyOwl.Test).PackageFamilyName)!AnyOwl" }
$family = 'AnyOwl.Test_p6463jghwn6ee'

Step 'only for me, and then a company gives it out for everyone: at the next sign-in there is one, with what I chose' {
  Msi /i $old /qn; Until 'it runs' { (Status "$mine\anyowl.exe") -match ' runs at ' }; Pause "$mine\anyowl.exe"
  Msi /i $new ALLUSERS=1 /qn
  Start-Process "$all\anyowlw.exe" run # As Windows does at sign-in, where the old one started too.
  Until 'the new one runs' { (Runs) -contains "$all\anyowlw.exe" -and (Status "$all\anyowl.exe") -match 'AnyOwl 0\.1\.1 runs at ' }
  Gone-Mine
  if (@(Listed).Count -ne 1) { throw 'Windows lists it twice' }
  Kept "$all\anyowl.exe"; Button
}
Step 'for everyone, and then in silence without saying for whom, as WinGet does: it says so, and puts no second one there' {
  Sweep
  Msi /i $old ALLUSERS=1 /qb-!
  try { Msi /i $new /qn; $did = $true } catch { if ("$_" -notmatch 'already installed for everyone') { throw } }
  if ($did) { throw 'it was installed' }
  Gone-Mine
  Msi /i $new ALLUSERS=1 /qn
  if (@(Listed).Count -ne 1 -or @(Listed)[0].DisplayVersion -ne '0.1.1') { throw 'there is not one' }
}
Step 'only for me, and then from the Microsoft Store: when that one is opened, it is the only one, with what I chose' {
  Sweep
  Msi /i $old /qn; Until 'it runs' { (Status "$mine\anyowl.exe") -match ' runs at ' }; Pause "$mine\anyowl.exe"
  Store dist\newer; Open-Store
  Until 'the one from the Store runs' { "$(Runs)" -match 'WindowsApps' -and "$(Runs)" -notmatch 'Programs' -and (Status $alias) -match 'AnyOwl 0\.1\.1 runs at ' }
  Gone-Mine
  if (@(Listed).Count) { throw 'Windows still lists the other one' }
  Kept $alias; Button
}
Step 'where the one from the Store is, the .msi in silence says so, and installs nothing' {
  try { Msi /i $new /qn; throw 'it was installed' } catch { if ("$_" -notmatch 'already installed. Windows brings') { throw } }
  Gone-Mine
}
Step 'and so does the line for PowerShell' {
  $env:ANYOWL_FROM = "$PWD\dist\newer"
  $said = powershell -NoProfile -ExecutionPolicy Bypass -Command 'Get-Content -Raw install.ps1 | iex' 2>&1 | Out-String
  if ($LASTEXITCODE -or $said -notmatch 'from the Microsoft Store is already') { throw $said }
  Gone-Mine
}
Step 'an older one from the Store and a newer one for everyone: the newer one runs' {
  Sweep
  Store dist; Open-Store; Until 'the old one runs' { (Status $alias) -match 'AnyOwl 0\.1\.0 runs at ' }
  Msi /i $new ALLUSERS=1 /qn
  Start-Process "$all\anyowlw.exe" run
  Until 'the newer one runs' { "$(Runs)" -notmatch 'WindowsApps' -and (Status "$all\anyowl.exe") -match 'AnyOwl 0\.1\.1 runs at ' }
  Open-Store; Start-Sleep 5
  if ("$(Runs)" -match 'WindowsApps') { throw 'the older one took over' }
}
Step 'when the one from the Store goes, websites open the other' {
  Get-AppxPackage AnyOwl.Test | ForEach-Object { Remove-AppxPackage $_.PackageFullName }; Start-Sleep 3
  if (Test-Path "$env:LOCALAPPDATA\Microsoft\WindowsApps\$family") { throw 'the folder by which the .msi knows it is left' }
  Button
}
# The setup that AnyOwl had before the .msi put this into the same folder, and wrote its own line into Windows' list.
function Former {
  Start-Process msiexec -Wait -ArgumentList "/a $old TARGETDIR=`"$env:TEMP\former`" /qn"
  if (Test-Path "$mine\anyowl.exe") { & "$mine\anyowl.exe" stop | Out-Null; Until 'it has ended' { -not (Runs) } }
  New-Item -ItemType Directory -Force "$env:LOCALAPPDATA\Programs\anyowl" | Out-Null
  Get-ChildItem -Recurse "$env:TEMP\former" -Include anyowl.exe, anyowlw.exe | Copy-Item -Destination "$env:LOCALAPPDATA\Programs\anyowl"
  & "$env:LOCALAPPDATA\Programs\anyowl\anyowl.exe" install | Out-Null
  $k = New-Item -Force HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\AnyOwl; $w = "$env:LOCALAPPDATA\Programs\anyowl\anyowlw.exe"
  foreach ($v in @{ DisplayName = 'AnyOwl'; DisplayVersion = '0.1.0-test'; InstallLocation = (Split-Path $w); UninstallString = "`"$w`" uninstall --ask"; QuietUninstallString = "`"$w`" uninstall" }.GetEnumerator()) { $k | New-ItemProperty -Name $v.Key -Value $v.Value | Out-Null }
  Set-Content "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\AnyOwl.url" "[InternetShortcut]`r`nURL=anyowl://open"
  Until 'the former one runs' { (Status "$mine\anyowl.exe") -match ' runs at ' }
}
function One($version) {
  if (@(Listed).Count -ne 1 -or @(Listed)[0].DisplayVersion -ne $version) { throw 'Windows does not list it once' }
  if (Test-Path "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\AnyOwl.url") { throw 'it is in the Start menu twice' }
}
Step 'the former setup, and then the .msi: Windows lists one, and "Uninstall" takes that one out' {
  Sweep
  Former; Pause "$mine\anyowl.exe"
  Msi /i $new /qn; Until 'the new one runs' { (Status "$mine\anyowl.exe") -match 'AnyOwl 0\.1\.1 runs at ' }
  One '0.1.1'; Kept "$mine\anyowl.exe"; Button
  $on = @([Environment]::GetEnvironmentVariable('PATH', 'User') -split ';' | Where-Object { $_ -match 'AnyOwl' }); if ($on.Count -ne 1) { throw "on the PATH: $on" }
  Msi /x @(Listed)[0].PSChildName /qn; Gone-Mine; if (@(Listed).Count) { throw 'it is still in the list' }
}
Step 'the .msi, then the former setup, and then a newer .msi: Windows lists one' {
  Sweep
  Msi /i $old /qn; Until 'it runs' { (Status "$mine\anyowl.exe") -match ' runs at ' }; Former
  Msi /i $new /qn; Until 'the new one runs' { (Status "$mine\anyowl.exe") -match 'AnyOwl 0\.1\.1 runs at ' }
  One '0.1.1'
}
Step 'the former setup, and then a company gives it out for everyone: at the next sign-in there is one' {
  Sweep
  Former; Pause "$mine\anyowl.exe"
  Msi /i $new ALLUSERS=1 /qn; Start-Process "$all\anyowlw.exe" run
  Until 'the new one runs' { (Runs) -contains "$all\anyowlw.exe" -and (Status "$all\anyowl.exe") -match 'AnyOwl 0\.1\.1 runs at ' }
  Gone-Mine; One '0.1.1'; Kept "$all\anyowl.exe"
}
Step 'the former setup, and then from the Microsoft Store: there is one, with what I chose' {
  Sweep
  Former; Pause "$mine\anyowl.exe"
  Store dist\newer; Open-Store
  Until 'the one from the Store runs' { "$(Runs)" -match 'WindowsApps' -and "$(Runs)" -notmatch 'Programs' -and (Status $alias) -match 'AnyOwl 0\.1\.1 runs at ' }
  Gone-Mine
  if (@(Listed).Count) { throw 'Windows still lists the other one' }
  if (Test-Path "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\AnyOwl.url") { throw 'it is in the Start menu twice' }
  Kept $alias
}
Sweep
if ((Runs) -or (Test-Path $all) -or @(Listed).Count) { $failed = $true; 'NOT  nothing is left'; State }
if ($failed) { exit 1 }
