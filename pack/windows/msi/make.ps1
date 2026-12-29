# Makes the installers for Windows out of what build.sh made: dist/AnyOwl-x64.msi and dist/AnyOwl-arm64.msi.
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
  go run ./pack/looks ico "$all\$as\owl.ico" 16 32 48 256 && go run ./pack/looks ico "$all\$as\one.ico" 128
  if ($LASTEXITCODE) { throw 'no icon' }
  & "$all\wix\wix.exe" build pack\windows\msi\anyowl.wxs -arch $as -d "Version=$($Version -replace '-.*')" -d "Files=$all\$as" -pdbtype none -o "dist\AnyOwl-$as.msi"
  if ($LASTEXITCODE) { throw "wix: $LASTEXITCODE" }
  # ICE20 asks for windows that this one does without: at the end the page opens, and there are no files to wait for.
  & "$all\wix\wix.exe" msi validate "dist\AnyOwl-$as.msi" -sice ICE20
  if ($LASTEXITCODE) { throw "wix msi validate: $LASTEXITCODE" }
}
# What install.ps1 downloads, it compares with these.
$others = @(Get-Content dist\SHA256SUMS | Where-Object { $_ -notmatch '\.msi$' })
$these = Get-ChildItem dist\*.msi | ForEach-Object { "$((Get-FileHash $_).Hash.ToLower())  $($_.Name)" }
[IO.File]::WriteAllText("$PWD\dist\SHA256SUMS", (($others + $these) -join "`n") + "`n")
Get-ChildItem dist\*.msi
