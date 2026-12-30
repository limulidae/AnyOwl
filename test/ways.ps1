# What happens on Windows when AnyOwl comes in one way and then in another: pwsh test/ways.ps1 <what>
# dist/old and dist/new hold the .msi of two versions, dist/store the package for the Store of the newer one.
param([string]$what = 'mix')
$ErrorActionPreference = 'Stop'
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
  foreach ($e in "$mine\anyowl.exe", "$all\anyowl.exe", $alias) { if (Test-Path $e) { "   there: $e = $(cmd /c "`"$e`" version 2>&1") / $(@(cmd /c "`"$e`" status 2>&1")[0])" } }
  Get-ChildItem "$env:APPDATA\Microsoft\Windows\Start Menu\Programs", "$env:ProgramData\Microsoft\Windows\Start Menu\Programs" -Recurse -Filter '*nyOwl*' | ForEach-Object { "   menu: $($_.FullName)" }
  foreach ($t in 'User', 'Machine') { [Environment]::GetEnvironmentVariable('PATH', $t) -split ';' | Where-Object { $_ -match 'AnyOwl' } | ForEach-Object { "   PATH ${t}: $_" } }
  if (Test-Path "$env:USERPROFILE\.anyowl") { "   .anyowl: $((Get-ChildItem "$env:USERPROFILE\.anyowl" -Force | ForEach-Object Name) -join ' ')" }
}
function Clean {
  foreach ($l in Listed) { Msi /x $l.PSChildName /qn }
  Get-AppxPackage *AnyOwl* | Remove-AppxPackage
  Start-Sleep 3
  Get-Process anyowl* -ErrorAction SilentlyContinue | Stop-Process -Force
  Start-Sleep 1
  Remove-Item -Recurse -Force "$env:USERPROFILE\.anyowl" -ErrorAction SilentlyContinue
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
  Get-AppxPackage *AnyOwl* | Remove-AppxPackage; Start-Sleep 60; State 'the package is removed (after 60 s)'
  Clean; State 'nothing is left'
}
if ($what -eq 'winget') {
  Set-Location $PWD
  winget --version
  $give = Start-Process node -PassThru -NoNewWindow -ArgumentList '-e', '"require(''http'').createServer((q,r)=>require(''fs'').createReadStream(''dist''+q.url).on(''error'',()=>r.writeHead(404).end()).pipe(r)).listen(8123,''127.0.0.1'')"'
  New-Item -Force HKCU:\Software\Microsoft\Windows\CurrentVersion\Policies\Associations | New-ItemProperty -Name LowRiskFileTypes -Value '.msi' | Out-Null
  function Ask { $p = Start-Process cmd -PassThru -WindowStyle Hidden -ArgumentList "/c winget.exe $args --disable-interactivity > `"$env:TEMP\said.txt`" 2>&1 < nul"; $null = $p.Handle; if (-not $p.WaitForExit(150000)) { Picture 'winget'; 'DOES NOT END' }; "winget $args : $($p.ExitCode)"; Get-Content "$env:TEMP\said.txt" | Where-Object { $_ -match '\w{3}' -and $_ -notmatch '[█▒]' } | ForEach-Object { "   > $_" } }
  Ask settings --enable LocalManifestFiles
  foreach ($v in 'old', 'new') { # make.sh takes the checksums of what lies in dist.
    Copy-Item "dist\$v\*.msi" dist; & "$env:ProgramFiles\Git\bin\bash.exe" pack/windows/winget/make.sh $(if ($v -eq 'old') { '0.1.0' } else { '0.1.1' }) "http://127.0.0.1:8123/$v"; Move-Item dist\winget "dist\winget-$v"
  }
  $yes = '--accept-package-agreements', '--accept-source-agreements'
  '#### 1 installed by WinGet, updated by WinGet'
  Ask install --manifest dist\winget-old @yes; State 'old by WinGet'
  Ask install --manifest dist\winget-old @yes; State 'the same again'
  Ask upgrade --manifest dist\winget-new @yes; State 'updated by WinGet'
  Ask list --name AnyOwl --accept-source-agreements
  Clean
  '#### 2 the .msi by hand, then WinGet'
  Msi /i "`"$old`"" /qn
  Ask install --manifest dist\winget-new @yes; State 'only for me, then WinGet'
  Clean
  Msi /i "`"$old`"" ALLUSERS=1 /qb-!
  Ask install --manifest dist\winget-new @yes; State 'for everyone, then WinGet'
  Clean
  Msi /i "`"$old`"" /qn
  Ask install --manifest dist\winget-new --scope machine @yes; State 'only for me, then WinGet for everyone'
  Ask uninstall --name AnyOwl --accept-source-agreements; State 'and WinGet takes it out'
  Clean; State 'nothing is left'
  Stop-Process $give -Force
}
if ($what -eq 'people') {
  $rule = 'HKLM:\Software\Policies\Microsoft\Windows\Installer'; New-Item -Force $rule | New-ItemProperty -Name DisableMSI -Value 0 | Out-Null
  New-Item -ItemType Directory -Force C:\shared | Out-Null
  Copy-Item install.ps1 C:\shared; Copy-Item -Recurse dist\old C:\shared; Copy-Item -Recurse dist\new C:\shared
  @'
$env:ANYOWL_NO_BROWSER = '1'
$env:USERPROFILE = [Environment]::GetFolderPath('UserProfile'); $env:LOCALAPPDATA = [Environment]::GetFolderPath('LocalApplicationData'); $env:APPDATA = [Environment]::GetFolderPath('ApplicationData')
$env:TEMP = $env:TMP = "$env:LOCALAPPDATA\Temp"
"I am $(whoami), at $env:USERPROFILE, administrator: $(([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator))"
$owl = "$env:LOCALAPPDATA\Programs\AnyOwl\anyowl.exe"
function State { for ($i = 0; $i -lt 40 -and "$(& $owl status 2>&1)" -notmatch ' runs at '; $i++) { Start-Sleep -Milliseconds 500 }; "   $(@(& $owl status 2>&1)[0])"; "   sign-in: $((Get-Item HKCU:\Software\Microsoft\Windows\CurrentVersion\Run).GetValue('anyowl'))"; "   PATH: $((Get-Item HKCU:\Environment).GetValue('Path','','DoNotExpandEnvironmentNames'))"; "   menu: $(Test-Path "$env:APPDATA\Microsoft\Windows\Start Menu\Programs\AnyOwl.lnk")" }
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
  Picture 'before'
  Start-Process explorer.exe -ArgumentList "`"$got`""
  foreach ($i in 1..3) { Start-Sleep 5; Picture "opened-$i"; Get-Process | Where-Object MainWindowTitle | ForEach-Object { "window: $($_.Name): $($_.MainWindowTitle)" }; Get-Process smartscreen -ErrorAction SilentlyContinue | ForEach-Object { 'smartscreen runs' } }
}
exit 0
