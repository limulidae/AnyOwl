# Installs ai-porter on Windows, for you alone; nothing asks for an administrator.
#   irm https://raw.githubusercontent.com/limulidae/ai-porter/main/install.ps1 | iex
# It puts a folder into %LOCALAPPDATA%\Programs, has it start when you sign in, and opens its page. `ai-porter uninstall` takes it all out.
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue' # Without it a download takes many times as long.
  $from = if ($env:AI_PORTER_FROM) { $env:AI_PORTER_FROM } else { 'https://github.com/limulidae/ai-porter/releases/latest/download' }
  $to = Join-Path $env:LOCALAPPDATA 'Programs\ai-porter'
  $machine = [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Machine')
  $arch = switch ($machine) { 'AMD64' { 'amd64' } 'ARM64' { 'arm64' } default { throw "ai-porter: there is no build for $machine" } }
  $file = "ai-porter-windows-$arch.zip"
  $tmp = Join-Path ([IO.Path]::GetTempPath()) ('ai-porter-' + [Guid]::NewGuid())
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    foreach ($f in $file, 'SHA256SUMS') {
      if ($from -like 'https://*') { Invoke-WebRequest -UseBasicParsing "$from/$f" -OutFile (Join-Path $tmp $f) } else { Copy-Item (Join-Path $from $f) $tmp }
    }
    $want = (Get-Content (Join-Path $tmp 'SHA256SUMS') | Where-Object { $_ -match "\s\*?$([regex]::Escape($file))$" }) -replace '\s.*'
    $have = (Get-FileHash -Algorithm SHA256 (Join-Path $tmp $file)).Hash
    if (-not $want -or $want -ne $have) { throw 'ai-porter: what arrived is not what was published. Nothing was installed.' }
    $old = Join-Path $to 'ai-porter.exe'
    if (Test-Path $old) { & $old stop }
    New-Item -ItemType Directory -Force $to | Out-Null
    # Windows lets go of a program that ran a moment after it has ended.
    for ($i = 0; ; $i++) {
      try { Expand-Archive -Force (Join-Path $tmp $file) $to; break } catch { if ($i -ge 20) { throw }; Start-Sleep -Milliseconds 250 }
    }
    & $old install
    if ($LASTEXITCODE) { throw 'ai-porter: it did not start.' }
    $env:Path += ";$to"
    if (-not $env:AI_PORTER_NO_BROWSER) { & $old open }
  } finally { Remove-Item -Recurse -Force $tmp }
}
