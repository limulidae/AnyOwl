# Installs the .msi, brings it up to date while it runs, and removes it, on a computer that may be thrown away: pwsh test/msi.ps1
# dist/ holds version 0.1.0, dist/newer/ version 0.1.1.
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'this is for a computer that may be thrown away' }
$env:ANYOWL_NO_BROWSER = '1'
$failed = $false
$log = "$env:TEMP\msi.log"
function Step($name, $do) {
  try { $note = & $do; "ok   $name"; if ($note) { "     $($note -join "`n     ")" } } catch { $script:failed = $true; "NOT  ${name}: $_"; if (Test-Path $log) { Select-String -Path $log -Pattern 'return value 3|^Error|CustomAction' -Context 4, 0 | Select-Object -Last 4 | Out-String -Width 220 } }
}
function Until($what, $do, $seconds = 30) {
  for ($i = 0; $i -lt $seconds * 2; $i++) { if (& $do) { return }; Start-Sleep -Milliseconds 500 }
  throw "not within $seconds seconds: $what"
}
function Msi { # It must not wait for the AnyOwl that the installer starts.
  $p = Start-Process msiexec -PassThru -ArgumentList ($args + "/l*v `"$log`"")
  $null = $p.Handle
  if (-not $p.WaitForExit(180000)) { throw 'msiexec does not end' }
  if ($p.ExitCode) { throw "msiexec ended with $($p.ExitCode)" }
}
$as = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'x64' }
$here = "$env:ProgramFiles\AnyOwl"
$run = 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Run'
function Running { Get-Process anyowlw -ErrorAction SilentlyContinue | Where-Object Path -eq "$here\anyowlw.exe" }

Step 'is installed in silence for the whole computer' {
  Msi /i "`"$PWD\dist\AnyOwl-$as.msi`"" /qn
  if ("$(& "$here\anyowl.exe" version)" -notmatch '0\.1\.0') { throw "another version: $(& "$here\anyowl.exe" version)" }
  if ((Get-ItemProperty $run).anyowl -ne "`"$here\anyowlw.exe`" run") { throw "at sign-in: $((Get-ItemProperty $run).anyowl)" }
  if (([Environment]::GetEnvironmentVariable('PATH', 'Machine') -split ';') -notcontains "$here\") { throw 'the command is not known' }
}
Step 'is opened from the Start menu, and runs' {
  Start-Process "$env:ProgramData\Microsoft\Windows\Start Menu\Programs\AnyOwl.lnk"
  Until 'it runs' { "$(& "$here\anyowl.exe" status 2>&1)" -match ' runs at ' }
  if (-not (Running)) { throw 'another copy runs' }
}
Step 'writes nothing of its own beside what the installer wrote' {
  if (Get-ItemProperty HKCU:\Software\Microsoft\Windows\CurrentVersion\Run -Name anyowl -ErrorAction SilentlyContinue) { throw 'it starts twice' }
  if (Test-Path "$env:LOCALAPPDATA\Programs\anyowl") { throw 'it made a copy of itself' }
}
Step 'a website opens it' {
  Start-Process 'anyowl://open'
  Start-Sleep 2
  if (-not (Running)) { throw 'it does not run' }
}
Step 'comes up to date while it runs, and goes on' {
  Msi /i "`"$PWD\dist\newer\AnyOwl-$as.msi`"" /qb
  if ("$(& "$here\anyowl.exe" version)" -notmatch '0\.1\.1') { throw "another version: $(& "$here\anyowl.exe" version)" }
  Until 'it runs' { "$(& "$here\anyowl.exe" status 2>&1)" -match ' runs at ' }
  $seen = @(Get-ItemProperty HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\* | Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'AnyOwl' })
  if ($seen.Count -ne 1) { throw "Windows lists it $($seen.Count) times" }
}
Step 'is removed while it runs, and keeps what the person chose' {
  Msi /x "`"$PWD\dist\newer\AnyOwl-$as.msi`"" /qn
  if (Running) { throw 'it still runs' }
  if (Test-Path $here) { throw "left: $(Get-ChildItem $here)" }
  if ((Get-Item $run).GetValue('anyowl')) { throw 'it still starts' }
  if (-not (Test-Path "$env:USERPROFILE\.anyowl")) { throw 'what the person chose is gone' }
}
if ($failed) { exit 1 }
