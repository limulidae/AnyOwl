# The owl beside the clock, as a person finds it: in the taskbar, or behind the small arrow. For test/tray.mjs, with Windows PowerShell.
# powershell -File test/tray.ps1 count | press | menu | move | shut | names, and for what is in the open menu: choose 'Pause all'
param([string]$do = 'count', [string]$name = 'AnyOwl')
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes, UIAutomationClientsideProviders, System.Windows.Forms
# An older taskbar is made of buttons that only these can read.
try { [Windows.Automation.ClientSettings]::RegisterClientSideProviders([UIAutomationClientsideProviders.UIAutomationClientSideProviders]::ClientSideProviderDescriptionTable) } catch { Write-Warning $_ }
Add-Type -Namespace Win -Name Mouse -MemberDefinition @'
[DllImport("user32.dll")] public static extern bool SetProcessDpiAwarenessContext(IntPtr how);
[DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
[DllImport("user32.dll")] public static extern void mouse_event(uint what, int x, int y, uint data, IntPtr more);
'@
[Win.Mouse]::SetProcessDpiAwarenessContext([IntPtr](-4)) | Out-Null
$root = [Windows.Automation.AutomationElement]::RootElement
$under = [Windows.Automation.TreeScope]::Descendants
function Window($class) { $root.FindFirst('Children', (New-Object Windows.Automation.PropertyCondition ([Windows.Automation.AutomationElement]::ClassNameProperty), $class)) }
function All($in) { if ($in) { $in.FindAll($under, [Windows.Automation.Condition]::TrueCondition) } }
function Click($e, $down, $up) {
  $r = $e.Current.BoundingRectangle
  [Win.Mouse]::SetCursorPos([int]($r.X + $r.Width / 2), [int]($r.Y + $r.Height / 2)) | Out-Null; Start-Sleep -Milliseconds 300
  [Win.Mouse]::mouse_event($down, 0, 0, 0, 0); Start-Sleep -Milliseconds 80; [Win.Mouse]::mouse_event($up, 0, 0, 0, 0)
}
function Hidden { foreach ($c in 'TopLevelWindowForOverflowXamlIsland', 'NotifyIconOverflowWindow') { $w = Window $c; if ($w -and -not $w.Current.IsOffscreen) { return $w } } }
function Arrow { All (Window 'Shell_TrayWnd') | Where-Object { $_.Current.Name -match 'Show Hidden Icons|Notification Chevron' -or $_.Current.ClassName -eq 'Button' -and $_.Current.Name -eq '' } | Select-Object -First 1 }
$arrow = Arrow
if ($do -ne 'choose' -and $do -ne 'names' -and $arrow -and -not (Hidden)) { Click $arrow 2 4; Start-Sleep -Milliseconds 1500 }
$owl = if ($do -eq 'choose') { 'AnyOwl' } else { $name }
$owls = @(@(All (Window 'Shell_TrayWnd')) + @(All (Hidden)) | Where-Object { $_ -and $_.Current.Name -like "$owl*" -and $_.Current.ControlType.ProgrammaticName -match 'Button|ListItem' })
switch ($do) {
  'count' { "$($owls.Count)"; $owls | ForEach-Object { "$($_.Current.Name) at $($_.Current.BoundingRectangle)" } }
  'press' { Click $owls[0] 2 4 }
  'menu' { Click $owls[0] 8 16 }
  'move' { Click $owls[0] 0 0 } # The pointer rests on it.
  'choose' { # An item of the menu that is open, by its place, as x and y from its corner.
    $m = Window '#32768'; $all = @(All $m | Where-Object { $_.Current.ControlType.ProgrammaticName -match 'MenuItem' })
    $all | ForEach-Object { "[$($_.Current.Name)] $($_.Current.IsEnabled)" }
    $all | Where-Object { $_.Current.Name -like $name } | Select-Object -First 1 | ForEach-Object { Click $_ 2 4 }
  }
  'names' { @(All (Window 'Shell_TrayWnd')) + @(All (Hidden)) | Where-Object { $_ } | ForEach-Object { "$($_.Current.ControlType.ProgrammaticName) [$($_.Current.Name)] $($_.Current.ClassName) $($_.Current.BoundingRectangle)" } }
  'shut' { if (Hidden) { [Windows.Forms.SendKeys]::SendWait('{ESC}') } }
}
