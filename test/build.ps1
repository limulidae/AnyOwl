# The line that gets the code, builds it and puts it in the place of your AnyOwl: pwsh test/build.ps1 <all | bare | none>, on a computer that
# may be thrown away. dist/ holds AnyOwl-*.msi of 0.1.1 as it is out, and dist/newer/ one of 9.9.9.
param([string]$what = 'all')
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'this is for a computer that may be thrown away' }
$failed = $false
function Step($name, $do) {
  $began = Get-Date
  try { $note = & $do; "ok   $name ($([int]((Get-Date) - $began).TotalSeconds) s)" } catch { $script:failed = $true; $note = $null; "NOT  ${name}: $_"; State }
  if ($note) { "     $($note -join "`n     ")" }
}
function Until($what, $do, $seconds = 40) { for ($i = 0; $i -lt $seconds * 4; $i++) { if (& $do) { return }; Start-Sleep -Milliseconds 250 }; throw "not within $seconds seconds: $what" }
$as = if ([Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Machine') -eq 'ARM64') { 'arm64' } else { 'x64' }
$out = "`"$PWD\dist\AnyOwl-$as.msi`""; $newer = "`"$PWD\dist\newer\AnyOwl-$as.msi`""
$mine = "$env:LOCALAPPDATA\Programs\AnyOwl"; $owl = "$mine\anyowl.exe"; $code = "$env:USERPROFILE\AnyOwl"
$env:ANYOWL_NO_BROWSER = '1'
function Msi { $p = Start-Process msiexec -PassThru -ArgumentList ($args + '/norestart' + '/qn'); $null = $p.Handle; if (-not $p.WaitForExit(120000)) { throw 'msiexec does not end' }; if ($p.ExitCode) { throw "msiexec ended with $($p.ExitCode)" } }
function Listed { @('HKCU', 'HKLM' | ForEach-Object { Get-ItemProperty "${_}:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*" -ErrorAction SilentlyContinue } | Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'AnyOwl' }) }
function Ask-It { $ErrorActionPreference = 'Continue'; "$(& $owl @args 2>&1)" }
function Paths { @([Environment]::GetEnvironmentVariable('PATH', 'User') -split ';' | Where-Object { $_ -match 'AnyOwl' }) }
function State { "       $(if (Test-Path $owl) { Ask-It version; Ask-It status })"; Listed | ForEach-Object { "       listed: $($_.DisplayVersion)" }; "       PATH: $(Paths)"; "       there: $(Get-ChildItem $mine -ErrorAction SilentlyContinue | ForEach-Object Name)" }
# As a person pastes it: in the PowerShell that comes with Windows.
function Line { $script:said = powershell -NoProfile -ExecutionPolicy Bypass -Command 'Get-Content -Raw build.ps1 | iex; exit $LASTEXITCODE' 2>&1 | ForEach-Object { "$_".Trim() } | Where-Object { $_ }; if ($LASTEXITCODE) { throw ($said -join "`n") }; $said }
function Refused($words) { try { $null = Line } catch { if ("$_" -match $words) { return "$_" }; throw }; throw "it went through: $said" }
function Is($version, $lines) {
  Until 'it runs' { (Ask-It status) -match "AnyOwl $([regex]::Escape($version)) runs at " }
  if ((Get-Item HKCU:\Software\Microsoft\Windows\CurrentVersion\Run).GetValue('anyowl') -ne "`"$mine\anyowlw.exe`" run") { throw 'it does not start at sign-in, or another one does' }
  if (@(Listed).Count -ne $lines) { throw "Windows lists it $(@(Listed).Count) times" }
  if (@(Get-Process anyowlw).Count -ne 1) { throw 'there is not one that runs' }
  if (@(Paths).Count -ne 1) { throw "on the PATH: $(Paths)" }
  if ("$(Get-ChildItem $mine | ForEach-Object Name)" -ne 'anyowl.exe anyowlw.exe LICENSE') { throw "in its folder: $(Get-ChildItem $mine)" }
}
function Page { $page = "$(& $owl page)" -replace '\s.*' -split '/#ticket='; $script:base = $page[0]; $script:head = @{ 'Content-Type' = 'application/json' }; $head['X-Page-Key'] = (Invoke-RestMethod "$base/ui/enter" -Method Post -Headers $head -Body (@{ ticket = $page[1] } | ConvertTo-Json)).key }
# A place that the code comes from, with the code that is tried, and one more change when that is asked for.
$env:ANYOWL_REPO = "$env:TEMP\origin"
git clone -q . "$env:TEMP\origin"; if ($LASTEXITCODE) { throw 'no origin' }
git -C $env:ANYOWL_REPO checkout -q -B main; git -C $env:ANYOWL_REPO config user.name test; git -C $env:ANYOWL_REPO config user.email test@example.com
function Change($file, $text) { Add-Content "$env:ANYOWL_REPO\$file" $text; git -C $env:ANYOWL_REPO add -A; git -C $env:ANYOWL_REPO commit -q -m "A change of $file" }
function Newest { $env:TZ = $null; "code-$(git -C $env:ANYOWL_REPO log -1 --format=%cd --date=format-local:%Y-%m-%d-%H%M)-$(git -C $env:ANYOWL_REPO log -1 --format=%h --abbrev=7)" }

if ($what -eq 'all') {
  Step 'over the .msi that is out' {
    Msi /i $out; Until 'it runs' { (Ask-It status) -match ' runs at ' }
    Page; Invoke-RestMethod "$base/ui/settings" -Method Patch -Headers $head -Body '{"paused":true}' | Out-Null
    Line; Is (Newest) 1
  }
  Step 'what the person chose is still there, and the page offers no older version' {
    Page; $s = Invoke-RestMethod "$base/ui/state?rev=-1" -Headers $head
    if (-not $s.settings.paused) { throw 'what the person chose is gone' }
    Invoke-RestMethod "$base/ui/adapters" -Method Post -Headers $head -Body '{}' | Out-Null; Start-Sleep 5
    $s = Invoke-RestMethod "$base/ui/state?rev=-1" -Headers $head
    if ($s.renew) { throw "it offers $($s.renew | ConvertTo-Json)" }
    $s.version
  }
  Step 'again, after a change' { Change main.go '// one more'; Line; Is (Newest) 1 }
  Step 'again, with nothing new: it does nothing' {
    $was = (Get-Process anyowlw).Id; $said = Line
    if ($said -notmatch 'Already on the newest code') { throw "it built again: $said" }
    if ((Get-Process anyowlw).Id -ne $was) { throw 'it started again' }
    Is (Newest) 1; $said
  }
  Step 'again, from the folder with the code' { Change main.go '// two more'; powershell -NoProfile -ExecutionPolicy Bypass -File "$code\build.ps1"; if ($LASTEXITCODE) { throw 'it did not work' }; Is (Newest) 1 }
  Step 'the line that installs brings back the version that is out' {
    [IO.File]::WriteAllText("$PWD\dist\SHA256SUMS", "$((Get-FileHash "dist\AnyOwl-$as.msi").Hash.ToLower())  AnyOwl-$as.msi`n")
    $env:ANYOWL_FROM = "$PWD\dist"
    $said = powershell -NoProfile -ExecutionPolicy Bypass -Command 'Get-Content -Raw install.ps1 | iex' 2>&1 | ForEach-Object { "$_".Trim() } | Where-Object { $_ }
    Remove-Item Env:ANYOWL_FROM
    if ($LASTEXITCODE) { throw ($said -join "`n") }
    Is '0.1.1' 1; $said
    $null = Line; Is (Newest) 1
  }
  Step 'with changes of their own that do not stand in the way, they stay' { Add-Content "$code\README.md" 'mine'; Change main.go '// three more'; Line; Is "$(Newest)+" 1; if ((Get-Content "$code\README.md")[-1] -ne 'mine') { throw 'they are gone' } }
  Step 'with changes of their own that stand in the way, it stops, and they stay' {
    $was = Ask-It version; Change README.md 'theirs'
    Refused 'changes of your own'
    if ((Get-Content "$code\README.md")[-1] -ne 'mine') { throw 'they are gone' }
    if ((Ask-It version) -ne $was -or (Ask-It status) -notmatch ' runs at ') { throw 'the one that ran is gone' }
    git -C $code checkout -q -- README.md
  }
  Step 'code that cannot be built changes nothing' {
    $was = Ask-It version; Change main.go 'this is no code'
    Refused 'could not be built'
    if ((Ask-It version) -ne $was -or (Ask-It status) -notmatch ' runs at ') { throw 'the one that ran is gone' }
    git -C $env:ANYOWL_REPO revert --no-edit HEAD | Out-Null
  }
  Step 'code that is built and does not start: the one from before goes on' {
    $was = Ask-It version; $text = Get-Content -Raw "$env:ANYOWL_REPO\main.go"
    [IO.File]::WriteAllText("$env:ANYOWL_REPO\main.go", $text.Replace("func run() error {", "func run() error {`n`tos.Exit(3)")); git -C $env:ANYOWL_REPO commit -qam 'It does not start'
    Refused 'from before goes on'
    Until 'the one from before runs' { (Ask-It status) -match ' runs at ' }
    if ((Ask-It version) -ne $was) { throw 'it is another one' }
    git -C $env:ANYOWL_REPO revert --no-edit HEAD | Out-Null
  }
  Step 'a newer .msi installs over it' { Msi /i $newer; Is '9.9.9' 1 }
  Step 'and it over that one, and then it is removed under Apps' {
    Line; Is (Newest) 1
    Msi /x @(Listed)[0].PSChildName
    if ((Test-Path $mine) -or @(Listed).Count -or (Get-Process anyowl* -ErrorAction SilentlyContinue)) { throw 'something is left' }
  }
  Step 'where no AnyOwl is' { Line; Is (Newest) 0; if ((Get-Item HKCU:\Software\Classes\anyowl\shell\open\command).GetValue('') -notlike "`"$mine\anyowlw.exe`"*") { throw 'websites do not open it' } }
  Step 'and then a .msi: there is one' { Msi /i $newer; Is '9.9.9' 1 }
}
# Neither Git nor Go is on this computer.
function Forget-Both {
  foreach ($of in 'Machine', 'User') { [Environment]::SetEnvironmentVariable('Path', (([Environment]::GetEnvironmentVariable('Path', $of) -split ';' | Where-Object { $_ -and -not (Test-Path "$_\git.exe") -and -not (Test-Path "$_\go.exe") }) -join ';'), $of) }
  $env:Path = ($env:Path -split ';' | Where-Object { $_ -and -not (Test-Path "$_\git.exe") -and -not (Test-Path "$_\go.exe") }) -join ';'
  Get-ChildItem "$env:ProgramFiles\Git\unins*.exe" | Select-Object -First 1 | ForEach-Object { Start-Process $_.FullName -Wait -ArgumentList '/VERYSILENT /NORESTART /SUPPRESSMSGBOXES' }
  if ((Get-Command git, go -CommandType Application -ErrorAction SilentlyContinue)) { throw 'they are still there' }
}
if ($what -eq 'bare') {
  Remove-Item Env:ANYOWL_REPO, Env:GOTOOLCHAIN -ErrorAction SilentlyContinue
  Step 'without Git and Go, WinGet brings them, and it goes on in the same run: the line and the code as they are out' {
    Msi /i $out; Forget-Both
    $line = [regex]::Match((Get-Content -Raw INSTALL.md), 'irm \S+/build\.ps1 \| iex').Value
    $said = powershell -NoProfile -ExecutionPolicy Bypass -Command "$line; exit `$LASTEXITCODE" 2>&1 | ForEach-Object { "$_".Trim() } | Where-Object { $_ -match '\w{3}' }
    if ($LASTEXITCODE) { throw ($said -join "`n") }
    $env:ANYOWL_REPO = $code; $env:Path += ";$env:ProgramFiles\Git\cmd"
    Is (Newest) 1; $said
  }
}
if ($what -eq 'none') {
  Step 'without Git and without WinGet it says what to do, and the AnyOwl that runs goes on' {
    Msi /i $out; Until 'it runs' { (Ask-It status) -match ' runs at ' }; Forget-Both
    $env:Path = ($env:Path -split ';' | Where-Object { $_ -and -not (Test-Path "$_\winget.exe") }) -join ';'
    Refused 'Install Git from'
    if ((Ask-It status) -notmatch 'AnyOwl 0\.1\.1 runs at ') { throw 'it does not run' }
  }
}
if ($failed) { exit 1 }
