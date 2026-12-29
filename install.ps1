# Installs AnyOwl on Windows, only for your user account. It does not need an administrator.
#   irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
# It puts a folder into %LOCALAPPDATA%\Programs, starts AnyOwl whenever you sign in, and opens the AnyOwl page. `anyowl uninstall` removes it.
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue' # Without this, a download takes much longer.
  $from = if ($env:ANYOWL_FROM) { $env:ANYOWL_FROM } else { 'https://github.com/limulidae/AnyOwl/releases/latest/download' }
  $to = Join-Path $env:LOCALAPPDATA 'Programs\anyowl'
  $machine = [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Machine')
  $arch = switch ($machine) { 'AMD64' { 'amd64' } 'ARM64' { 'arm64' } default { throw "AnyOwl: there is no version for $machine" } }
  $file = "anyowl-windows-$arch.zip"
  $tmp = Join-Path ([IO.Path]::GetTempPath()) ('AnyOwl-' + [Guid]::NewGuid())
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    foreach ($f in $file, 'SHA256SUMS') {
      if ($from -like 'https://*') { Invoke-WebRequest -UseBasicParsing "$from/$f" -OutFile (Join-Path $tmp $f) } else { Copy-Item (Join-Path $from $f) $tmp }
    }
    $want = (Get-Content (Join-Path $tmp 'SHA256SUMS') | Where-Object { $_ -match "\s\*?$([regex]::Escape($file))$" }) -replace '\s.*'
    # Not with Get-FileHash and Expand-Archive: a PowerShell 5 that was started from a newer one does not find them.
    $have = [BitConverter]::ToString([Security.Cryptography.SHA256]::Create().ComputeHash([IO.File]::ReadAllBytes((Join-Path $tmp $file)))) -replace '-'
    if (-not $want -or $want -ne $have) { throw 'AnyOwl: the downloaded file does not match the published checksum. Nothing was installed.' }
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    [IO.Compression.ZipFile]::ExtractToDirectory((Join-Path $tmp $file), (Join-Path $tmp 'new'))
    $old = Join-Path $to 'anyowl.exe'
    if (Test-Path $old) { & $old stop }
    New-Item -ItemType Directory -Force $to | Out-Null
    # Windows unlocks the file of a program a moment after the program has ended.
    for ($i = 0; ; $i++) {
      try { Copy-Item -Force (Join-Path $tmp 'new\*') $to; break } catch { if ($i -ge 20) { throw }; Start-Sleep -Milliseconds 250 }
    }
    & $old install
    if ($LASTEXITCODE) { throw 'AnyOwl: AnyOwl did not start.' }
    $env:Path += ";$to"
    if (-not $env:ANYOWL_NO_BROWSER) { & $old open }
  } finally { Remove-Item -Recurse -Force $tmp }
}
