# What happens on Windows when AnyOwl comes in one way and then in another: pwsh test/ways.ps1 <what>
# dist/old and dist/new hold the .msi of two versions, dist/store the package for the Store of the newer one.
param([string]$what = 'mix')
$ErrorActionPreference = 'Stop'
Import-Module Appx -UseWindowsPowerShell -WarningAction SilentlyContinue
if (-not $env:CI) { throw 'this is for a computer that may be thrown away' }
Add-Type -AssemblyName System.Windows.Forms, System.Drawing
$as = if ([Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Machine') -eq 'ARM64') { 'arm64' } else { 'x64' }
$old = "$PWD\dist\old\AnyOwl-$as.msi"; $new = "$PWD\dist\new\AnyOwl-$as.msi"
$mine = "$env:LOCALAPPDATA\Programs\AnyOwl"; $all = "$env:ProgramFiles\AnyOwl"
$alias = "$env:LOCALAPPDATA\Microsoft\WindowsApps\anyowl.exe"
$list = 'Software\Microsoft\Windows\CurrentVersion\Uninstall\*'
function Picture($name) {
  $b = [Windows.Forms.Screen]::PrimaryScreen.Bounds; $p = New-Object Drawing.Bitmap $b.Width, $b.Height
  [Drawing.Graphics]::FromImage($p).CopyFromScreen(0, 0, 0, 0, $p.Size)
  $m = New-Object IO.MemoryStream; $p.Save($m, [Drawing.Imaging.ImageFormat]::Png)
  [Convert]::ToBase64String($m.ToArray()) -split '(.{60000})' | Where-Object { $_ } | ForEach-Object { [Console]::Out.WriteLine("PICTURE $what-$name.png $_") }
}
function Msi { $p = Start-Process msiexec -PassThru -ArgumentList ($args + '/norestart' + "/l*v `"$env:TEMP\msi.log`""); $null = $p.Handle; if (-not $p.WaitForExit(120000)) { Picture 'stuck'; 'msiexec DOES NOT END'; $p.Kill() } else { "msiexec $args : $($p.ExitCode)" } }
function Listed { @('HKCU', 'HKLM' | ForEach-Object { Get-ItemProperty "${_}:\$list" -ErrorAction SilentlyContinue } | Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'AnyOwl' }) }
function State($title) {
  Start-Sleep 4
  "== $title"
  foreach ($l in Listed) { "   listed: $($l.DisplayVersion) $($l.PSChildName) $($l.PSPath -replace '.*::(HKEY_\w+).*', '$1')" }
  $pk = Get-AppxPackage *AnyOwl*; if ($pk) { "   package: $($pk.PackageFullName)" }
  foreach ($r in 'HKCU', 'HKLM') {
    $k = Get-Item "${r}:\Software\Microsoft\Windows\CurrentVersion\Run" -ErrorAction SilentlyContinue; if ($k -and $k.GetValue('anyowl')) { "   sign-in ${r}: $($k.GetValue('anyowl'))" }
    if (Test-Path "${r}:\Software\Classes\anyowl\shell\open\command") { "   button ${r}: $((Get-Item "${r}:\Software\Classes\anyowl\shell\open\command").GetValue(''))" }
    if (Test-Path "${r}:\Software\AnyOwl") { "   ${r}\Software\AnyOwl: $((Get-Item "${r}:\Software\AnyOwl").GetValueNames() -join ' ')" }
  }
  Get-Process anyowl* -ErrorAction SilentlyContinue | ForEach-Object { "   runs: $($_.Id) $($_.Path)" }
  $ErrorActionPreference = 'Continue'
  foreach ($e in "$mine\anyowl.exe", "$all\anyowl.exe", $alias) { if (Test-Path $e) { "   there: $e = $(& $e version 2>&1) / $(@(& $e status 2>&1)[0])" } }
  if (Test-Path "$env:LOCALAPPDATA\Packages\AnyOwl*") { "   Packages: $((Get-ChildItem "$env:LOCALAPPDATA\Packages\AnyOwl*").Name)" }
  if (Test-Path "$env:LOCALAPPDATA\Microsoft\WindowsApps\AnyOwl*") { "   WindowsApps: $((Get-ChildItem "$env:LOCALAPPDATA\Microsoft\WindowsApps\AnyOwl*").Name)" }
  Get-ChildItem "$env:APPDATA\Microsoft\Windows\Start Menu\Programs", "$env:ProgramData\Microsoft\Windows\Start Menu\Programs" -Recurse -Filter '*nyOwl*' | ForEach-Object { "   menu: $($_.FullName)" }
  foreach ($t in 'User', 'Machine') { [Environment]::GetEnvironmentVariable('PATH', $t) -split ';' | Where-Object { $_ -match 'AnyOwl' } | ForEach-Object { "   PATH ${t}: $_" } }
  if (Test-Path "$env:USERPROFILE\.anyowl") { "   .anyowl: $((Get-ChildItem "$env:USERPROFILE\.anyowl" -Force | ForEach-Object Name) -join ' ')" }
}
function Clean {
  foreach ($l in Listed) { if ($l.PSChildName -like '{*') { Msi /x $l.PSChildName /qn } else { Remove-Item $l.PSPath } }
  Get-AppxPackage *AnyOwl* | ForEach-Object { Remove-AppxPackage $_.PackageFullName }
  Start-Sleep 3
  Get-Process anyowl* -ErrorAction SilentlyContinue | Stop-Process -Force
  Start-Sleep 1
  Remove-Item -Recurse -Force "$env:USERPROFILE\.anyowl", $mine -ErrorAction SilentlyContinue
}
function One-Line($from) { $env:ANYOWL_FROM = $from; $said = powershell -NoProfile -ExecutionPolicy Bypass -Command "Get-Content -Raw install.ps1 | iex" 2>&1; "install.ps1 from ${from}: $LASTEXITCODE $($said | Out-String)".Trim() }
function Store { Add-AppxPackage "$PWD\dist\store\it.msixbundle"; 'the package of the Store is in' }
function Open-Store { Start-Process "shell:AppsFolder\$((Get-AppxPackage *AnyOwl*).PackageFamilyName)!AnyOwl" }
$env:ANYOWL_NO_BROWSER = '1'
(Get-CimInstance Win32_OperatingSystem).Caption + ' ' + [Environment]::OSVersion.Version

if ($what -eq 'mix') {
  $cert = New-SelfSignedCertificate -Type Custom -Subject 'CN=AnyOwl Test' -KeyUsage DigitalSignature -CertStoreLocation Cert:\CurrentUser\My -TextExtension '2.5.29.37={text}1.3.6.1.5.5.7.3.3', '2.5.29.19={text}'
  Export-Certificate -Cert $cert -FilePath "$env:TEMP\test.cer" | Out-Null
  Import-Certificate -FilePath "$env:TEMP\test.cer" -CertStoreLocation Cert:\LocalMachine\TrustedPeople | Out-Null
  $sign = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\10.*\x64\signtool.exe" | Sort-Object { [version]$_.Directory.Parent.Name } | Select-Object -Last 1
  Copy-Item (Get-ChildItem dist\store\*.msixbundle)[0].FullName dist\store\it.msixbundle
  & $sign.FullName sign /fd SHA256 /sha1 $cert.Thumbprint dist\store\it.msixbundle | Out-Null

  '#### 1 the old one only for me, then the new one for everyone in silence'
  Msi /i "`"$old`"" /qn; State 'old, only for me'
  Msi /i "`"$new`"" ALLUSERS=1 /qn; State 'and new, for everyone'
  & "$mine\anyowl.exe" uninstall; State 'mine is removed by its command'
  Clean
  '#### 2 for everyone, then only for me in silence'
  Msi /i "`"$old`"" ALLUSERS=1 /qb-!; State 'old, for everyone'
  Msi /i "`"$new`"" /qn; State 'and new, only for me'
  Clean
  '#### 3 for everyone, then install.ps1'
  Msi /i "`"$old`"" ALLUSERS=1 /qb-!
  One-Line "$PWD\dist\new"; State 'and install.ps1'
  Clean
  '#### 4 only for me, then the Store'
  Msi /i "`"$old`"" /qn; State 'old, only for me'
  Store; State 'and the package'
  Open-Store; State 'the package is opened'
  & "$mine\anyowl.exe" stop; Open-Store; State 'stopped and the package is opened'
  Start-Process 'anyowl://open'; Start-Sleep 5; Picture 'button-with-two'; State 'the button'
  Msi /x @(Listed)[0].PSChildName /qn; State 'the .msi is removed'
  Clean
  '#### 5 the Store, then the .msi, and install.ps1'
  Store; Open-Store; State 'the package'
  Msi /i "`"$new`"" /qn; State 'and the .msi'
  One-Line "$PWD\dist\new"; State 'and install.ps1'
  Get-AppxPackage *AnyOwl* | ForEach-Object { Remove-AppxPackage $_.PackageFullName }; Start-Sleep 60; State 'the package is removed (after 60 s)'
  Clean; State 'nothing is left'
}
if ($what -eq 'winget') {
  if (-not (Get-Command winget -ErrorAction SilentlyContinue)) {
    Install-Module Microsoft.WinGet.Client -Force -Scope CurrentUser; Repair-WinGetPackageManager -AllUsers
    $env:Path += ";$env:LOCALAPPDATA\Microsoft\WindowsApps"
  }
  winget --version
  $node = (Get-Command node).Source
  $give = Start-Process $node -PassThru -NoNewWindow -ArgumentList '-e', '"require(''http'').createServer((q,r)=>require(''fs'').createReadStream(''dist''+q.url).on(''error'',()=>r.writeHead(404).end()).pipe(r)).listen(8123,''127.0.0.1'')"'
  New-Item -Force HKCU:\Software\Microsoft\Windows\CurrentVersion\Policies\Associations | New-ItemProperty -Name LowRiskFileTypes -Value '.msi' | Out-Null
  function Ask { $p = Start-Process cmd -PassThru -WindowStyle Hidden -ArgumentList "/c winget.exe $args --disable-interactivity > `"$env:TEMP\said.txt`" 2>&1 < nul"; $null = $p.Handle; if (-not $p.WaitForExit(150000)) { Picture 'winget'; 'DOES NOT END' }; "winget $args : $($p.ExitCode)"; Get-Content "$env:TEMP\said.txt" | Where-Object { $_ -match '\w{3}' -and $_ -notmatch '[█▒]|^\s*\d+ .B|licensed to you|Microsoft is not' } | ForEach-Object { "   > $_" } }
  foreach ($v in 'old', 'new') { # make.sh takes the checksums of what lies in dist.
    Copy-Item "dist\$v\*.msi" dist; & "$env:ProgramFiles\Git\bin\bash.exe" pack/windows/winget/make.sh $(if ($v -eq 'old') { '0.1.0' } else { '0.1.1' }) "http://127.0.0.1:8123/$v"; Move-Item dist\winget "dist\winget-$v"
  }
  $c = New-SelfSignedCertificate -DnsName localhost -CertStoreLocation Cert:\LocalMachine\My
  Export-PfxCertificate -Cert $c -FilePath dist\t.pfx -Password (ConvertTo-SecureString test -AsPlainText -Force) | Out-Null
  Export-Certificate -Cert $c -FilePath dist\t.cer | Out-Null; Import-Certificate dist\t.cer -CertStoreLocation Cert:\LocalMachine\Root | Out-Null
  function Offer { if ($script:source) { Stop-Process $script:source -Force; Start-Sleep 1 }; $script:source = Start-Process $node -PassThru -NoNewWindow -RedirectStandardOutput "dist\asked-$($args.Count).txt" -ArgumentList (@('test/winget-source.mjs', '8443', 'dist/t.pfx') + $args); Start-Sleep 2 }
  Offer dist/winget-old
  Ask source remove --name msstore; Ask source remove --name winget
  Ask source add --name test --arg https://localhost:8443/api --type Microsoft.Rest --accept-source-agreements
  $yes = '--accept-package-agreements', '--accept-source-agreements'
  foreach ($scope in '', '--scope machine') {
    "#### 1 WinGet, and later WinGet again: $scope"
    Offer dist/winget-old
    Ask install limulidae.AnyOwl $scope @yes; Ask list limulidae.AnyOwl; State 'old by WinGet'
    Offer dist/winget-old dist/winget-new
    Ask upgrade; Ask upgrade limulidae.AnyOwl @yes; State 'updated by WinGet'
    Ask uninstall limulidae.AnyOwl; State 'taken out by WinGet'
    Clean
  }
  foreach ($as in '/qn', 'ALLUSERS=1 /qb-!') {
    "#### 2 the .msi by hand, and later WinGet: $as"
    Msi /i "`"$old`"" $as; Ask list; Ask install limulidae.AnyOwl @yes; State 'installed by WinGet'
    Clean
    Msi /i "`"$old`"" $as; Ask upgrade --all @yes; State 'everything updated by WinGet'
    Clean
  }
  State 'nothing is left'
  Get-Content dist\asked-2.txt | Select-Object -First 20
  Stop-Process $give, $source -Force
}
if ($what -eq 'people') {
  $rule = 'HKLM:\Software\Policies\Microsoft\Windows\Installer'; New-Item -Force $rule | New-ItemProperty -Name DisableMSI -Value 0 | Out-Null
  New-Item -ItemType Directory -Force C:\shared | Out-Null
  Copy-Item install.ps1 C:\shared; Copy-Item -Recurse dist\old C:\shared; Copy-Item -Recurse dist\new C:\shared
  @'
$env:ANYOWL_NO_BROWSER = '1'
$env:USERPROFILE = [Environment]::GetFolderPath('UserProfile'); $env:LOCALAPPDATA = "$env:USERPROFILE\AppData\Local"; $env:APPDATA = "$env:USERPROFILE\AppData\Roaming"
$env:TEMP = $env:TMP = "$env:LOCALAPPDATA\Temp"
"I am $(whoami), at $env:USERPROFILE, administrator: $(([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator))"
$owl = "$env:LOCALAPPDATA\Programs\AnyOwl\anyowl.exe"
function State { if (-not (Test-Path $owl)) { return "   NOT THERE: $owl" }; foreach ($r in 'HKCU', 'HKLM') { Get-ItemProperty "${r}:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*" -ErrorAction SilentlyContinue | Where-Object DisplayName -eq 'AnyOwl' | ForEach-Object { "   listed in ${r}: $($_.DisplayVersion)" } }; for ($i = 0; $i -lt 40 -and "$(& $owl status 2>&1)" -notmatch ' runs at '; $i++) { Start-Sleep -Milliseconds 500 }; "   $(@(& $owl status 2>&1)[0])"; "   sign-in: $((Get-Item HKCU:\Software\Microsoft\Windows\CurrentVersion\Run).GetValue('anyowl'))"; "   PATH: $((Get-Item HKCU:\Environment).GetValue('Path','','DoNotExpandEnvironmentNames'))"; "   menu: $(Test-Path "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\AnyOwl.lnk")" }
foreach ($v in 'old', 'new') { try { $env:ANYOWL_FROM = "C:\shared\$v"; Get-Content -Raw C:\shared\install.ps1 | Invoke-Expression; "install.ps1 ${v}: ok" } catch { "install.ps1 ${v}: $_" }; State }
Start-Process 'anyowl://open'; Start-Sleep 2; State
$said = & $owl uninstall --all 2>&1; "$said"
for ($i = 0; $i -lt 40 -and (Test-Path $owl); $i++) { Start-Sleep -Milliseconds 500 }
Start-Sleep 2
"left: program $(Test-Path (Split-Path $owl)), .anyowl $(Test-Path "$env:USERPROFILE\.anyowl"), Software\AnyOwl $(Test-Path HKCU:\Software\AnyOwl), button $(Test-Path HKCU:\Software\Classes\anyowl), sign-in $((Get-Item HKCU:\Software\Microsoft\Windows\CurrentVersion\Run).GetValue('anyowl')), PATH $((Get-Item HKCU:\Environment).GetValue('Path','','DoNotExpandEnvironmentNames')), runs $(@(Get-Process anyowl* | Where-Object { $_.Path -like "$env:LOCALAPPDATA*" }).Count)"
"temp: $((Get-ChildItem $env:TEMP -Filter '*nyOwl*' | ForEach-Object Name) -join ' ')"
'@ | Set-Content -Encoding utf8BOM C:\shared\do.ps1
  foreach ($who in '王小明', 'Ana María', "O'Neil & Co", '🦉 owl') {
    "#### $who"
    try {
      $word = ConvertTo-SecureString "aB1!$([Guid]::NewGuid())" -AsPlainText -Force
      New-LocalUser $who -Password $word | Out-Null; Add-LocalGroupMember -SID S-1-5-32-545 -Member $who
      icacls C:\shared /grant '*S-1-5-32-545:(OI)(CI)F' | Out-Null
      Remove-Item C:\shared\said.txt -ErrorAction SilentlyContinue
      $p = Start-Process powershell -Credential (New-Object Management.Automation.PSCredential ".\$who", $word) -LoadUserProfile -WorkingDirectory C:\shared -PassThru -ArgumentList '-NoProfile -ExecutionPolicy Bypass -Command "C:\shared\do.ps1 *>&1 | Out-File -Encoding utf8 -Width 400 C:\shared\said.txt"'
      $null = $p.Handle; if (-not $p.WaitForExit(120000)) { Picture 'people'; 'DOES NOT END'; $p.Kill() }
      [Console]::OutputEncoding = [Text.Encoding]::UTF8; Get-Content -Encoding utf8 C:\shared\said.txt
    } catch { "NOT $_" }
  }
}
if ($what -eq 'warnings') {
  Remove-Item Env:ANYOWL_NO_BROWSER
  Get-ItemProperty HKLM:\Software\Microsoft\Windows\CurrentVersion\Policies\System | Select-Object EnableLUA, ConsentPromptBehaviorAdmin, PromptOnSecureDesktop | Format-List | Out-String
  Get-ItemProperty HKLM:\Software\Microsoft\Windows\CurrentVersion\Explorer | Select-Object SmartScreenEnabled | Format-List | Out-String
  Get-ItemProperty HKLM:\Software\Policies\Microsoft\Windows\System -ErrorAction SilentlyContinue | Format-List | Out-String
  Get-ItemProperty HKLM:\SYSTEM\CurrentControlSet\Control\CI\Policy -ErrorAction SilentlyContinue | Format-List | Out-String
  Get-MpComputerStatus -ErrorAction SilentlyContinue | Select-Object RealTimeProtectionEnabled, SmartAppControlState, AMRunningMode | Format-List | Out-String
  Get-Process explorer, smartscreen -ErrorAction SilentlyContinue | Format-Table Id, Name, SessionId | Out-String
  Set-ItemProperty HKLM:\Software\Microsoft\Windows\CurrentVersion\Explorer SmartScreenEnabled Warn
  New-Item -Force HKLM:\Software\Policies\Microsoft\Windows\System | Out-Null
  Set-ItemProperty HKLM:\Software\Policies\Microsoft\Windows\System EnableSmartScreen 1 -Type DWord
  Set-ItemProperty HKLM:\Software\Policies\Microsoft\Windows\System ShellSmartScreenLevel Warn
  Remove-Item HKCU:\Software\Microsoft\Windows\CurrentVersion\Policies\Associations -Recurse -ErrorAction SilentlyContinue
  $got = "$env:USERPROFILE\Downloads\AnyOwl-$as.msi"; New-Item -Force -ItemType Directory (Split-Path $got) | Out-Null; Copy-Item $new $got
  Set-Content -Path $got -Stream Zone.Identifier -Value "[ZoneTransfer]`r`nZoneId=3`r`nReferrerUrl=https://github.com/limulidae/AnyOwl`r`nHostUrl=https://github.com/limulidae/AnyOwl/releases/latest/download/AnyOwl-$as.msi"
  New-Item -Force HKLM:\Software\Policies\Microsoft\Windows\OOBE | New-ItemProperty -Name DisablePrivacyExperience -Value 1 | Out-Null
  Get-Process WWAHost, UserOOBEBroker, CloudExperienceHost* -ErrorAction SilentlyContinue | Stop-Process -Force
  Start-Sleep 3
  Picture 'before'
  Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
  function Press($words) {
    foreach ($i in 1..40) {
      $e = [Windows.Automation.AutomationElement]::RootElement.FindFirst('Descendants', (New-Object Windows.Automation.PropertyCondition ([Windows.Automation.AutomationElement]::NameProperty), $words))
      if ($e) { try { $e.GetCurrentPattern([Windows.Automation.InvokePattern]::Pattern).Invoke(); return "pressed: $words" } catch { "cannot press ${words}: $_" } }
      Start-Sleep -Milliseconds 500
    }
    "NOT FOUND: $words"
  }
  Start-Process explorer.exe -ArgumentList "`"$got`""
  Start-Sleep 8; Picture '1-opened'
  Press 'More info'; Start-Sleep 2; Picture '2-more-info'
  Press 'Run anyway'; Start-Sleep 5; Picture '3-run-anyway'
  Press 'Only for me'; Start-Sleep 15; Picture '4-installed'
  State 'opened like a person'
  '#### the one line, with the warnings on'
  Clean
  irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
  Start-Sleep 10; Picture '5-one-line'
  State 'the one line'
}
if ($what -eq 'smart') { # Smart App Control: a new Windows 11 may refuse every program that Microsoft does not know.
  Set-ItemProperty HKLM:\SYSTEM\CurrentControlSet\Control\CI\Policy VerifiedAndReputablePolicyState 1 -Type DWord
  CiTool.exe -r -json | Out-String
  Start-Sleep 5
  Get-MpComputerStatus -ErrorAction SilentlyContinue | Select-Object SmartAppControlState | Format-List | Out-String
  Msi /i "`"$new`"" /qn; State 'with Smart App Control'
  Clean; '#### install.ps1'; powershell -NoProfile -ExecutionPolicy Bypass -Command "Get-Content -Raw install.ps1 | iex" 2>&1 | Out-String
  Picture 'smart'
  Get-WinEvent -LogName Microsoft-Windows-CodeIntegrity/Operational -MaxEvents 15 -ErrorAction SilentlyContinue | ForEach-Object { "$($_.Id) $("$($_.Message)" -replace '\s+', ' ')".PadRight(250).Substring(0, 250) }
}
if ($what -eq 'held') {
  function Line($script, $shell) { $env:ANYOWL_FROM = "$PWD\dist\new"; "--- $script in $shell"; & $shell -NoProfile -ExecutionPolicy Bypass -Command "Get-Content -Raw $script | iex" 2>&1 | Out-String; "ended with $LASTEXITCODE"; State 'then' }
  # Holds a file as a virus scanner or a backup does: nobody may write, move or delete it.
  function Hold($file, $share, $seconds) { $script:holder = Start-Process pwsh -PassThru -WindowStyle Hidden -ArgumentList "-NoProfile -Command `"`$f = [IO.File]::Open('$file', 'Open', 'Read', '$share'); Start-Sleep $seconds`"" }
  foreach ($script in 'install.ps1') {
    foreach ($case in @('LICENSE', 90), @('None', 90)) {
      $share = $case[0]; "#### $script, held by another program that shares $share, for $($case[1]) s"
      Msi /i "`"$old`"" /qn
      for ($i = 0; $i -lt 40 -and "$(& "$mine\anyowl.exe" status 2>&1)" -notmatch ' runs at '; $i++) { Start-Sleep -Milliseconds 500 }
      if ($share -eq 'None') { & "$mine\anyowl.exe" stop }; $file = if ($share -eq 'None') { 'anyowlw.exe' } else { 'LICENSE' }
      Hold "$mine\$file" None $case[1]; Start-Sleep 2
      $began = Get-Date; Line $script pwsh; "   $([int]((Get-Date) - $began).TotalSeconds) s"
      if (Test-Path "$env:TEMP\AnyOwl-install.log") { Select-String -Path "$env:TEMP\AnyOwl-install.log" -Pattern '1310|1306|in use|being held|^AnyOwl:' | Select-Object -First 6 | ForEach-Object { "   log: $($_.Line)" }; Remove-Item "$env:TEMP\AnyOwl-install.log" }
      Stop-Process $holder -Force -ErrorAction SilentlyContinue; Start-Sleep 1; Clean
    }
  }
}
if ($what -eq 'line') { # The line for PowerShell in a window, from the address that people use.
  Remove-Item Env:ANYOWL_NO_BROWSER
  Msi /i "`"$old`"" /qn; Start-Sleep 3
  foreach ($shell in 'powershell', 'pwsh') {
    Start-Process cmd -ArgumentList "/c start `"$shell`" /max $shell -NoProfile -NoExit -ExecutionPolicy Bypass -Command `"irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex`""
    foreach ($i in 1..12) { Start-Sleep -Milliseconds 700; if ($i -in 3, 5) { Picture "$shell-$i" } }
    for ($i = 0; $i -lt 50 -and -not (Get-Process msedge -ErrorAction SilentlyContinue); $i++) { Start-Sleep -Milliseconds 500 }
    Start-Sleep 3; Get-Process msedge -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep 1; Picture "$shell-end"
    State $shell
  }
}
if ($what -eq 'log') { # The newest code over the version that is out, with what Windows wrote down.
  Copy-Item $new "$env:TEMP\was.msi"; $new = "$env:TEMP\was.msi"
  $env:TARGETS = 'windows/' + @{ x64 = 'amd64'; arm64 = 'arm64' }[$as]
  & "$env:ProgramFiles\Git\bin\bash.exe" pack/build.sh 9.9.9 | Select-Object -Last 2; pwsh pack/windows/msi/make.ps1 9.9.9 | Select-Object -Last 3
  $next = "$PWD\dist\AnyOwl-$as.msi"
  Msi /i "`"$new`"" /qn; Start-Sleep 3
  Msi /i "`"$next`"" /qn
  Clean
  Msi /i "`"$new`"" ALLUSERS=1 /qb-!; Start-Sleep 2; Msi /i "`"$next`"" /qn; State 'for everyone, and then in silence without saying for whom'
  Get-Content "$env:TEMP\msi.log" | Select-String -Pattern 'ALLUSERS|EVERYONES|MSIINSTALLPERUSER|FindRelated|WIX_UPGRADE|-- |1925|Privileged' | Select-Object -First 50 | Out-String -Width 240
  State 'then'
  Clean
}
if ($what -eq 'former') { # The setup that AnyOwl had before the .msi, and only its owner ever ran: then what is out, and then the newest code.
  $env:ANYOWL_NO_BROWSER = '1'
  $sh = "$env:ProgramFiles\Git\bin\bash.exe"; $env:TARGETS = 'windows/' + @{ x64 = 'amd64'; arm64 = 'arm64' }[$as]
  Copy-Item $new "$env:TEMP\was.msi"; $new = "$env:TEMP\was.msi"
  git worktree add -q "$env:TEMP\former" 64e415b35e7b4537de6f5f8306e98076799303a7
  Push-Location "$env:TEMP\former"; & $sh pack/build.sh 0.1.0-test | Select-Object -Last 2; Pop-Location
  $setup = "$env:TEMP\former\dist\AnyOwl-Setup$(if ($as -eq 'arm64') { '-arm64' }).exe"
  & $sh pack/build.sh 9.9.9 | Select-Object -Last 2; pwsh pack/windows/msi/make.ps1 9.9.9 | Select-Object -Last 1
  $next = "$PWD\dist\AnyOwl-$as.msi"
  function Setup { $p = Start-Process $setup -PassThru; $null = $p.WaitForExit(60000) }
  function Lines { "   lines: $(Listed | ForEach-Object { "$($_.DisplayVersion) [$($_.UninstallString)]" })"; "   Start menu: $(Get-ChildItem "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\AnyOwl*" | ForEach-Object Name)"; "   PATH: $([Environment]::GetEnvironmentVariable('PATH', 'User') -split ';' | Where-Object { $_ -match 'owl' })" }
  '#### 1 the former setup, then 0.1.1, then the newest'
  Setup; State 'the former setup'; Lines
  Msi /i "`"$new`"" /qn; State 'and 0.1.1'; Lines
  Msi /i "`"$next`"" /qn; State 'and the newest'; Lines
  Clean
  '#### 2 0.1.1, then the former setup, then the newest'
  Msi /i "`"$new`"" /qn; Setup; State 'both'; Lines
  Msi /i "`"$next`"" /qn; State 'and the newest'; Lines
  Clean
  '#### 3 the former setup, then the newest for everyone'
  Setup
  Msi /i "`"$next`"" ALLUSERS=1 /qn; Start-Process "$all\anyowlw.exe" run; Start-Sleep 15; State 'and the newest for everyone'; Lines
  Clean
  '#### 4 the former setup, then 0.1.1, and then "Uninstall" on the old line'
  Setup; Msi /i "`"$new`"" /qn; Start-Sleep 3
  cmd /c (Get-ItemProperty HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\AnyOwl).QuietUninstallString; Start-Sleep 10; State 'the old line is pressed'; Lines
}
if ($what -eq 'bar') { # The owl beside the clock, with the newest code, and what is on the screen there.
  New-Item -Force HKLM:\Software\Policies\Microsoft\Windows\OOBE | New-ItemProperty -Name DisablePrivacyExperience -Value 1 | Out-Null
  function Seen($n) { "== $n"; "   processes: $(Get-Process explorer, sihost, ShellExperienceHost, StartMenuExperienceHost, WWAHost, UserOOBEBroker, CloudExperienceHost* -ErrorAction SilentlyContinue | ForEach-Object { "$($_.Name) $($_.Id)" })"; "   owls: $(powershell -NoProfile -ExecutionPolicy Bypass -File test\tray.ps1 count 2>&1)"; "   names: $(powershell -NoProfile -ExecutionPolicy Bypass -File test\tray.ps1 names 2>&1)"; Picture $n }
  $env:ANYOWL_OWL = '1'; $env:ANYOWL_REPO = "$PWD"; $env:ANYOWL_CODE = "$env:TEMP\code"; git checkout -q -B main
  Get-Content -Raw build.ps1 | Invoke-Expression
  Seen 'first'
  Get-Process WWAHost, UserOOBEBroker, CloudExperienceHost* -ErrorAction SilentlyContinue | Stop-Process -Force; Start-Sleep 15; Seen 'questions-away'
Add-Type -Namespace W -Name M -MemberDefinition '[DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y); [DllImport("user32.dll")] public static extern void mouse_event(uint what, int x, int y, uint data, IntPtr more);'
  [Windows.Forms.SendKeys]::SendWait('{ESC}'); Start-Sleep 2; Picture 'start-away'
  # The arrow beside the clock, from the keyboard: to the taskbar's corner, and open.
  [Windows.Forms.SendKeys]::SendWait('^{ESC}'); Start-Sleep 1; [Windows.Forms.SendKeys]::SendWait('{ESC}'); Start-Sleep 1
  $b = [Windows.Forms.Screen]::PrimaryScreen.Bounds
  [W.M]::SetCursorPos($b.Width - 194, $b.Height - 24) | Out-Null; Start-Sleep 1; [W.M]::mouse_event(2, 0, 0, 0, 0); [W.M]::mouse_event(4, 0, 0, 0, 0); Start-Sleep 3; Seen 'arrow'
}
exit 0
