# Gets the newest code of AnyOwl, builds it on this computer, and puts it in the place of your AnyOwl. The same line does it every time:
#   irm https://raw.githubusercontent.com/limulidae/AnyOwl/main/build.ps1 | iex
# Or in the folder with the code: .\build.ps1
# The code is in the folder AnyOwl of your own folder. It needs Git and Go: what is missing or too old, WinGet installs. Your apps and
# settings stay. When something goes wrong, the AnyOwl that you have goes on.
& {
  param($self, $here)
  $ErrorActionPreference = 'Stop'
  function Say($words, $color = 'Gray') { Write-Host "  $words" -ForegroundColor $color }
  function Done($words) { Say "ok  $words" Green }
  # Runs a program and gives what it says. What programs say on the way is no mistake of this script.
  function Run { $ErrorActionPreference = 'Continue'; $program = $args[0]; $more = @($args | Select-Object -Skip 1); & $program @more 2>&1 | ForEach-Object { "$_" } }
  function Must($words) { $said = Run @args; if ($LASTEXITCODE) { throw "$words`n$($said | Select-Object -Last 15 | Out-String)".TrimEnd() }; $said }
  # A terminal that is open does not know what was installed since.
  function Look-Again { foreach ($of in 'Machine', 'User') { foreach ($p in [Environment]::GetEnvironmentVariable('Path', $of) -split ';') { if ($p -and ($env:Path -split ';') -notcontains $p) { $env:Path += ";$p" } } } }
  function Is-There($name) { [bool](Get-Command $name -CommandType Application -ErrorAction SilentlyContinue) }
  function Get-It($name, $id, $page) {
    if (-not (Is-There winget)) { throw "$name is missing, and so is WinGet, which would install it. Install $name from $page, and then do this again." }
    Say "Installing $name with WinGet. Windows may ask whether it may do that..."
    & winget install --id $id --exact --source winget --silent | Out-Host
    $code = $LASTEXITCODE
    Look-Again
    $code
  }

  $keep = @{}; foreach ($n in 'CGO_ENABLED', 'GOOS', 'GOARCH') { $keep[$n] = [Environment]::GetEnvironmentVariable($n) }
  $tmp = Join-Path ([IO.Path]::GetTempPath()) ('AnyOwl-' + [Guid]::NewGuid())
  $clock = [Diagnostics.Stopwatch]::StartNew()
  Write-Host ''
  Write-Host '  AnyOwl, from its newest code' -ForegroundColor Cyan
  Write-Host ''
  try {
    # Where this person's AnyOwl is. The .msi puts it into the same place.
    $to = Join-Path $env:LOCALAPPDATA 'Programs\AnyOwl'
    $owl = Join-Path $to 'anyowl.exe'
    if (Test-Path HKLM:\Software\AnyOwl) { throw 'AnyOwl is installed for everyone on this computer, and this changes only your own. Remove that one first: Settings, Apps.' }
    if (Get-ChildItem (Join-Path $env:LOCALAPPDATA 'Microsoft\WindowsApps') -Directory -Filter '*AnyOwl*_*' -ErrorAction SilentlyContinue) { throw 'AnyOwl from the Microsoft Store is on this computer. Remove that one first: Settings, Apps.' }

    # Git, and the code.
    Look-Again
    if (-not (Is-There git)) {
      $code = Get-It Git Git.Git https://git-scm.com
      if (-not (Is-There git)) { throw "Git was not installed ($code). Install it from https://git-scm.com, and then do this again." }
    }
    Done "$(Run git --version)"
    $at = if ($here -and (Test-Path (Join-Path $here '.git'))) { $here } elseif ($env:ANYOWL_CODE) { $env:ANYOWL_CODE } else { Join-Path $env:USERPROFILE 'AnyOwl' }
    $from = if ($env:ANYOWL_REPO) { $env:ANYOWL_REPO } else { 'https://github.com/limulidae/AnyOwl' }
    if (-not (Test-Path $at) -or -not (Get-ChildItem $at -Force)) {
      Say 'Getting the code...'
      $null = Must 'The code could not be fetched.' git clone -q $from $at
    } else {
      if (-not (Test-Path (Join-Path $at '.git')) -or -not (Test-Path (Join-Path $at 'build.ps1')) -and "$(Run git -C $at remote -v)" -notmatch 'anyowl') { throw "The folder $at is there, and it is not the code of AnyOwl. Give it another name, and then do this again." }
      $on = "$(Run git -C $at rev-parse --abbrev-ref HEAD)"
      if ($on -ne 'main') { throw "The folder $at is on `"$on`" and not on main. Nothing was changed. To go on: git -C `"$at`" switch main" }
      $script = Join-Path $at 'build.ps1'; $was = if (Test-Path $script) { [IO.File]::ReadAllText($script) }
      $null = Must 'The newest code could not be fetched.' git -C $at fetch -q origin main
      $said = Run git -C $at merge -q --ff-only FETCH_HEAD
      if ($LASTEXITCODE) { throw "There are changes of your own in $at. They stay, and nothing was built. Put them away with: git -C `"$at`" stash`n$($said -join "`n")" }
      # A newer version of this script takes over.
      if ($self -and $was -ne [IO.File]::ReadAllText($script) -and -not $env:ANYOWL_AGAIN) {
        try { $env:ANYOWL_AGAIN = '1'; & $script; if ($LASTEXITCODE) { exit 1 }; return } finally { Remove-Item Env:ANYOWL_AGAIN -ErrorAction SilentlyContinue }
      }
    }
    $own = @(Run git -C $at status --porcelain --untracked-files=no | Where-Object { $_ }).Count -gt 0
    $commit = "$(Run git -C $at log -1 --format=%h --abbrev=7)$(if ($own) { '+' })"
    $when = "$(Run git -C $at log -1 --format=%cd --date=format-local:%Y-%m-%d-%H%M)"
    Done "The newest code: $commit, $(Run git -C $at log -1 --format=%s)"
    if ($own) { Say "There are changes of your own in $at. They are a part of this." Yellow }
    # Already on this code: nothing to build. The one that runs stays running; one that was closed starts again.
    if (-not $own -and (Test-Path $owl) -and "$(Run $owl version)" -eq "anyowl code-$when-$commit") {
      if ("$(Run $owl status)" -match ' runs at ') {
        Done "Already on the newest code ($commit). Nothing to do."
      } else {
        Say 'Already on the newest code, and AnyOwl was not running. Starting it...'
        if (Test-Path "$to\anyowlw.exe") { Start-Process "$to\anyowlw.exe" run } else { $null = Run $owl start }
        for ($i = 0; $i -lt 80 -and "$(Run $owl status)" -notmatch ' runs at '; $i++) { Start-Sleep -Milliseconds 250 }
        if ("$(Run $owl status)" -notmatch ' runs at ') { throw "It does not start: $(Run $owl status)" }
        Done "It runs: AnyOwl from the newest code ($commit)."
        if (-not $env:ANYOWL_NO_BROWSER) { $null = Run $owl open; Done 'Its page is open in your browser.' }
      }
      Write-Host ''
      $global:LASTEXITCODE = 0
      return
    }

    # Go, as new as the code asks for.
    $need = [version]((Select-String -Path (Join-Path $at 'go.mod') -Pattern '^go (\d+\.\d+)').Matches[0].Groups[1].Value)
    function Go-Is { if ((Is-There go) -and "$(Run go version)" -match 'go(\d+\.\d+)') { [version]$Matches[1] } }
    if (-not ((Go-Is) -ge $need)) {
      $code = Get-It Go GoLang.Go https://go.dev/dl
      if (Test-Path "$env:ProgramFiles\Go\bin\go.exe") { $env:Path = "$env:ProgramFiles\Go\bin;$env:Path" } # Before an older one that is somewhere else.
      if (-not ((Go-Is) -ge $need)) { throw "Go $need or newer was not installed ($code). Install it from https://go.dev/dl, and then do this again." }
    }
    Done "Go $((Run go env GOVERSION) -replace '^go')"

    # The two programs: anyowl.exe for terminals, and anyowlw.exe, which has no window.
    Say 'Building it...'
    New-Item -ItemType Directory $tmp | Out-Null
    $env:CGO_ENABLED = '0'; $env:GOOS = 'windows'; $env:GOARCH = "$(Run go env GOHOSTARCH)"
    Push-Location $at
    try {
      # Its number for Windows is 0, so that every .msi may take its place.
      $null = Must 'It could not be built. Your AnyOwl stays as it was.' go run ./pack/looks windows 0.0.0 .
      $flags = "-s -w -X github.com/limulidae/AnyOwl/internal/keep.Version=code-$when-$commit -X github.com/limulidae/AnyOwl/internal/keep.Made=$($when.Substring(0, 10))"
      $null = Must 'It could not be built. Your AnyOwl stays as it was.' go build -trimpath -buildvcs=false -ldflags $flags -o "$tmp\anyowl.exe" .
      $null = Must 'It could not be built. Your AnyOwl stays as it was.' go build -trimpath -buildvcs=false -ldflags "$flags -H windowsgui" -o "$tmp\anyowlw.exe" .
    } finally { Remove-Item looks_windows_*.syso -ErrorAction SilentlyContinue; Pop-Location }
    if ("$(Run "$tmp\anyowl.exe" version)" -ne "anyowl code-$when-$commit") { throw "What was built does not start: $(Run "$tmp\anyowl.exe" version)" }
    Done 'It is built.'

    # In the place of the one that is there. The old one waits beside it until the new one runs.
    function Running { @(Get-Process anyowl, anyowlw -ErrorAction SilentlyContinue | Where-Object { $_.Path -and $_.Path.StartsWith("$to\", 'OrdinalIgnoreCase') }) }
    function Stop-It($program) {
      if (-not (Running)) { return }
      try { $p = Start-Process $program stop -PassThru -WindowStyle Hidden; $null = $p.WaitForExit(15000) } catch { }
      for ($i = 0; $i -lt 12 -and (Running); $i++) { Start-Sleep -Milliseconds 250 }
      Running | Stop-Process -Force -ErrorAction SilentlyContinue
      for ($i = 0; $i -lt 40 -and (Running); $i++) { Start-Sleep -Milliseconds 250 }
    }
    function Swap($file, $as) { for ($i = 0; ; $i++) { try { Move-Item $file $as -Force; return } catch { if ($i -ge 40) { throw }; Start-Sleep -Milliseconds 250 } } }
    $new = -not (Test-Path $owl)
    New-Item -ItemType Directory -Force $to | Out-Null
    $moved = @()
    Stop-It $owl
    try {
      foreach ($f in 'anyowl.exe', 'anyowlw.exe') {
        if (Test-Path "$to\$f") { Swap "$to\$f" "$to\$f.old"; $moved += $f }
        Copy-Item "$tmp\$f" "$to\$f"
      }
      if (-not (Test-Path "$to\LICENSE")) { Copy-Item (Join-Path $at 'LICENSE') $to }
      # The .msi has told Windows where AnyOwl is. Without it, AnyOwl does that itself.
      if (-not (Get-ItemProperty HKCU:\Software\AnyOwl -ErrorAction SilentlyContinue | Where-Object { $_.PSObject.Properties['Product'] })) { $null = Must 'It could not be installed.' $owl install }
      else { Start-Process "$to\anyowlw.exe" run }
      for ($i = 0; $i -lt 80 -and "$(Run $owl status)" -notmatch ' runs at '; $i++) { Start-Sleep -Milliseconds 250 }
      if ("$(Run $owl status)" -notmatch ' runs at ') { throw "It does not start: $(Run $owl status)" }
    } catch {
      $why = $_.Exception.GetBaseException().Message
      Stop-It $owl
      foreach ($f in $moved) { Swap "$to\$f.old" "$to\$f" }
      if ($moved) { Start-Process "$to\anyowlw.exe" run; throw "The new one did not work, and your AnyOwl from before goes on. $why" }
      throw $why
    }
    Remove-Item "$to\*.old" -Force -ErrorAction SilentlyContinue
    if (($env:Path -split ';' | ForEach-Object { $_.TrimEnd('\') }) -notcontains $to) { $env:Path += ";$to" }
    Done "It runs: AnyOwl from the code of $($when -replace '-(\d\d)(\d\d)$', ' $1:$2') ($commit). That took $([int]$clock.Elapsed.TotalSeconds) seconds."
    if (-not $env:ANYOWL_NO_BROWSER) { $null = Run $owl open; Done 'Its page is open in your browser.' }
    $product = (Get-ItemProperty HKCU:\Software\AnyOwl -ErrorAction SilentlyContinue).Product
    foreach ($entry in 'HKCU:', 'HKLM:' | ForEach-Object { "$_\Software\Microsoft\Windows\CurrentVersion\Uninstall\$product" }) {
      $shows = if ($product -and (Test-Path $entry)) { (Get-ItemProperty $entry).DisplayVersion }
      if ($shows -match '^\d+\.\d+\.\d+$') { Say "Windows' list of installed apps still says ${shows}: that is the installer that AnyOwl came with first. Its own page says what runs." }
    }
    if ($new) { Say 'To remove it: open Settings on its page, then Advanced.' }
    Write-Host ''
    $global:LASTEXITCODE = 0
  } catch {
    Write-Host ''
    $_.Exception.Message -split "`n" | ForEach-Object { Say $_ Red }
    Write-Host ''
    if ($self) { exit 1 }
    $global:LASTEXITCODE = 1
  } finally {
    foreach ($n in $keep.Keys) { [Environment]::SetEnvironmentVariable($n, $keep[$n]) }
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
  }
} ($PSCommandPath -like '*build.ps1') $PSScriptRoot
