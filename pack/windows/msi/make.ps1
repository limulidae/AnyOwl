# Makes the installers for a whole computer out of what build.sh made: dist/AnyOwl-x64.msi and dist/AnyOwl-arm64.msi.
#   pwsh pack/windows/msi/make.ps1 0.1.0
# It uses WiX 5, the last version whose programs come under an open licence alone. From version 6 on, using them means agreeing to a
# further contract (OSMFEULA.txt), which only the owner of AnyOwl could do.
param([string]$Version = '0.0.0')
$ErrorActionPreference = 'Stop'
$wix = '5.0.2'
$all = Join-Path ([IO.Path]::GetTempPath()) ('AnyOwl-' + [Guid]::NewGuid())
New-Item -ItemType Directory $all | Out-Null
dotnet tool install wix --version $wix --tool-path "$all\wix" | Out-Null
if ($LASTEXITCODE) { throw 'WiX could not be installed' }
foreach ($arch in 'amd64', 'arm64') {
  $zip = "dist\anyowl-windows-$arch.zip"
  if (-not (Test-Path $zip)) { continue }
  $as = @{ amd64 = 'x64'; arm64 = 'arm64' }[$arch]
  Expand-Archive $zip "$all\$as"
  go run ./pack/looks ico "$all\$as\owl.ico"
  if ($LASTEXITCODE) { throw 'no icon' }
  & "$all\wix\wix.exe" build pack\windows\msi\anyowl.wxs -arch $as -d "Version=$($Version -replace '-.*')" -d "Files=$all\$as" -pdbtype none -o "dist\AnyOwl-$as.msi"
  if ($LASTEXITCODE) { throw "wix: $LASTEXITCODE" }
  & "$all\wix\wix.exe" msi validate "dist\AnyOwl-$as.msi"
  if ($LASTEXITCODE) { throw "wix msi validate: $LASTEXITCODE" }
}
Get-ChildItem dist\*.msi
