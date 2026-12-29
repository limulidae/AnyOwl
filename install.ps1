# Installs AnyOwl on Windows, only for you. It does not need an administrator.
#   irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
# It downloads the same .msi that a person can open, installs it in silence, and opens the AnyOwl page. To remove AnyOwl: Settings, Apps.
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue' # Without this, a download takes much longer.
  $from = if ($env:ANYOWL_FROM) { $env:ANYOWL_FROM } else { 'https://github.com/limulidae/AnyOwl/releases/latest/download' }
  $machine = [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Machine')
  $file = switch ($machine) { 'AMD64' { 'AnyOwl-x64.msi' } 'ARM64' { 'AnyOwl-arm64.msi' } default { throw "AnyOwl: there is no version for $machine" } }
  $tmp = Join-Path ([IO.Path]::GetTempPath()) ('AnyOwl-' + [Guid]::NewGuid())
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    foreach ($f in $file, 'SHA256SUMS') {
      if ($from -like 'https://*') { Invoke-WebRequest -UseBasicParsing "$from/$f" -OutFile (Join-Path $tmp $f) } else { Copy-Item (Join-Path $from $f) $tmp }
    }
    $msi = Join-Path $tmp $file
    $want = (Get-Content (Join-Path $tmp 'SHA256SUMS') | Where-Object { $_ -match "\s\*?$([regex]::Escape($file))$" }) -replace '\s.*'
    # Not with Get-FileHash: a PowerShell 5 that was started from a newer one does not find it.
    $have = [BitConverter]::ToString([Security.Cryptography.SHA256]::Create().ComputeHash([IO.File]::ReadAllBytes($msi))) -replace '-'
    if (-not $want -or $want -ne $have) { throw 'AnyOwl: the downloaded file does not match the published checksum. Nothing was installed.' }
    # Only the installer is waited for, and not the AnyOwl that it starts.
    $log = Join-Path $tmp 'log.txt'
    $all = Test-Path HKLM:\Software\AnyOwl # It is here for everyone, and stays so. Then Windows asks for an administrator.
    $how = if ($all) { 'ALLUSERS=1 /qb-!' } else { '/qn' }
    $p = Start-Process msiexec.exe -PassThru -ArgumentList "/i `"$msi`" $how /norestart /l*v `"$log`""
    $null = $p.Handle # Without this, there is no exit code.
    $p.WaitForExit()
    if ($p.ExitCode -notin 0, 3010) {
      $why = (New-Object ComponentModel.Win32Exception $p.ExitCode).Message
      $more = if (Test-Path $log) { Get-Content $log | Where-Object { $_ -match '-- (Error \d+\..*|.*already installed.*)$' } | ForEach-Object { $Matches[1] } | Select-Object -First 1 }
      throw "AnyOwl was not installed. Windows says: $why ($($p.ExitCode)) $more".Trim()
    }
    $to = if ($all) { Join-Path $env:ProgramW6432 'AnyOwl' } else { Join-Path $env:LOCALAPPDATA 'Programs\AnyOwl' }
    if (($env:Path -split ';') -notcontains "$to\") { $env:Path += ";$to\" }
    if (-not $env:ANYOWL_NO_BROWSER) { & (Join-Path $to 'anyowl.exe') open }
  } finally { Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue }
}
