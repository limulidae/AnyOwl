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
} finally { Stop-Process $give -Force }
if ($failed) { exit 1 }
