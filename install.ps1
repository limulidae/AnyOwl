# Installs AnyOwl on Windows, for you alone; nothing asks for an administrator.
#   irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
# It puts a folder into %LOCALAPPDATA%\Programs, has it start when you sign in, and opens its page. `anyowl uninstall` takes it all out.
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue' # Without it a download takes many times as long.
  $from = if ($env:ANYOWL_FROM) { $env:ANYOWL_FROM } else { 'https://github.com/limulidae/AnyOwl/releases/latest/download' }
  $to = Join-Path $env:LOCALAPPDATA 'Programs\anyowl'
  $machine = [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Machine')
  $arch = switch ($machine) { 'AMD64' { 'amd64' } 'ARM64' { 'arm64' } default { throw "AnyOwl: there is no build for $machine" } }
  $file = "anyowl-windows-$arch.zip"
  $tmp = Join-Path ([IO.Path]::GetTempPath()) ('AnyOwl-' + [Guid]::NewGuid())
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    foreach ($f in $file, 'SHA256SUMS') {
      if ($from -like 'https://*') { Invoke-WebRequest -UseBasicParsing "$from/$f" -OutFile (Join-Path $tmp $f) } else { Copy-Item (Join-Path $from $f) $tmp }
    }
    $want = (Get-Content (Join-Path $tmp 'SHA256SUMS') | Where-Object { $_ -match "\s\*?$([regex]::Escape($file))$" }) -replace '\s.*'
    $have = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $file)).Hash
    if (-not $want -or $want -ne $have) { throw 'AnyOwl: what arrived is not what was published. Nothing was installed.' }
    $old = Join-Path $to 'anyowl.exe'
    if (Test-Path $old) { & $old stop }
    New-Item -ItemType Directory -Force $to | Out-Null
    # Windows lets go of a program that ran a moment after it has ended.
    for ($i = 0; ; $i++) {
      try { Expand-Archive -Force (Join-Path $tmp $file) $to; break } catch { if ($i -ge 20) { throw }; Start-Sleep -Milliseconds 250 }
    }
    & $old install
    if ($LASTEXITCODE) { throw 'AnyOwl: it did not start.' }
    $env:Path += ";$to"
    if (-not $env:ANYOWL_NO_BROWSER) { & $old open }
  } finally { Remove-Item -Recurse -Force $tmp }
}
