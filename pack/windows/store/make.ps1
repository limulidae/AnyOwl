# Makes the packages for the Microsoft Store out of what build.sh made: dist/AnyOwl-<version>.msixbundle. It needs the Windows SDK.
#   pwsh pack/windows/store/make.ps1 0.1.0 [-Name … -Publisher … -Person …]
# The Store gives the last three when the name is reserved there, and signs the package itself. Without them this makes one to try.
param([string]$Version = '0.0.0', [string]$Name = 'AnyOwl.Test', [string]$Publisher = 'CN=AnyOwl Test', [string]$Person = 'AnyOwl')
$ErrorActionPreference = 'Stop'
$number = ($Version -replace '-.*') + '.0'
$tool = Get-ChildItem "${env:ProgramFiles(x86)}\Windows Kits\10\bin\10.*\x64\makeappx.exe" | Sort-Object { [version]$_.Directory.Parent.Name } | Select-Object -Last 1
$all = Join-Path ([IO.Path]::GetTempPath()) ('AnyOwl-' + [Guid]::NewGuid())
New-Item -ItemType Directory "$all\packages" | Out-Null
foreach ($arch in 'amd64', 'arm64') {
  $zip = "dist\anyowl-windows-$arch.zip"
  if (-not (Test-Path $zip)) { continue }
  $as = @{ amd64 = 'x64'; arm64 = 'arm64' }[$arch]
  Expand-Archive $zip "$all\$as"
  Copy-Item pack\icons\44.png, pack\icons\50.png, pack\icons\150.png "$all\$as"
  $text = Get-Content -Raw pack\windows\store\AppxManifest.xml
  foreach ($v in @{ name = $Name; publisher = $Publisher; person = $Person; version = $number; arch = $as }.GetEnumerator()) {
    $text = $text.Replace('{' + $v.Key + '}', [Security.SecurityElement]::Escape($v.Value))
  }
  [IO.File]::WriteAllText("$all\$as\AppxManifest.xml", $text)
  & $tool.FullName pack /o /d "$all\$as" /p "$all\packages\AnyOwl-$as.msix" | Select-Object -Last 3
  if ($LASTEXITCODE) { throw "makeappx: $LASTEXITCODE" }
}
& $tool.FullName bundle /o /bv $number /d "$all\packages" /p "dist\AnyOwl-$Version.msixbundle" | Select-Object -Last 3
if ($LASTEXITCODE) { throw "makeappx: $LASTEXITCODE" }
