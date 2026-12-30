# Installs the .msi on a computer that may be thrown away, as a person and as a company does, and removes it: pwsh test/msi.ps1 0.1.0
# dist/ holds this version. Where dist/newer/ holds 0.1.1, it is also brought up to date.
# With PRINT_PICTURES, what is on the screen is written into the log.
param([string]$version = '0.1.0')
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'this is for a computer that may be thrown away' }
$env:ANYOWL_NO_BROWSER = '1'
$failed = $false
$log = "$env:TEMP\msi.log"
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
function Step($name, $do) {
  try { $note = & $do; "ok   $name"; if ($note) { "     $($note -join "`n     ")" } } catch {
    $script:failed = $true; "NOT  ${name}: $_"; Picture "failed-$([Environment]::TickCount)"; if ($script:opened) { Stop-Process $script:opened -Force -ErrorAction SilentlyContinue }
    if (Test-Path $log) { Select-String -Path $log -Pattern 'return value 3|^Error|-- Error|ALLUSERS' -Context 3, 0 | Select-Object -Last 6 | Out-String -Width 220 }
  }
}
function Until($what, $do, $seconds = 40) {
  for ($i = 0; $i -lt $seconds * 4; $i++) { if (& $do) { return }; Start-Sleep -Milliseconds 250 }
  throw "not within $seconds seconds: $what"
}
function Picture($name) {
  if (-not $env:PRINT_PICTURES) { return }
  $b = [Windows.Forms.Screen]::PrimaryScreen.Bounds; $p = New-Object Drawing.Bitmap $b.Width, $b.Height
  [Drawing.Graphics]::FromImage($p).CopyFromScreen(0, 0, 0, 0, $p.Size)
  $m = New-Object IO.MemoryStream; $p.Save($m, [Drawing.Imaging.ImageFormat]::Png)
  [Convert]::ToBase64String($m.ToArray()) -split '(.{60000})' | Where-Object { $_ } | ForEach-Object { [Console]::Out.WriteLine("PICTURE msi-$name.png $_") }
}
# The window of the installer and its buttons, by the words on them.
Add-Type -Namespace Win -Name Dows -MemberDefinition @'
[DllImport("user32.dll", CharSet = CharSet.Unicode)] public static extern IntPtr FindWindowExW(IntPtr of, IntPtr after, string kind, string words);
[DllImport("user32.dll")] public static extern bool PostMessageW(IntPtr to, uint what, IntPtr a, IntPtr b);
'@
function Button($words) {
  $w = [Win.Dows]::FindWindowExW(0, 0, 'MsiDialogCloseClass', 'AnyOwl')
  if ($w -ne 0) { $b = [Win.Dows]::FindWindowExW($w, 0, 'Button', $words); if ($b -ne 0) { $b } }
}
function Press($words) { Until "the button `"$words`"" { Button $words }; [Win.Dows]::PostMessageW((Button $words), 0xF5, 0, 0) | Out-Null }
function Start-Msi { $p = Start-Process msiexec -PassThru -ArgumentList ($args + "/l*v `"$log`""); $null = $p.Handle; $script:opened = $p; $p }
function Wait-Msi($p) { # It must not wait for the AnyOwl that the installer starts.
  if (-not $p.WaitForExit(180000)) { throw 'msiexec does not end' }
  if ($p.ExitCode) { throw "msiexec ended with $($p.ExitCode): $((New-Object ComponentModel.Win32Exception $p.ExitCode).Message)" }
}
function Msi { Wait-Msi (Start-Msi @args) }

$as = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'x64' }
$file = "`"$PWD\dist\AnyOwl-$as.msi`""; $newer = if (Test-Path dist\newer) { "`"$PWD\dist\newer\AnyOwl-$as.msi`"" }
$mine = "$env:LOCALAPPDATA\Programs\AnyOwl"; $all = "$env:ProgramFiles\AnyOwl"
$list = 'Software\Microsoft\Windows\CurrentVersion\Uninstall\*'
function Listed { @('HKCU', 'HKLM' | ForEach-Object { Get-ItemProperty "${_}:\$list" -ErrorAction SilentlyContinue } | Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'AnyOwl' }) }
Add-Type -Namespace Win -Name Nt -MemberDefinition '[DllImport("ntdll.dll")] public static extern int NtSuspendProcess(IntPtr h);'
function Hang { Get-Process anyowlw | ForEach-Object { [Win.Nt]::NtSuspendProcess($_.Handle) | Out-Null } }
# As a virus scanner or a backup does: with Read others may still read the file, with None they may not.
function Hold($file, $share, $seconds) { # Gives the program that holds it.
  $held = "$env:TEMP\held"; Remove-Item $held -ErrorAction SilentlyContinue
  $by = Start-Process pwsh -PassThru -WindowStyle Hidden -ArgumentList "-NoProfile -Command `"`$f = [IO.File]::Open('$file', 'Open', 'Read', '$share'); Set-Content '$held' 1; Start-Sleep $seconds`""
  Until 'the file is held' { Test-Path $held }
  $by
}
function Running($here) { "$(& "$here\anyowl.exe" status 2>&1)" -match ' runs at ' -and (Get-Process anyowlw -ErrorAction SilentlyContinue | Where-Object Path -eq "$here\anyowlw.exe") }
function AtSignIn($root) { $k = Get-Item "${root}:\Software\Microsoft\Windows\CurrentVersion\Run" -ErrorAction SilentlyContinue; if ($k) { $k.GetValue('anyowl') } }
function Is($here, $root, $other, $is) {
  if ("$(& "$here\anyowl.exe" version)" -notmatch [regex]::Escape($is)) { throw "another version: $(& "$here\anyowl.exe" version)" }
  if ((AtSignIn $root) -ne "`"$here\anyowlw.exe`" run") { throw "at sign-in: $(AtSignIn $root)" }
  if (AtSignIn $other) { throw 'it starts twice' }
  $of = if ($root -eq 'HKLM') { 'Machine' } else { 'User' }
  if (([Environment]::GetEnvironmentVariable('PATH', $of) -split ';') -notcontains "$here\") { throw "not on the PATH of the $of" }
  if (@(Listed).Count -ne 1) { throw "Windows lists it $(@(Listed).Count) times" }
  $e = @(Listed)[0]; "$($e.DisplayName) $($e.DisplayVersion)"
}
function Gone($here, $root) {
  if (Get-Process anyowl* -ErrorAction SilentlyContinue) { throw 'it still runs' }
  if (Test-Path $here) { throw "left: $(Get-ChildItem $here)" }
  if ((AtSignIn $root) -or @(Listed).Count) { throw 'it is still in a list' }
  if (Test-Path "${root}:\Software\Classes\anyowl") { throw 'the button of websites is left' }
  if (-not (Test-Path "$env:USERPROFILE\.anyowl")) { throw 'what the person chose is gone' }
}

Step 'opened, it asks one question, and "Only for me" installs it with nothing for everyone' {
  $p = Start-Msi /i $file
  Until 'the question' { Button 'For &everyone on this computer' }
  Start-Sleep 1; Picture question
  Press 'Only for &me'; Start-Sleep -Milliseconds 700; Picture going
  Wait-Msi $p
  Until 'it runs' { Running $mine }
  Is $mine HKCU HKLM $version
}
Step 'opens from the Start menu, and from a website' {
  & "$mine\anyowl.exe" stop
  Start-Process "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\AnyOwl.lnk"
  Until 'it runs' { Running $mine }
  & "$mine\anyowl.exe" stop
  Start-Process 'anyowl://open'
  Until 'it runs' { Running $mine }
}
Step 'opened again, it says that it is there' {
  $p = Start-Msi /i $file
  Until 'the words' { Button '&Remove AnyOwl' }
  Start-Sleep 1; Picture there
  Press Close
  if (-not $p.WaitForExit(30000)) { throw 'it does not close' }
  if (-not (Running $mine)) { throw 'it no longer runs' }
}
if ($newer) {
  Step 'when a newer one cannot be installed, the old one is still there, and goes on' {
    $by = Hold "$mine\LICENSE" None 300
    $p = Start-Msi /i $newer /qn
    try { if (-not $p.WaitForExit(180000) -or $p.ExitCode -ne 1603) { throw "it ended with $($p.ExitCode)" } } finally { Stop-Process $by.Id }
    $since = Get-Date; Until 'the old one runs' { Running $mine } 60
    "it goes on after $([int]((Get-Date) - $since).TotalSeconds) seconds"
    Is $mine HKCU HKLM $version
  }
  Step 'a newer one is opened while the old one hangs: it asks nothing, and only the new one runs' {
    $was = (Get-Process anyowlw).Id; Hang
    Msi /i $newer
    if (Get-Process -Id $was -ErrorAction SilentlyContinue) { throw 'the old one still runs' }
    Until 'it runs' { Running $mine }
    Is $mine HKCU HKLM '0.1.1'
  }
  Step 'an older one says that it is older' {
    $p = Start-Msi /i $file /qn
    if (-not $p.WaitForExit(60000) -or $p.ExitCode -ne 1603) { throw "it ended with $($p.ExitCode)" }
    Is $mine HKCU HKLM '0.1.1'
  }
}
if ($newer) {
  Step 'the line for PowerShell brings it up to date, though it does not listen and another program holds its files, and says each step' {
    Msi /x @(Listed)[0].PSChildName /qn; Msi /i $file /qn; Until 'it runs' { Running $mine }
    Set-Content dist\newer\SHA256SUMS "$((Get-FileHash "dist\newer\AnyOwl-$as.msi").Hash.ToLower())  AnyOwl-$as.msi"
    Hang; $null = Hold "$mine\anyowl.exe" Read 25
    $env:ANYOWL_FROM = "$PWD\dist\newer"
    $said = powershell -NoProfile -ExecutionPolicy Bypass -Command 'Get-Content -Raw install.ps1 | iex' 2>&1 | ForEach-Object { "$_".Trim() } | Where-Object { $_ }
    Remove-Item Env:ANYOWL_FROM
    if ($LASTEXITCODE -or $said -notcontains "ok  AnyOwl $version is now AnyOwl 0.1.1.") { throw ($said -join "`n") }
    Until 'it runs' { Running $mine }
    Is $mine HKCU HKLM '0.1.1'
    $said
  }
}
Step 'is removed under Apps while it runs, and keeps what the person chose' {
  $line = @(Listed)[0].UninstallString -replace '^MsiExec.exe\s*' -replace '/I', '/X'
  Msi $line /qn
  Gone $mine HKCU
}
Step 'in silence it is only for this person, and runs' { Msi /i $file /qn; Until 'it runs' { Running $mine }; Is $mine HKCU HKLM $version }
Step 'is removed by its own command' { & "$mine\anyowl.exe" uninstall; Until 'it is gone' { -not (Test-Path $mine) }; Until 'it is off the list' { -not @(Listed).Count }; Gone $mine HKCU }
Step '"For everyone on this computer" installs it for everyone' {
  $p = Start-Msi /i $file
  Press 'For &everyone on this computer'
  Wait-Msi $p
  Until 'it runs' { Running $all }
  Is $all HKLM HKCU $version
}
if ($newer) { Step 'a newer one is opened, and stays for everyone' { Msi /i $newer; Until 'it runs' { Running $all }; Is $all HKLM HKCU '0.1.1' } }
Step 'is removed for everyone while it runs' { Msi /x @(Listed)[0].PSChildName /qn; Gone $all HKLM }
Step 'a company installs it for everyone in silence, and nothing runs yet' {
  Msi /i $file ALLUSERS=1 /qn
  Is $all HKLM HKCU $version
  Start-Sleep 3; if (Get-Process anyowl*) { throw 'it runs already' }
  Msi /x @(Listed)[0].PSChildName /qn; Gone $all HKLM
}
Step 'somebody who is no administrator installs it, uses it and removes it' {
  # Windows Server lets only administrators install a .msi. A computer that people use has no such rule.
  $rule = 'HKLM:\Software\Policies\Microsoft\Windows\Installer'; New-Item -Force $rule | New-ItemProperty -Name DisableMSI -Value 0 | Out-Null
  $word = "aB1!$([Guid]::NewGuid())"; $who = '王小明'
  New-LocalUser $who -Password (ConvertTo-SecureString $word -AsPlainText -Force) | Out-Null
  Add-LocalGroupMember -SID S-1-5-32-545 -Member $who
  New-Item -ItemType Directory -Force C:\shared | Out-Null; icacls C:\shared /grant "${who}:(OI)(CI)F" | Out-Null
  Copy-Item "dist\AnyOwl-$as.msi" C:\shared\a.msi
  @'
# This was started with the surroundings of the one who made the account.
$env:USERPROFILE = 'C:\Users\王小明'; $env:LOCALAPPDATA = "$env:USERPROFILE\AppData\Local"; $env:APPDATA = "$env:USERPROFILE\AppData\Roaming"; $env:TEMP = $env:TMP = "$env:LOCALAPPDATA\Temp"
$env:ANYOWL_NO_BROWSER = '1'
"administrator: $(([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator))"
$p = Start-Process msiexec -PassThru -Wait:$false -ArgumentList '/i C:\shared\a.msi /qn /l*v C:\shared\log.txt'; $null = $p.Handle; $p.WaitForExit(); "installed: $($p.ExitCode)"
if ($p.ExitCode) { exit }
$owl = "$env:LOCALAPPDATA\Programs\AnyOwl\anyowl.exe"
for ($i = 0; $i -lt 60 -and "$(& $owl status 2>&1)" -notmatch ' runs at '; $i++) { Start-Sleep -Milliseconds 500 }
"runs: $("$(& $owl status 2>&1)" -match ' runs at ')"
"listed: $(@('HKCU', 'HKLM' | ForEach-Object { Get-ItemProperty "${_}:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*" -ErrorAction SilentlyContinue | Where-Object DisplayName -eq 'AnyOwl' }).Count)"
$p = Start-Process msiexec -PassThru -ArgumentList '/x C:\shared\a.msi /qn'; $null = $p.Handle; $p.WaitForExit(); "removed: $($p.ExitCode) $(-not (Test-Path $owl))"
'@ | Set-Content -Encoding utf8BOM C:\shared\do.ps1
  $as = New-Object Management.Automation.PSCredential $who, (ConvertTo-SecureString $word -AsPlainText -Force)
  $p = Start-Process powershell -Credential $as -LoadUserProfile -WorkingDirectory C:\shared -PassThru -ArgumentList '-NoProfile -ExecutionPolicy Bypass -Command "C:\shared\do.ps1 *> C:\shared\said.txt"'
  $null = $p.Handle; if (-not $p.WaitForExit(180000)) { Picture guest; throw 'it does not end' }
  $said = (Get-Content C:\shared\said.txt | Out-String).Trim() -replace '\r'
  if ($said -ne "administrator: False`ninstalled: 0`nruns: True`nlisted: 1`nremoved: 0 True") { throw "$said`n$(Get-Content C:\shared\log.txt -ErrorAction SilentlyContinue | Select-Object -Last 40 | Out-String -Width 250)" }
  $said -split "`n"
}
if ($failed) { exit 1 }
