# Installs the two files of dist/ with WinGet, by the text that WinGet would get, on a computer that may be thrown away.
# pwsh test/winget.ps1 0.1.0
param([string]$version)
$ErrorActionPreference = 'Stop'
if (-not $env:CI) { throw 'this is for a computer that may be thrown away' }
$env:ANYOWL_NO_BROWSER = '1'
$failed = $false
function Step($name, $do) {
  try { $note = & $do; "ok   $name"; if ($note) { "     $($note -join "`n     ")" } } catch { $script:failed = $true; "NOT  ${name}: $_" }
}
# What WinGet says goes into a file: AnyOwl goes on running, and would keep a pipe open.
function Ask {
  $p = Start-Process cmd -PassThru -WindowStyle Hidden -ArgumentList "/c winget.exe $args --disable-interactivity > `"$env:TEMP\said.txt`" 2>&1 < nul"
  $null = $p.Handle
  if (-not $p.WaitForExit(150000)) {
    $open = Get-Process | Where-Object { $_.MainWindowTitle -or $_.Name -match 'winget|anyowl|smartscreen|AppInstaller' } | ForEach-Object { "$($_.Name): $($_.MainWindowTitle)" }
    throw "winget $($args[0]) does not end. Open: $($open -join ', ')`n$(Get-Content "$env:TEMP\said.txt" | Out-String)"
  }
  $code = $p.ExitCode
  $said = Get-Content "$env:TEMP\said.txt" | Where-Object { $_ -match '\w{3}' -and $_ -notmatch '[█▒]' }
  if ($code) { throw "winget $($args[0]) ended with $code`n$($said | Out-String)" }
  $said
}
$owl = "$env:LOCALAPPDATA\Programs\AnyOwl\anyowl.exe"

# WinGet downloads the files. So they are given out here as GitHub would.
$give = Start-Process node -PassThru -NoNewWindow -ArgumentList '-e', '"require(''http'').createServer((q,r)=>require(''fs'').createReadStream(''dist''+q.url).on(''error'',()=>r.writeHead(404).end()).pipe(r)).listen(8123,''127.0.0.1'')"'
try {
  & "$env:ProgramFiles\Git\bin\bash.exe" pack/windows/winget/make.sh $version http://127.0.0.1:8123
  if ($LASTEXITCODE) { throw 'the texts for WinGet were not written' }
  Step 'WinGet finds nothing wrong with the text' { Ask validate --manifest dist\winget }
  # Files by a text that lies here, and not in Microsoft's list, count as strange ones from the internet, and Windows would ask first.
  New-Item -Force HKCU:\Software\Microsoft\Windows\CurrentVersion\Policies\Associations | New-ItemProperty -Name LowRiskFileTypes -Value '.msi' | Out-Null
  Ask settings --enable LocalManifestFiles | Out-Null
  Step 'is installed, and runs' {
    Ask install --manifest dist\winget --silent --accept-package-agreements --accept-source-agreements
    for ($i = 0; "$(& $owl status)" -notmatch ' runs at '; $i++) { if ($i -gt 60) { throw 'it does not run' }; Start-Sleep -Milliseconds 500 }
    if ("$(& $owl version)" -notmatch [regex]::Escape($version)) { throw "another version: $(& $owl version)" }
  }
  Step 'WinGet knows that it is there' { if (-not ((winget.exe list --name AnyOwl --accept-source-agreements --disable-interactivity | Out-String) -match 'AnyOwl')) { throw 'it is not in the list' } }
  Step 'is taken out by WinGet' {
    Ask uninstall --name AnyOwl --exact --silent --accept-source-agreements
    for ($i = 0; (Test-Path $owl) -and $i -lt 60; $i++) { Start-Sleep -Milliseconds 500 }
    if (Test-Path $owl) { throw 'it is still there' }
    if (Get-Process anyowl*) { throw 'it still runs' }
  }
  # Later WinGet brings it up to date. For that it needs a list, so there is one here: test/winget-source.mjs.
  if (Test-Path dist\newer\AnyOwl-x64.msi) {
    Move-Item dist\winget dist\winget-was; New-Item -ItemType Directory dist\was | Out-Null; Move-Item dist\*.msi dist\was; Copy-Item dist\newer\*.msi dist
    & "$env:ProgramFiles\Git\bin\bash.exe" pack/windows/winget/make.sh 0.1.1 http://127.0.0.1:8123/newer; Remove-Item dist\*.msi; Move-Item dist\was\*.msi dist
    $cert = New-SelfSignedCertificate -DnsName localhost -CertStoreLocation Cert:\LocalMachine\My
    Export-PfxCertificate -Cert $cert -FilePath dist\list.pfx -Password (ConvertTo-SecureString test -AsPlainText -Force) | Out-Null
    Export-Certificate -Cert $cert -FilePath dist\list.cer | Out-Null; Import-Certificate dist\list.cer -CertStoreLocation Cert:\LocalMachine\Root | Out-Null
    function Offer { if ($script:source) { Stop-Process $script:source -Force; Start-Sleep 1 }; $script:source = Start-Process (Get-Command node).Source -PassThru -NoNewWindow -RedirectStandardOutput dist\asked.txt -ArgumentList (@('test/winget-source.mjs', '8443', 'dist/list.pfx') + $args); Start-Sleep 2 }
    function One($at) { # There is one AnyOwl, the newer one, and it is where the older one was.
      $listed = @('HKCU', 'HKLM' | ForEach-Object { Get-ItemProperty "${_}:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*" -ErrorAction SilentlyContinue } | Where-Object { $_.PSObject.Properties['DisplayName'] -and $_.DisplayName -eq 'AnyOwl' })
      if ($listed.Count -ne 1) { throw "Windows lists it $($listed.Count) times: $($listed.DisplayVersion)" }
      if ("$(& "$at\anyowl.exe" version)" -notmatch '0\.1\.1') { throw "another version: $(& "$at\anyowl.exe" version)" }
      for ($i = 0; "$(& "$at\anyowl.exe" status 2>&1)" -notmatch 'AnyOwl 0\.1\.1 runs at '; $i++) { if ($i -gt 60) { throw 'the new one does not run' }; Start-Sleep -Milliseconds 500 }
    }
    Ask source remove --name msstore | Out-Null; Ask source remove --name winget | Out-Null
    Offer dist/winget-was
    Ask source add --name test --arg https://localhost:8443/api --type Microsoft.Rest --accept-source-agreements | Out-Null
    $yes = '--accept-package-agreements', '--accept-source-agreements'
    foreach ($way in 'WinGet', 'the .msi') {
      Step "installed by $way, it is brought up to date by WinGet, and stays the only one" {
        $at = "$env:LOCALAPPDATA\Programs\AnyOwl"
        Offer dist/winget-was
        if ($way -eq 'WinGet') { Ask install limulidae.AnyOwl @yes | Out-Null } else {
          $p = Start-Process msiexec -PassThru -ArgumentList "/i `"$PWD\dist\AnyOwl-x64.msi`" /qn"; $null = $p.Handle; if (-not $p.WaitForExit(120000) -or $p.ExitCode) { throw "msiexec: $($p.ExitCode)" }
        }
        Offer dist/winget-was dist/winget
        if ("$(Ask upgrade)" -notmatch 'limulidae\.AnyOwl\s+0\.1\.0\s+0\.1\.1') { throw 'WinGet does not see that there is a newer one' }
        Ask upgrade --all @yes | Out-Null
        One $at
        Ask uninstall limulidae.AnyOwl | Out-Null
        if (Test-Path "$at\anyowl.exe") { throw 'it is not taken out' }
      }
    }
    Step 'where it is for everyone, WinGet does not put a second one beside it' {
      $p = Start-Process msiexec -PassThru -ArgumentList "/i `"$PWD\dist\AnyOwl-x64.msi`" /qb-! ALLUSERS=1"; $null = $p.Handle; if (-not $p.WaitForExit(120000) -or $p.ExitCode) { throw "msiexec: $($p.ExitCode)" }
      try { Ask upgrade --all @yes | Out-Null; $did = $true } catch { }
      if ($did -or (Test-Path "$env:LOCALAPPDATA\Programs\AnyOwl")) { throw 'it put one there' }
      if ("$(& "$env:ProgramFiles\AnyOwl\anyowl.exe" status 2>&1)" -notmatch ' runs at ') { throw 'the one for everyone no longer runs' }
      Ask uninstall limulidae.AnyOwl | Out-Null
    }
    Stop-Process $source -Force; Ask source reset --force | Out-Null
  }
} finally { Stop-Process $give -Force }
if ($failed) { exit 1 }
