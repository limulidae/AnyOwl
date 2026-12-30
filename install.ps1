# Installs AnyOwl on Windows, only for you. It does not need an administrator. The same line brings it up to date.
#   irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/install.ps1 | iex
# It downloads the same .msi that a person can open, closes the AnyOwl that runs, installs the new one, and opens the AnyOwl page. It says
# each step, and when something goes wrong, what and where the full log is. To remove AnyOwl: Settings, Apps.
& {
  $ErrorActionPreference = 'Stop'
  $ProgressPreference = 'SilentlyContinue' # Without this, a download takes much longer.
  function Say($words, $color = 'Gray') { Write-Host "  $words" -ForegroundColor $color }
  function Done($words) { Say "ok  $words" Green }
  $from = if ($env:ANYOWL_FROM) { $env:ANYOWL_FROM } else { 'https://github.com/limulidae/AnyOwl/releases/latest/download' }
  $machine = [Environment]::GetEnvironmentVariable('PROCESSOR_ARCHITECTURE', 'Machine')
  $file = switch ($machine) { 'AMD64' { 'AnyOwl-x64.msi' } 'ARM64' { 'AnyOwl-arm64.msi' } default { throw "AnyOwl: there is no version for $machine" } }
  $all = Test-Path HKLM:\Software\AnyOwl # It is here for everyone, and stays so. Then Windows asks for an administrator.
  $to = if ($all) { Join-Path $env:ProgramW6432 'AnyOwl' } else { Join-Path $env:LOCALAPPDATA 'Programs\AnyOwl' }
  $owl = Join-Path $to 'anyowl.exe'
  $kept = Join-Path ([IO.Path]::GetTempPath()) 'AnyOwl-install.log'
  # What it says on the way for mistakes is no mistake of this script.
  $no = @{}
  function Ask-It { $ErrorActionPreference = 'Continue'; if (Test-Path $owl) { try { "$(& $owl @args 2>&1)" } catch { $no.words = $_.Exception.GetBaseException().Message } } }
  function Version { (Ask-It version) -replace '^anyowl ' }
  function Running { @(Get-Process anyowl, anyowlw -ErrorAction SilentlyContinue | Where-Object { $_.Path -and $_.Path.StartsWith("$to\", 'OrdinalIgnoreCase') }) }
  # Windows cannot replace a program that runs, and one that has just ended is in use for a moment longer.
  function Free {
    foreach ($f in 'anyowl.exe', 'anyowlw.exe') {
      $f = Join-Path $to $f
      if (Test-Path $f) { try { [IO.File]::Open($f, 'Open', 'ReadWrite', 'None').Close() } catch { return $false } }
    }
    $true
  }
  function Close-It {
    if (-not (Running)) { for ($i = 0; $i -lt 40 -and -not (Free); $i++) { Start-Sleep -Milliseconds 250 }; return }
    Say 'Closing the AnyOwl that runs...'
    # First it is asked, so that it ends what it does. What does not listen is ended.
    try { $p = Start-Process $owl stop -PassThru -WindowStyle Hidden; $null = $p.WaitForExit(15000) } catch { }
    for ($i = 0; $i -lt 12 -and (Running); $i++) { Start-Sleep -Milliseconds 250 }
    Running | Stop-Process -Force -ErrorAction SilentlyContinue
    for ($i = 0; $i -lt 80 -and ((Running) -or -not (Free)); $i++) { Start-Sleep -Milliseconds 250 }
    if (Running) { Say 'It does not close. Windows may still install the new one.' Yellow } else { Done 'It is closed. Your settings and connections stay.' }
  }
  # Which programs have a file of AnyOwl open, by Windows' own list.
  function Holders {
    try {
      Add-Type -Namespace AnyOwl -Name Files -ErrorAction Stop -MemberDefinition @'
[StructLayout(LayoutKind.Sequential, CharSet = CharSet.Unicode)] public struct Info { public int Id; public uint Began1; public uint Began2; [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 256)] public string Name; [MarshalAs(UnmanagedType.ByValTStr, SizeConst = 64)] public string Service; public int Kind; public uint State; public uint Session; [MarshalAs(UnmanagedType.Bool)] public bool Restart; }
[DllImport("rstrtmgr.dll", CharSet = CharSet.Unicode)] static extern int RmStartSession(out uint s, int zero, System.Text.StringBuilder key);
[DllImport("rstrtmgr.dll", CharSet = CharSet.Unicode)] static extern int RmRegisterResources(uint s, uint n, string[] files, uint a, IntPtr b, uint c, IntPtr d);
[DllImport("rstrtmgr.dll")] static extern int RmGetList(uint s, out uint all, ref uint n, [In, Out] Info[] list, ref uint why);
[DllImport("rstrtmgr.dll")] static extern int RmEndSession(uint s);
public static string[] Held(string[] files) {
  uint s, all, n = 20, why = 0; var list = new Info[20]; var names = new System.Collections.Generic.List<string>();
  if (RmStartSession(out s, 0, new System.Text.StringBuilder(64)) != 0) return names.ToArray();
  try { if (RmRegisterResources(s, (uint)files.Length, files, 0, IntPtr.Zero, 0, IntPtr.Zero) == 0 && RmGetList(s, out all, ref n, list, ref why) == 0) for (int i = 0; i < n; i++) names.Add(list[i].Name + " (" + list[i].Id + ")"); }
  finally { RmEndSession(s); }
  return names.ToArray();
}
'@
    } catch { if (-not ('AnyOwl.Files' -as [type])) { return } }
    $files = @(Get-ChildItem $to -File -ErrorAction SilentlyContinue | ForEach-Object FullName)
    if ($files) { [AnyOwl.Files]::Held([string[]]$files) }
  }
  function Get-File($name, $at) {
    if ($from -notlike 'https://*') { Copy-Item (Join-Path $from $name) $at; return }
    $r = [Net.WebRequest]::Create("$from/$name").GetResponse()
    if ($r.LastModified -lt (Get-Date).AddMinutes(-1)) { $public.made = $r.LastModified }
    try {
      $in = $r.GetResponseStream(); $out = [IO.File]::Create($at); $b = New-Object byte[] 262144; $has = 0; $was = -1
      try {
        while (($n = $in.Read($b, 0, $b.Length)) -gt 0) {
          $out.Write($b, 0, $n); $has += $n
          if ($r.ContentLength -gt 1mb -and -not [Console]::IsOutputRedirected) {
            $now = [int][math]::Floor(100 * $has / $r.ContentLength)
            if ($now -ne $was) { Write-Host "`r  $now % of $([math]::Round($r.ContentLength / 1mb, 1)) MB   " -NoNewline; $was = $now }
          }
        }
      } finally { $out.Close() }
      if ($was -ge 0) { Write-Host "`r                              `r" -NoNewline }
    } finally { $r.Close() }
  }
  $key = if ($all) { 'HKLM:\Software\AnyOwl' } else { 'HKCU:\Software\AnyOwl' }
  $public = @{} # When the published one was made.
  function Msi-Version([string]$file) {
    try {
      $w = New-Object -ComObject WindowsInstaller.Installer; $o = [Reflection.BindingFlags]
      $db = $w.GetType().InvokeMember('OpenDatabase', $o::InvokeMethod, $null, $w, @($file, 0))
      $v = $db.GetType().InvokeMember('OpenView', $o::InvokeMethod, $null, $db, @('SELECT `Value` FROM `Property` WHERE `Property` = ''ProductVersion'''))
      $null = $v.GetType().InvokeMember('Execute', $o::InvokeMethod, $null, $v, $null)
      $r = $v.GetType().InvokeMember('Fetch', $o::InvokeMethod, $null, $v, $null)
      $r.GetType().InvokeMember('StringData', $o::GetProperty, $null, $r, @(1))
      foreach ($x in $r, $v, $db, $w) { $null = [Runtime.InteropServices.Marshal]::ReleaseComObject($x) }
    } catch { }
  }
  function Named($v) { if ($v -match '^code-(\d{4}-\d\d-\d\d)-(\d\d)(\d\d)-(.+)$') { "built from the code of $($Matches[1]) $($Matches[2]):$($Matches[3]) ($($Matches[4]))" } else { "AnyOwl $v" } }
  function Is-Newer($here, $comes) {
    if ($here -match '^code-(\d{4}-\d\d-\d\d-\d{4})-') { return -not $public.made -or [datetime]::ParseExact($Matches[1], 'yyyy-MM-dd-HHmm', [Globalization.CultureInfo]::InvariantCulture) -ge $public.made }
    try { [version]($here -replace '-.*') -gt [version]$comes } catch { $false }
  }
  function Yes($question) {
    if ([Console]::IsInputRedirected -or -not [Environment]::UserInteractive -or "$([Environment]::GetCommandLineArgs())" -match '-noni') { return $false }
    try { (Read-Host "  $question [y/N]") -match '^\s*(y|yes)\s*$' } catch { $false }
  }
  [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor 3072 # An older Windows does not try TLS 1.2 by itself.

  Write-Host ''
  Write-Host '  AnyOwl' -ForegroundColor Cyan
  Write-Host ''
  $store = Get-ChildItem (Join-Path $env:LOCALAPPDATA 'Microsoft\WindowsApps') -Directory -Filter '*AnyOwl*_*' -ErrorAction SilentlyContinue | Select-Object -First 1
  if ($store -and -not $all) {
    Done 'AnyOwl from the Microsoft Store is already on this computer. Windows brings it up to date by itself.'
    if (-not $env:ANYOWL_NO_BROWSER) { Start-Process 'anyowl://open' }
    return
  }
  $was = Version
  if ($was) { Say "AnyOwl $was is on this computer. Getting the newest version..." }
  $tmp = Join-Path ([IO.Path]::GetTempPath()) ('AnyOwl-' + [Guid]::NewGuid())
  New-Item -ItemType Directory $tmp | Out-Null
  try {
    Say 'Downloading AnyOwl...'
    $msi = Join-Path $tmp $file
    try { Get-File $file $msi; Get-File 'SHA256SUMS' (Join-Path $tmp 'SHA256SUMS') } catch { throw "AnyOwl could not be downloaded, and nothing was changed: $($_.Exception.GetBaseException().Message)" }
    $want = (Get-Content (Join-Path $tmp 'SHA256SUMS') | Where-Object { $_ -match "\s\*?$([regex]::Escape($file))$" }) -replace '\s.*'
    # Not with Get-FileHash: a PowerShell 5 that was started from a newer one does not find it.
    $have = [BitConverter]::ToString([Security.Cryptography.SHA256]::Create().ComputeHash([IO.File]::ReadAllBytes($msi))) -replace '-'
    if (-not $want -or $want -ne $have) { throw 'AnyOwl: the downloaded file does not match the published checksum. Nothing was installed.' }
    Done 'It is here, and it is the file that was published.'

    # A newer AnyOwl, from the code or with a higher number, is not replaced without a word.
    $comes = Msi-Version $msi
    if (-not $comes -and $was -like 'code-*') { $comes = 'as it was published' }
    if ($was -and $comes -and (Is-Newer $was $comes)) {
      Say "The AnyOwl on this computer is newer: $(Named $was)." Yellow
      Say "This would put AnyOwl $comes in its place." Yellow
      if (-not (Yes 'Replace it with the older one?')) {
        Done "Nothing was changed. AnyOwl $was stays."
        if (-not (Running)) { try { Start-Process (Join-Path $to 'anyowlw.exe') run } catch { } }
        return
      }
      # Windows puts no lower number over a higher one. Settings and connections are elsewhere, and stay.
      if ($was -match '^\d' -and (Test-Path $key) -and ($product = (Get-ItemProperty $key).Product)) {
        Close-It
        (Start-Process msiexec.exe -PassThru -Wait -ArgumentList "/x $product $(if ($all) { '/qb-!' } else { '/qn' }) /norestart").ExitCode | Out-Null
      }
    }

    Close-It
    Say $(if ($all) { 'Installing it for everyone on this computer. Windows asks for an administrator...' } else { 'Installing it for you...' })
    $log = Join-Path $tmp 'log.txt'
    $how = if ($all) { 'ALLUSERS=1 /qb-!' } else { '/qn' }
    $held = ''
    foreach ($try in 1, 2) {
      # Only the installer is waited for, and not the AnyOwl that it starts.
      # Where build.ps1 put one from the code in the place of this very version, only the second way brings the files back.
      foreach ($again in '', 'REINSTALL=ALL REINSTALLMODE=amus') {
        if ($again) { if ($code -or (Version) -notlike 'code-*') { break }; Close-It }
        $p = Start-Process msiexec.exe -PassThru -ArgumentList "/i `"$msi`" $how $again /norestart /l*v `"$log`""
        $null = $p.Handle # Without this, there is no exit code.
        $p.WaitForExit()
        $code = $p.ExitCode
      }
      if ($code -notin 1603, 1618) { break }
      # Something held a file, or Windows was installing something else.
      $held = @(Holders) -join ', '
      if ($try -eq 2) { break }
      Say "$(if ($held) { "$held uses a file of AnyOwl." } else { 'Something was in the way.' }) Trying once more..." Yellow
      Start-Sleep 5; Close-It
    }
    if ($code -notin 0, 3010) {
      $why = (New-Object ComponentModel.Win32Exception $code).Message
      $more = if (Test-Path $log) { Copy-Item $log $kept -Force; Get-Content $log | Where-Object { $_ -match '-- (Error \d+\..*|.*already installed.*)$' } | ForEach-Object { $Matches[1] } | Select-Object -First 1 }
      if ((Test-Path $owl) -and -not (Running)) { try { Start-Process (Join-Path $to 'anyowlw.exe') run } catch { } }
      $still = Version
      Write-Host ''
      Say 'AnyOwl was not installed.' Red
      Say "Windows says: $why ($code) $more".TrimEnd()
      if ($still) { Say "AnyOwl $still is still here." }
      if ($held) { Say "This program uses a file of AnyOwl: $held" }
      if (Test-Path $kept) { Add-Content $kept "AnyOwl: exit code $code. Uses a file of AnyOwl: $(if ($held) { $held } else { 'nothing that Windows knows of' })"; Say "The full log: $kept" }
      Say 'Please tell us, with that log: https://github.com/limulidae/AnyOwl/issues'
      throw "AnyOwl was not installed ($code)."
    }
    $now = Version
    # Windows' list of installed apps says what is here now.
    if ($now -match '^\d+\.\d+\.\d+$' -and -not $all -and (Test-Path $key) -and ($product = (Get-ItemProperty $key).Product)) {
      foreach ($entry in 'HKCU:', 'HKLM:' | ForEach-Object { "$_\Software\Microsoft\Windows\CurrentVersion\Uninstall\$product" }) {
        if ((Test-Path $entry) -and (Get-ItemProperty $entry).DisplayVersion -ne $now) { Set-ItemProperty $entry DisplayVersion $now -ErrorAction SilentlyContinue }
      }
    }
    Done $(if (-not $now) { 'AnyOwl is installed.' } elseif (-not $was) { "AnyOwl $now is installed." } elseif ($was -eq $now) { "AnyOwl $now was here already. It is the newest version." } else { "AnyOwl $was is now AnyOwl $now." })
    if (($env:Path -split ';') -notcontains "$to\") { $env:Path += ";$to\" }
    # The installer starts it. Where this very version was here already, it changes nothing, and starts nothing.
    if ($now -and -not (Running)) { Start-Sleep 1 }
    if ($now -and ($was -eq $now -or -not (Running))) { try { Start-Process (Join-Path $to 'anyowlw.exe') run } catch { } }
    for ($i = 0; $i -lt 60 -and (Ask-It status) -notmatch ' runs at '; $i++) { Start-Sleep -Milliseconds 500 }
    if ((Ask-It status) -notmatch ' runs at ') {
      Write-Host ''
      Say 'AnyOwl is installed, but it does not start.' Red
      if ($no.words) { Say "Windows says: $($no.words)" }
      $smart = Get-ItemProperty HKLM:\SYSTEM\CurrentControlSet\Control\CI\Policy -ErrorAction SilentlyContinue
      if ($smart -and $smart.VerifiedAndReputablePolicyState -eq 1) { Say 'Smart App Control is on in Windows. It lets only programs start that a company has signed, and this AnyOwl is not signed yet.' }
      Say 'Please tell us: https://github.com/limulidae/AnyOwl/issues'
      throw 'AnyOwl does not start.'
    }
    Done 'It runs, and starts when you sign in.'
    if (-not $env:ANYOWL_NO_BROWSER) { $null = Ask-It open; Done 'Its page is open in your browser. Later you find it in the Start menu.' }
    Write-Host ''
  } finally { Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue }
}
