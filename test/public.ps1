# The AnyOwl that the Microsoft Store gives to everyone, as a person gets it: powershell -File test/public.ps1, on a computer that may be thrown
# away. It accepts the terms of the Microsoft Store there, which the owner of AnyOwl allowed.
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'this is for a computer that may be thrown away' }
$env:ANYOWL_NO_BROWSER = '1'
$id = '9P47D3XTPWPW'; $name = 'SantinoWang.AnyOwl'
$failed = $false
function Step($what, $do) { try { $note = & $do; "ok   $what"; if ($note) { "     $($note -join "`n     ")" } } catch { $script:failed = $true; "NOT  ${what}: $_" } }
function Until($what, $do, $seconds = 40) { for ($i = 0; $i -lt $seconds * 2; $i++) { if (& $do) { return }; Start-Sleep -Milliseconds 500 }; throw "not within $seconds seconds: $what" }
Get-CimInstance Win32_OperatingSystem | ForEach-Object { "$($_.Caption) $($_.Version)" }
$alias = "$env:LOCALAPPDATA\Microsoft\WindowsApps\anyowl.exe"
function Status { "$(cmd /c "`"$alias`" status 2>&1")" }
function Runs { @(Get-Process anyowl* -ErrorAction SilentlyContinue | ForEach-Object Path) }
function Get-FromStore {
  if (Get-Command winget.exe -ErrorAction SilentlyContinue) {
    cmd /c "winget.exe install --id $id --source msstore --accept-package-agreements --accept-source-agreements --disable-interactivity > `"$env:TEMP\said.txt`" 2>&1 < nul"
    $said = Get-Content "$env:TEMP\said.txt" | Where-Object { $_ -match '\w{3}' } | Select-Object -Last 4
    if (Get-AppxPackage $name) { return "by WinGet from the Store: $($said | Select-Object -Last 1)" }
    "WinGet did not do it: $($said -join ' / ')"
  }
  # What the Store itself uses.
  Add-Type -AssemblyName System.Runtime.WindowsRuntime
  [void][Windows.ApplicationModel.Store.Preview.InstallControl.AppInstallManager, Windows.ApplicationModel.Store.Preview.InstallControl, ContentType = WindowsRuntime]
  $m = New-Object Windows.ApplicationModel.Store.Preview.InstallControl.AppInstallManager
  $wait = [WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation`1' } | Select-Object -First 1
  $t = $wait.MakeGenericMethod([Windows.ApplicationModel.Store.Preview.InstallControl.AppInstallItem]).Invoke($null, @($m.StartAppInstallAsync($id, '', $false, $false)))
  if (-not $t.Wait(60000)) { throw 'the Store does not answer' }
  for ($i = 0; $i -lt 90 -and -not (Get-AppxPackage $name); $i++) { Start-Sleep 2 }
  $s = $t.Result.GetCurrentStatus()
  if (-not (Get-AppxPackage $name)) { throw "the Store: $($s.InstallState), $($s.PercentComplete)%, $($s.ErrorCode)" }
  "by the Store's own part of Windows: $($s.InstallState)"
}
Step 'the Store installs it' { Get-FromStore }
$p = Get-AppxPackage $name
if (-not $p) { exit 1 }
$family = $p.PackageFamilyName
Step 'it is the one that was handed in, signed by the Store' {
  if ($p.Version -ne '0.1.1.0' -or "$($p.SignatureKind)" -ne 'Store') { throw "$($p.PackageFullName), $($p.SignatureKind)" }
  if (($p | Get-AppxPackageManifest).OuterXml -match 'unvirtualizedResources') { throw 'it asks for the right' }
  $p.PackageFullName
}
Step 'it is opened from the Start menu, and runs' {
  $app = Get-StartApps | Where-Object AppID -eq "$family!AnyOwl"; if (-not $app) { throw 'it is not in the Start menu' }
  Start-Process "shell:AppsFolder\$family!AnyOwl"; Until 'it runs' { (Status) -match ' runs at ' }
  "$($app.Name): $(Status)".Substring(0, 60)
}
$page = (& $alias page)[0] -split '/#ticket='
$head = @{ 'Content-Type' = 'application/json' }
$head['X-Page-Key'] = (Invoke-RestMethod "$($page[0])/ui/enter" -Method Post -Headers $head -Body (@{ ticket = $page[1] } | ConvertTo-Json)).key
Step 'its page is there' { if ((Invoke-WebRequest "$($page[0])/" -UseBasicParsing).Content -notmatch 'AnyOwl') { throw 'it is not' } }
Step 'its button installs an AI where the person finds it' {
  Invoke-RestMethod "$($page[0])/ui/ai/codex/setup" -Method Post -Headers $head -Body '{"what":"install"}' | Out-Null
  Until 'it is installed' { $script:one = (Invoke-RestMethod "$($page[0])/ui/state?rev=-1" -Headers $head).ai | Where-Object id -eq 'codex'; $one.state.found -or $one.setup.code } 150
  if (-not $one.state.found) { throw ($one.setup | ConvertTo-Json) }
  if (-not (Test-Path $one.state.path)) { throw "only the package sees $($one.state.path)" }
  $one.state.path
}
Step 'a website''s button reaches it' {
  $l = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0); $l.Start()
  Remove-Item Env:ANYOWL_NO_BROWSER
  Start-Process "anyowl://link?site=$([uri]::EscapeDataString("http://127.0.0.1:$($l.LocalEndpoint.Port)/owl"))&code=ABCD123456"
  try { Until 'the site was called' { $l.Pending() } } finally { $l.Stop(); $env:ANYOWL_NO_BROWSER = '1' }
}
Step 'Windows starts it at sign-in' {
  $k = Get-ItemProperty "HKCU:\Software\Classes\Local Settings\Software\Microsoft\Windows\CurrentVersion\AppModel\SystemAppData\$family\*" | Where-Object { $null -ne $_.PSObject.Properties['State'] }
  if (-not ($k | Where-Object State -in 2, 4)) { throw "it is off: $($k | Out-String)" }
}
Step 'Windows removes it while it runs, and the AI and the settings stay' {
  Remove-AppxPackage $p.PackageFullName
  Until 'it has ended' { -not (Runs) } 90
  if (Test-Path $alias) { throw 'the command is left' }
  if (-not (Test-Path $one.state.path)) { throw 'the AI is gone' }
  if (-not (Test-Path "$env:USERPROFILE\.anyowl\command.key")) { throw 'the settings are gone' }
}
Step 'beside the .msi that is out: what a person then has' {
  $as = if ([Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Machine') -eq 'ARM64') { 'arm64' } else { 'x64' }
  Start-Process msiexec -Wait -ArgumentList "/i `"$PWD\dist\new\AnyOwl-$as.msi`" /qn /norestart"
  Until 'the .msi runs' { Runs }
  Get-FromStore; Start-Process "shell:AppsFolder\$family!AnyOwl"; Start-Sleep 25
  "listed: $(@(Get-ItemProperty 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*', 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*' -ErrorAction SilentlyContinue | Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'AnyOwl' }).Count) from the .msi, $(@(Get-AppxPackage $name).Count) from the Store"
  "runs: $((Runs) -join ', ')"
}
if ($failed) { exit 1 }
